// upupa_backend/internal/features/backup/backup.go
package backup

import (
	"bytes"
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

func (h *BackupHandler) DownloadBackup(w http.ResponseWriter, r *http.Request) {
	if _, err := os.Stat(h.dbPath); os.IsNotExist(err) {
		writeBackupJSONError(w, http.StatusNotFound, "Database file not found")
		return
	}

	filename := fmt.Sprintf("upupa_backup_%s.db", time.Now().Format("20060102_150405"))

	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))

	http.ServeFile(w, r, h.dbPath)
}

func (h *BackupHandler) RestoreBackup(w http.ResponseWriter, r *http.Request) {
	// محدودیت حجم آپلود فایل بکاپ به ۵۱۲ مگابایت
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
	if err := os.MkdirAll(dir, 0o755); err != nil {
		writeBackupJSONError(w, http.StatusInternalServerError, "Failed to prepare target directory")
		return
	}

	tmpFile, err := os.CreateTemp(dir, "upupa_restore_*.db")
	if err != nil {
		writeBackupJSONError(w, http.StatusInternalServerError, "Failed to create temporary restore file")
		return
	}
	tmpPath := tmpFile.Name()
	defer func() {
		_ = os.Remove(tmpPath)
	}()

	var buf bytes.Buffer
	if _, err := io.Copy(io.MultiWriter(tmpFile, &buf), file); err != nil {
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

	// ساخت نسخه پشتیبان اضطراری پیش از جایگزینی
	safetyBackupPath := h.dbPath + ".pre_restore.bak"
	if _, err := os.Stat(h.dbPath); err == nil {
		if err := os.WriteFile(safetyBackupPath, mustReadFile(h.dbPath), 0o644); err != nil {
			writeBackupJSONError(w, http.StatusInternalServerError, "Failed to create pre-restore safety backup")
			return
		}
	}

	if err := os.Rename(tmpPath, h.dbPath); err != nil {
		writeBackupJSONError(w, http.StatusInternalServerError, "Failed to replace database file")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "restored",
		"message": "Database backup restored successfully.",
	})
}

func mustReadFile(path string) []byte {
	data, err := os.ReadFile(path)
	if err != nil {
		return []byte{}
	}
	return data
}