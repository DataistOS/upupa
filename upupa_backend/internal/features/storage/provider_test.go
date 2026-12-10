// upupa_backend/internal/features/storage/provider_test.go
package storage

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLocalProvider_PutGetExistsDeleteAndTraversalGuard(t *testing.T) {
	ctx := context.Background()
	tmpDir := t.TempDir()
	prov := NewLocalProvider(tmpDir)

	payload := []byte("hello-upupa-storage")
	if err := prov.Put(ctx, "nested/doc.txt", payload, "text/plain"); err != nil {
		t.Fatalf("Put failed: %v", err)
	}

	exists, err := prov.Exists(ctx, "nested/doc.txt")
	if err != nil {
		t.Fatalf("Exists failed: %v", err)
	}
	if !exists {
		t.Fatal("expected file to exist after Put")
	}

	got, _, err := prov.Get(ctx, "nested/doc.txt")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("expected %q, got %q", string(payload), string(got))
	}

	if err := prov.Delete(ctx, "nested/doc.txt"); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	existsAfterDelete, err := prov.Exists(ctx, "nested/doc.txt")
	if err != nil {
		t.Fatalf("Exists after Delete failed: %v", err)
	}
	if existsAfterDelete {
		t.Fatal("expected file not to exist after Delete")
	}

	if err := prov.Delete(ctx, "nested/nonexistent.txt"); err != nil {
		t.Fatalf("Delete nonexistent should not fail: %v", err)
	}

	if err := prov.Put(ctx, "../outside.txt", []byte("x"), ""); err == nil {
		t.Fatal("expected error for path traversal key")
	}
	if _, _, err := prov.Get(ctx, "../../etc/passwd"); err == nil {
		t.Fatal("expected error for path traversal key in Get")
	}
}

func TestS3Provider_PutGetExistsDeleteWithMockServer(t *testing.T) {
	ctx := context.Background()
	stored := make(map[string][]byte)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := strings.TrimPrefix(r.URL.Path, "/test-bucket/")
		switch r.Method {
		case http.MethodPut:
			body, err := io.ReadAll(r.Body)
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			stored[key] = body
			w.WriteHeader(http.StatusOK)
		case http.MethodGet:
			data, ok := stored[key]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			w.Header().Set("Content-Type", "application/octet-stream")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(data)
		case http.MethodHead:
			if _, ok := stored[key]; !ok {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			w.WriteHeader(http.StatusOK)
		case http.MethodDelete:
			delete(stored, key)
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}))
	defer srv.Close()

	prov, err := NewS3Provider(Config{
		Driver:       "s3",
		Endpoint:     srv.URL,
		Region:       "us-east-1",
		Bucket:       "test-bucket",
		AccessKey:    "test-access",
		SecretKey:    "test-secret",
		UsePathStyle: true,
		HTTPClient:   srv.Client(),
	})
	if err != nil {
		t.Fatalf("NewS3Provider failed: %v", err)
	}

	content := []byte("s3-object-payload")
	if err := prov.Put(ctx, "avatars/user1.bin", content, "application/octet-stream"); err != nil {
		t.Fatalf("S3 Put failed: %v", err)
	}

	exists, err := prov.Exists(ctx, "avatars/user1.bin")
	if err != nil || !exists {
		t.Fatalf("S3 Exists failed: exists=%v, err=%v", exists, err)
	}

	got, ct, err := prov.Get(ctx, "avatars/user1.bin")
	if err != nil {
		t.Fatalf("S3 Get failed: %v", err)
	}
	if !bytes.Equal(got, content) {
		t.Fatalf("expected %q, got %q", string(content), string(got))
	}
	if ct == "" {
		t.Fatal("expected non-empty content type")
	}

	if err := prov.Delete(ctx, "avatars/user1.bin"); err != nil {
		t.Fatalf("S3 Delete failed: %v", err)
	}

	_, _, err = prov.Get(ctx, "avatars/user1.bin")
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected os.ErrNotExist after delete, got %v", err)
	}
}

func TestLoadConfigFromEnvAndNewProviderFromEnv(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("UPUPA_STORAGE_DRIVER", "local")
	t.Setenv("UPUPA_STORAGE_LOCAL_DIR", filepath.Join(tmpDir, "uploads"))

	cfg := LoadConfigFromEnv()
	if cfg.Driver != "local" {
		t.Fatalf("expected driver 'local', got %q", cfg.Driver)
	}

	prov, err := NewProviderFromEnv()
	if err != nil {
		t.Fatalf("NewProviderFromEnv failed: %v", err)
	}
	if prov == nil {
		t.Fatal("expected non-nil provider")
	}

	t.Setenv("UPUPA_STORAGE_DRIVER", "unknown-driver")
	if _, err := NewProviderFromEnv(); err == nil {
		t.Fatal("expected error for unsupported driver")
	}
}
