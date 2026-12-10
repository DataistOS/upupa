// upupa_backend/internal/features/storage/media_sync_test.go
package storage

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"upupa_backend/internal/store"
	"upupa_backend/pkg/models"
)

type fakeRecordRepo struct {
	records map[string]models.Record
	updated []models.Record
}

func newFakeRecordRepo() *fakeRecordRepo {
	return &fakeRecordRepo{
		records: make(map[string]models.Record),
	}
}

func (f *fakeRecordRepo) key(colID, recID string) string {
	return colID + "::" + recID
}

func (f *fakeRecordRepo) CreateRecord(r models.Record) (*models.Record, error) {
	f.records[f.key(r.CollectionID, r.ID)] = r
	return &r, nil
}

func (f *fakeRecordRepo) GetByID(collectionID, recordID string) (*models.Record, error) {
	rec, ok := f.records[f.key(collectionID, recordID)]
	if !ok {
		return nil, http.ErrNoCookie
	}
	copyRec := rec
	return &copyRec, nil
}

func (f *fakeRecordRepo) Update(r models.Record) error {
	f.records[f.key(r.CollectionID, r.ID)] = r
	f.updated = append(f.updated, r)
	return nil
}

func (f *fakeRecordRepo) DeleteRecord(collectionID, recordID string) error {
	delete(f.records, f.key(collectionID, recordID))
	return nil
}

func (f *fakeRecordRepo) ListRecords(collectionID string, _ store.ListOptions) ([]models.Record, error) {
	return nil, nil
}

func buildMultipartRequest(t *testing.T, url string, fields map[string]string, fileField, fileName string, content []byte) *http.Request {
	t.Helper()
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)

	for k, v := range fields {
		if err := writer.WriteField(k, v); err != nil {
			t.Fatalf("WriteField %s failed: %v", k, err)
		}
	}

	if fileName != "" {
		part, err := writer.CreateFormFile(fileField, fileName)
		if err != nil {
			t.Fatalf("CreateFormFile failed: %v", err)
		}
		if _, err := part.Write(content); err != nil {
			t.Fatalf("part.Write failed: %v", err)
		}
	}

	if err := writer.Close(); err != nil {
		t.Fatalf("writer.Close failed: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, url, &buf)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	return req
}

func TestMediaSyncHandler_MethodAndMissingFile(t *testing.T) {
	h := NewMediaSyncHandler(nil)
	h.TempUploadDir = t.TempDir()

	getReq := httptest.NewRequest(http.MethodGet, "/sync", nil)
	getRec := httptest.NewRecorder()
	h.SyncFileHandler(getRec, getReq)
	if getRec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 for GET, got %d", getRec.Code)
	}

	badReq := buildMultipartRequest(t, "/sync", map[string]string{"collection": "posts"}, "file", "", nil)
	badRec := httptest.NewRecorder()
	h.SyncFileHandler(badRec, badReq)
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for missing file/temp_filename, got %d", badRec.Code)
	}
}

func TestMediaSyncHandler_SuccessAndRecordUpdate(t *testing.T) {
	var receivedCollection, receivedSlug, receivedFilename string
	var receivedBytes []byte

	hmSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedCollection = r.FormValue("collection")
		receivedSlug = r.FormValue("slug")
		f, fh, err := r.FormFile("file")
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		defer f.Close()
		receivedFilename = fh.Filename
		receivedBytes, _ = io.ReadAll(f)

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"success":       true,
			"relative_path": "daftarche/my-slug/avatar.jpg",
			"assigned_path": "/media/daftarche/my-slug/avatar.jpg",
			"file_name":     "avatar.jpg",
		})
	}))
	defer hmSrv.Close()

	repo := newFakeRecordRepo()
	_, _ = repo.CreateRecord(models.Record{
		ID:           "rec_1",
		CollectionID: "col_daftarche",
		Data:         map[string]interface{}{"slug": "my-slug"},
	})

	h := NewMediaSyncHandler(repo)
	h.TempUploadDir = t.TempDir()
	h.HuMaNagerURL = hmSrv.URL
	h.HTTPClient = hmSrv.Client()

	req := buildMultipartRequest(
		t,
		"/sync",
		map[string]string{
			"collection":    "daftarche",
			"collection_id": "col_daftarche",
			"record_id":     "rec_1",
		},
		"file",
		"photo.png",
		[]byte("fake-image-bytes"),
	)

	rec := httptest.NewRecorder()
	h.SyncFileHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d; body=%s", rec.Code, rec.Body.String())
	}
	if receivedCollection != "daftarche" || receivedSlug != "my-slug" {
		t.Fatalf("unexpected form values: col=%q slug=%q", receivedCollection, receivedSlug)
	}
	if receivedFilename != "avatar.jpg" {
		t.Fatalf("expected forced filename avatar.jpg, got %q", receivedFilename)
	}
	if !bytes.Equal(receivedBytes, []byte("fake-image-bytes")) {
		t.Fatal("uploaded bytes mismatch")
	}

	updatedRec, err := repo.GetByID("col_daftarche", "rec_1")
	if err != nil {
		t.Fatalf("GetByID failed: %v", err)
	}
	if gotPath := updatedRec.Data["avatarpath"]; gotPath != "daftarche/my-slug/avatar.jpg" {
		t.Fatalf("expected avatarpath 'daftarche/my-slug/avatar.jpg', got %#v", gotPath)
	}
}

func TestMediaSyncHandler_BadGatewayOnUpstreamFailure(t *testing.T) {
	hmSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("upstream boom"))
	}))
	defer hmSrv.Close()

	h := NewMediaSyncHandler(nil)
	h.TempUploadDir = t.TempDir()
	h.HuMaNagerURL = hmSrv.URL
	h.HTTPClient = hmSrv.Client()

	req := buildMultipartRequest(t, "/sync", nil, "file", "test.txt", []byte("data"))
	resp := httptest.NewRecorder()
	h.SyncFileHandler(resp, req)

	if resp.Code != http.StatusBadGateway {
		t.Fatalf("expected 502 on upstream failure, got %d", resp.Code)
	}
}
