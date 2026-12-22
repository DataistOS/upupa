package main

import (
	"context"
	"database/sql"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"upupa_backend/internal/features/auth"
	"upupa_backend/internal/features/backup"
	"upupa_backend/internal/features/collections"
	"upupa_backend/internal/features/logs"
	"upupa_backend/internal/features/migrations"
	"upupa_backend/internal/features/profile"
	"upupa_backend/internal/features/realtime"
	"upupa_backend/internal/features/storage"
	"upupa_backend/internal/store"
	"upupa_backend/pkg/models"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/spf13/cobra"
)

var webAssets embed.FS

const DB_FILE = "storage/upupa_backend.db"
const MIGRATIONS_DIR = "storage/migrations"

var Version = "(untracked)"

func resolveVersion() {
	if Version != "(untracked)" {
		return
	}

	candidates := []string{"VERSION", "../VERSION", "../../VERSION"}
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		for i := 0; i < 4; i++ {
			candidates = append(candidates, filepath.Join(dir, "VERSION"))
			dir = filepath.Dir(dir)
		}
	}

	for _, path := range candidates {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		if v := strings.TrimSpace(string(data)); v != "" {
			Version = v
			return
		}
	}
}

type clientBucket struct {
	count       int
	windowStart time.Time
}

func rateLimitMiddleware(maxRequests int, window time.Duration) func(http.Handler) http.Handler {
	var mu sync.Mutex
	clients := make(map[string]*clientBucket)
	lastCleanup := time.Now()

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := r.RemoteAddr
			if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil && host != "" {
				ip = host
			}
			if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
				parts := strings.Split(xff, ",")
				if first := strings.TrimSpace(parts[0]); first != "" {
					ip = first
				}
			}

			now := time.Now()
			mu.Lock()
			if now.Sub(lastCleanup) >= window {
				for ipKey, b := range clients {
					if now.Sub(b.windowStart) >= window*2 {
						delete(clients, ipKey)
					}
				}
				lastCleanup = now
			}

			bucket, exists := clients[ip]
			if !exists || now.Sub(bucket.windowStart) >= window {
				bucket = &clientBucket{
					count:       1,
					windowStart: now,
				}
				clients[ip] = bucket
				mu.Unlock()
				next.ServeHTTP(w, r)
				return
			}

			if bucket.count >= maxRequests {
				retryAfter := int(window.Seconds())
				mu.Unlock()
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("Retry-After", strconv.Itoa(retryAfter))
				w.WriteHeader(http.StatusTooManyRequests)
				_ = json.NewEncoder(w).Encode(map[string]string{
					"error": "Rate limit exceeded. Please try again later.",
				})
				return
			}

			bucket.count++
			mu.Unlock()
			next.ServeHTTP(w, r)
		})
	}
}

