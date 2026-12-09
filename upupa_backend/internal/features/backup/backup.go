// upupa_backend/internal/features/backup/backup.go
package backup

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

const sqliteHeaderMagic = "SQLite format 3\x00"

type BackupHandler struct {
	dbPath string
}

func NewHandler(dbPath string) *BackupHandler {
	return &BackupHandler{dbPath: dbPath}
}

func writeBackupJSONError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}

func verifySQLiteFile(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("cannot open backup file: %w", err)
	}
	defer f.Close()

	header := make([]byte, len(sqliteHeaderMagic))
	if _, err := io.ReadFull(f, header); err != nil || string(header) != sqliteHeaderMagic {
		return fmt.Errorf("invalid SQLite database header")
	}

	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return fmt.Errorf("failed to open SQLite file for verification: %w", err)
	}
	defer db.Close()

	var integrity string
	if err := db.QueryRow(`PRAGMA integrity_check`).Scan(&integrity); err != nil {
		return fmt.Errorf("integrity check query failed: %w", err)
	}
	if integrity != "ok" {
		return fmt.Errorf("database integrity check failed: %s", integrity)
	}

	return nil
}

func removeSidecarSQLiteFiles(dbPath string) {
	_ = os.Remove(dbPath + "-wal")
	_ = os.Remove(dbPath + "-shm")
	_ = os.Remove(dbPath + "-journal")
}

func (h *BackupHandler) DownloadBackup(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeBackupJSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	if _, err := os.Stat(h.dbPath); os.IsNotExist(err) {
		writeBackupJSONError(w, http.StatusNotFound, "Database file not found")
		return
	}

	filename := fmt.Sprintf("upupa_backup_%s.db", time.Now().Format("20060102_150405"))

	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))

	http.ServeFile(w, r, h.dbPath)
}

func (h *BackupHandler) RestoreBackup(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeBackupJSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 512<<20)

	if err := r.ParseMultipartForm(32 << 20); err != nil {
		writeBackupJSONError(w, http.StatusBadRequest, "Invalid multipart form data")
		return
	}

	file, _, err := r.FormFile("file")
	if err != nil {
		writeBackupJSONError(w, http.StatusBadRequest, "Missing 'file' field in multipart form")
		return
	}
	defer file.Close()

	dir := filepath.Dir(h.dbPath)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		writeBackupJSONError(w, http.StatusInternalServerError, "Failed to prepare target directory")
		return
	}

	tmpFile, err := os.CreateTemp(dir, "upupa_restore_*.db")
	if err != nil {
		writeBackupJSONError(w, http.StatusInternalServerError, "Failed to create temporary restore file")
		return
	}
	tmpPath := tmpFile.Name()
	renamed := false
	defer func() {
		if !renamed {
			_ = os.Remove(tmpPath)
		}
	}()

	if _, err := io.Copy(tmpFile, file); err != nil {
		_ = tmpFile.Close()
		writeBackupJSONError(w, http.StatusInternalServerError, "Failed to save uploaded backup file")
		return
	}
	if err := tmpFile.Close(); err != nil {
		writeBackupJSONError(w, http.StatusInternalServerError, "Failed to finalize temporary file")
		return
	}

	if err := verifySQLiteFile(tmpPath); err != nil {
		writeBackupJSONError(w, http.StatusBadRequest, fmt.Sprintf("Backup validation failed: %v", err))
		return
	}

	safetyBackupPath := h.dbPath + ".pre_restore.bak"
	if existingData, readErr := os.ReadFile(h.dbPath); readErr == nil {
		if err := os.WriteFile(safetyBackupPath, existingData, 0o600); err != nil {
			writeBackupJSONError(w, http.StatusInternalServerError, "Failed to create pre-restore safety backup")
			return
		}
	} else if !os.IsNotExist(readErr) {
		writeBackupJSONError(w, http.StatusInternalServerError, "Failed to read current database for safety backup")
		return
	}

	removeSidecarSQLiteFiles(h.dbPath)

	if err := os.Rename(tmpPath, h.dbPath); err != nil {
		writeBackupJSONError(w, http.StatusInternalServerError, "Failed to replace database file")
		return
	}
	renamed = true

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "restored",
		"message": "Database backup restored successfully.",
	})
}
