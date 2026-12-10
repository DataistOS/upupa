// upupa_backend/internal/features/backup/backup_test.go
package backup

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	_ "github.com/mattn/go-sqlite3"
)

func createValidSQLiteBytes(t *testing.T, tableSQL string) []byte {
	t.Helper()
	tmpDir := t.TempDir()
	dbFile := filepath.Join(tmpDir, "sample.db")

	db, err := sql.Open("sqlite3", dbFile)
	if err != nil {
		t.Fatalf("sql.Open failed: %v", err)
	}
	if _, err := db.Exec(tableSQL); err != nil {
		_ = db.Close()
		t.Fatalf("exec tableSQL failed: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("db.Close failed: %v", err)
	}

	data, err := os.ReadFile(dbFile)
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	return data
}

func TestBackupHandler_DownloadAndRestoreFlow(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "upupa.db")
	initialBytes := createValidSQLiteBytes(t, `CREATE TABLE items (id TEXT PRIMARY KEY, name TEXT); INSERT INTO items VALUES ('1', 'old');`)
	if err := os.WriteFile(dbPath, initialBytes, 0o600); err != nil {
		t.Fatalf("WriteFile initial db failed: %v", err)
	}

	h := NewHandler(dbPath)

	dlReq := httptest.NewRequest(http.MethodGet, "/api/v1/backup", nil)
	dlRec := httptest.NewRecorder()
	h.DownloadBackup(dlRec, dlReq)

	if dlRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on DownloadBackup, got %d; body=%s", dlRec.Code, dlRec.Body.String())
	}
	if !bytes.Equal(dlRec.Body.Bytes(), initialBytes) {
		t.Fatal("downloaded backup bytes do not match database file")
	}

	restoredBytes := createValidSQLiteBytes(t, `CREATE TABLE items (id TEXT PRIMARY KEY, name TEXT); INSERT INTO items VALUES ('2', 'new');`)
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", "backup.db")
	if err != nil {
		t.Fatalf("CreateFormFile failed: %v", err)
	}
	if _, err := part.Write(restoredBytes); err != nil {
		t.Fatalf("part.Write failed: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("writer.Close failed: %v", err)
	}

	rsReq := httptest.NewRequest(http.MethodPost, "/api/v1/backup/restore", &body)
	rsReq.Header.Set("Content-Type", writer.FormDataContentType())
	rsRec := httptest.NewRecorder()
	h.RestoreBackup(rsRec, rsReq)

	if rsRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on RestoreBackup, got %d; body=%s", rsRec.Code, rsRec.Body.String())
	}

	var resp map[string]interface{}
	if err := json.Unmarshal(rsRec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("json.Unmarshal failed: %v", err)
	}
	if resp["status"] != "restored" {
		t.Fatalf("expected status 'restored', got %#v", resp["status"])
	}

	if _, err := os.Stat(dbPath + ".pre_restore.bak"); err != nil {
		t.Fatalf("expected safety backup file to exist: %v", err)
	}
}

func TestBackupHandler_RejectsInvalidBackupFile(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "upupa.db")
	h := NewHandler(dbPath)

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, _ := writer.CreateFormFile("file", "corrupt.db")
	_, _ = part.Write([]byte("not-a-sqlite-database"))
	_ = writer.Close()

	req := httptest.NewRequest(http.MethodPost, "/api/v1/backup/restore", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	rec := httptest.NewRecorder()
	h.RestoreBackup(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid backup file, got %d", rec.Code)
	}
}