func corsMiddleware() func(http.Handler) http.Handler {
	allowedEnv := strings.TrimSpace(os.Getenv("UPUPA_CORS_ORIGINS"))
	allowAll := allowedEnv == "" || allowedEnv == "*"
	allowedSet := make(map[string]bool)
	if !allowAll {
		for _, origin := range strings.Split(allowedEnv, ",") {
			trimmed := strings.TrimSpace(origin)
			if trimmed != "" {
				allowedSet[trimmed] = true
			}
		}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := strings.TrimSpace(r.Header.Get("Origin"))
			if allowAll {
				w.Header().Set("Access-Control-Allow-Origin", "*")
			} else if origin != "" && allowedSet[origin] {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Vary", "Origin")
				w.Header().Set("Access-Control-Allow-Credentials", "true")
			}

			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS, PATCH")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")
			w.Header().Set("Access-Control-Expose-Headers", "X-Total-Count, X-Total-Pages, X-Page, X-Per-Page")

			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusOK)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func main() {
	resolveVersion()
	log.Println("Initializing database...")

	dbStore, err := store.NewSQLiteStore(DB_FILE)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	log.Println("Database connection successful.")

	if err := dbStore.InitSchema(); err != nil {
		log.Fatalf("Failed to initialize database schema: %v", err)
	}
	log.Println("Database schema initialized.")

	if err := dbStore.InitLogTable(); err != nil {
		log.Fatalf("Failed to initialize log table: %v", err)
	}
	log.Println("Log table initialized successfully.")

	fileLogger, err := logs.NewFileLoggerFromEnv()
	if err != nil {
		log.Printf("Warning: Failed to initialize file logger: %v", err)
	} else {
		defer func() {
			if closeErr := fileLogger.Close(); closeErr != nil {
				log.Printf("Warning: Failed to close file logger: %v", closeErr)
			}
		}()
		log.Println("File logger initialized successfully.")
	}

	if err := dbStore.InitPasswordResetTable(); err != nil {
		log.Fatalf("Failed to initialize password reset table: %v", err)
	}
	log.Println("Password reset table initialized successfully.")

	if err := createSystemCollections(dbStore); err != nil {
		log.Fatalf("Failed to create system collections: %v", err)
	}
	log.Println("System collections created successfully.")

	if err := createProductCollection(dbStore, dbStore); err != nil {
		log.Fatalf("Failed to create product records: %v", err)
	}
	log.Println("Product collection and test record initialized successfully.")

	authHandler := auth.NewHandler(dbStore)
	passwordResetHandler := auth.NewPasswordResetHandler(dbStore, dbStore)

	profileHandler := profile.NewHandler(dbStore, dbStore)
	storageHandler := storage.NewHandler(dbStore)
	mediaSyncHandler := storage.NewMediaSyncHandler(dbStore)
	collectionHandler := collections.NewHandler(dbStore, dbStore, dbStore)

	migrationRunner := migrations.NewRunner(dbStore.DB(), MIGRATIONS_DIR)
	preServeHook = func() error {
		report, err := migrationRunner.ApplyPending(context.Background(), func(_ context.Context, fileName string, raw []byte) error {
			var importReq collections.ImportRequest
			if err := json.Unmarshal(raw, &importReq); err != nil {
				return fmt.Errorf("invalid json in migration '%s': %w", fileName, err)
			}
			_, _, err := collectionHandler.ApplyImportBundle(importReq)
			return err
		})
		if err != nil {
			return fmt.Errorf("migration engine failed: %w", err)
		}
		if len(report.Applied) > 0 {
			log.Printf("Applied migrations: %s", strings.Join(report.Applied, ", "))
		}
		return nil
	}

	backupHandler := backup.NewHandler(DB_FILE)

	router := chi.NewRouter()

	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)
	router.Use(corsMiddleware())
	router.Use(rateLimitMiddleware(120, time.Minute))
	router.Use(logs.RequestLoggerMiddleware(dbStore, fileLogger))

	router.Get("/health", collectionHandler.HealthCheck)

	router.Route("/api/v1", func(r chi.Router) {
		r.Post("/register", authHandler.RegisterHandler)
		r.Post("/login", authHandler.LoginHandler)

		r.Post("/auth/password-reset", passwordResetHandler.RequestPasswordResetHandler)
		r.Post("/auth/password-reset-confirm", passwordResetHandler.ConfirmPasswordResetHandler)

		r.Post("/auth/otp-request", auth.RequestOTPHandler)
		r.Post("/auth/otp-login", auth.LoginOTPHandler)

		r.Post("/auth/mfa/setup", auth.SetupMFAHandler)
		r.Post("/auth/mfa/verify", auth.VerifyMFAHandler)

		r.Get("/profile", profileHandler.GetProfileHandler)
		r.Put("/profile", profileHandler.UpdateProfileHandler)

		r.Get("/logs", logs.GetLogsHandler(dbStore))

		r.Get("/backup", backupHandler.DownloadBackup)

		r.Post("/files", storageHandler.UploadFileHandler)
		r.Post("/files/sync", mediaSyncHandler.SyncFileHandler)
		r.Get("/files/{filename}", storageHandler.ServeFileHandler)
		r.Delete("/files/{filename}", storageHandler.DeleteFileHandler)

		r.Post("/collections", collectionHandler.CreateCollectionHandler)
		r.Get("/collections", collectionHandler.ListCollectionsHandler)

		r.Post("/collections/export", collectionHandler.ExportCollectionsHandler)
		r.Post("/collections/import", collectionHandler.ImportCollectionsHandler)

		r.Post("/backup/restore", backupHandler.RestoreBackup)

		realtime.RegisterRoutes(r)

		r.Route("/collections/{name}", func(subRouter chi.Router) {
			subRouter.Get("/", collectionHandler.GetCollectionHandler)
			subRouter.Patch("/", collectionHandler.UpdateCollectionHandler)
			subRouter.Delete("/", collectionHandler.DeleteCollectionHandler)
			subRouter.Post("/records", collectionHandler.CreateRecordHandler)
			subRouter.Get("/records", collectionHandler.ListRecordsHandler)
			subRouter.Post("/records/batch", collectionHandler.BatchRecordsHandler)

			subRouter.Route("/records/{id}", func(recordRouter chi.Router) {
				recordRouter.Get("/", collectionHandler.GetRecordHandler)
				recordRouter.Patch("/", collectionHandler.UpdateRecordHandler)
				recordRouter.Put("/", collectionHandler.UpdateRecordHandler)
				recordRouter.Delete("/", collectionHandler.DeleteRecordHandler)
			})
		})
	})

	subFS, err := fs.Sub(webAssets, "static")
	if err != nil {
		log.Printf("Warning: Failed to initialize embedded static assets: %v", err)
	} else {
		fileServer := http.FileServer(http.FS(subFS))
		router.HandleFunc("/*", func(w http.ResponseWriter, r *http.Request) {
			path := r.URL.Path
			cleanedPath := strings.TrimPrefix(path, "/")
			if cleanedPath == "" || cleanedPath == "/" {
				fileServer.ServeHTTP(w, r)
				return
			}
			if _, err := subFS.Open(cleanedPath); err == nil {
				fileServer.ServeHTTP(w, r)
			} else {
				r.URL.Path = "/"
				fileServer.ServeHTTP(w, r)
			}
		})
	}

	var showVersion bool
	var rootCmd = &cobra.Command{
		Use:   "upupa",
		Short: "Upupa backend CLI management tool",
		Run: func(cmd *cobra.Command, args []string) {
			if showVersion {
				fmt.Printf("Upupa Backend Version: %s\n", Version)
				return
			}
			cmd.Help()
		},
	}

	rootCmd.PersistentFlags().BoolVarP(
		&showVersion,
		"version",
		"v",
		false,
		"Print the version of Upupa backend",
	)

	rootCmd.AddCommand(NewServeCommand(router, Version))

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func createSystemCollections(colRepo store.CollectionRepository) error {
	usersColName := "users"
	_, err := colRepo.GetByName(usersColName)

	if err == nil {
		log.Println("System collection 'users' already exists, skipping creation.")
		return nil
	} else if err != sql.ErrNoRows {
		return fmt.Errorf("failed to check for existing system collection: %w", err)
	}

	usersCollection := models.Collection{
		ID:     models.NewID(),
		Name:   usersColName,
		System: true,
		Schema: []models.Field{
			{Name: "email", Type: "string", Required: true},
			{Name: "passwordHash", Type: "string", Required: true},
			{Name: "is_admin", Type: "boolean", DefaultValue: false},
		},
	}

	log.Printf("Creating system collection '%s'...", usersColName)
	if _, err := colRepo.CreateCollection(usersCollection); err != nil {
		return err
	}

	return nil
}

const productCollectionID = "prod_01"
const productID = "rec_test_prod"

func createProductCollection(colRepo store.CollectionRepository, recRepo store.RecordRepository) error {
	_, err := colRepo.GetByName("products")
	if err == sql.ErrNoRows {
		productCollection := models.Collection{
			ID:     productCollectionID,
			Name:   "products",
			System: false,
			Schema: []models.Field{
				{Name: "name", Type: "string", Required: true},
				{Name: "price", Type: "number"},
				{Name: "stock", Type: "number"},
				{Name: "releaseDate", Type: "string"},
				{Name: "is_active", Type: "boolean", DefaultValue: true},
			},
		}

		log.Println("Creating collection 'products'...")
		if _, err := colRepo.CreateCollection(productCollection); err != nil {
			return err
		}
	} else if err != nil {
		return err
	}

	_, err = recRepo.GetByID(productCollectionID, productID)
	if err == nil {
		log.Println("Test product record already exists, skipping creation.")
		return nil
	} else if err != sql.ErrNoRows {
		return fmt.Errorf("failed to check for existing product record: %w", err)
	}

	productData := map[string]interface{}{
		"name":        "Upupa Test Product",
		"price":       49.99,
		"stock":       100,
		"releaseDate": time.Now().Format("2006-01-02"),
		"is_active":   true,
	}

	testRecord := models.Record{
		ID:           productID,
		CollectionID: productCollectionID,
		Created:      time.Now(),
		Updated:      time.Now(),
		Data:         productData,
	}

	log.Println("Creating test product record...")
	if _, err := recRepo.CreateRecord(testRecord); err != nil {
		return fmt.Errorf("failed to create test product record: %w", err)
	}

	log.Println("Product collection and test record initialized successfully.")
	return nil
}
