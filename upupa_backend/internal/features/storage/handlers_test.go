// upupa_backend/internal/features/storage/handlers_test.go
package storage

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
)

func reqWithFilenameParam(method, target, filename string) *http.Request {
	req := httptest.NewRequest(method, target, nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("filename", filename)
	return req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
}

func TestStorageHandlers_UploadServeTransformAndDelete(t *testing.T) {
	prov := NewLocalProvider(t.TempDir())
	h := NewHandlerWithProvider(nil, prov)

	rawPNG := makeTestPNG(t, 120, 80)
	upReq := buildMultipartRequest(t, "/api/v1/files", nil, "file", "sample.png", rawPNG)
	upRec := httptest.NewRecorder()
	h.UploadFileHandler(upRec, upReq)

	if upRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 on upload, got %d; body=%s", upRec.Code, upRec.Body.String())
	}

	var upResp struct {
		Filename string `json:"filename"`
		URL      string `json:"url"`
	}
	if err := json.Unmarshal(upRec.Body.Bytes(), &upResp); err != nil {
		t.Fatalf("failed to parse upload response: %v", err)
	}
	if !strings.HasSuffix(upResp.Filename, "_sample.png") {
		t.Fatalf("unexpected saved filename %q", upResp.Filename)
	}

	serveReq := reqWithFilenameParam(http.MethodGet, "/api/v1/files/"+upResp.Filename+"?w=60", upResp.Filename)
	serveRec := httptest.NewRecorder()
	h.ServeFileHandler(serveRec, serveReq)

	if serveRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on serve transformed image, got %d", serveRec.Code)
	}
	decoded, _, err := image.Decode(bytes.NewReader(serveRec.Body.Bytes()))
	if err != nil {
		t.Fatalf("failed to decode served image: %v", err)
	}
	if decoded.Bounds().Dx() != 60 {
		t.Fatalf("expected width 60, got %d", decoded.Bounds().Dx())
	}

	delReq := reqWithFilenameParam(http.MethodDelete, "/api/v1/files/"+upResp.Filename, upResp.Filename)
	delRec := httptest.NewRecorder()
	h.DeleteFileHandler(delRec, delReq)

	if delRec.Code != http.StatusNoContent {
		t.Fatalf("expected 204 on delete, got %d", delRec.Code)
	}

	afterDelReq := reqWithFilenameParam(http.MethodGet, "/api/v1/files/"+upResp.Filename, upResp.Filename)
	afterDelRec := httptest.NewRecorder()
	h.ServeFileHandler(afterDelRec, afterDelReq)

	if afterDelRec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 after delete, got %d", afterDelRec.Code)
	}
}

func TestStorageHandlers_InvalidFilenameAndQuery(t *testing.T) {
	h := NewHandlerWithProvider(nil, NewLocalProvider(t.TempDir()))

	img := image.NewRGBA(image.Rect(0, 0, 10, 10))
	img.Set(0, 0, color.RGBA{R: 1, G: 2, B: 3, A: 255})
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	_ = h.provider.Put(context.Background(), "img.png", buf.Bytes(), "image/png")

	badWidthReq := reqWithFilenameParam(http.MethodGet, "/api/v1/files/img.png?w=-5", "img.png")
	badWidthRec := httptest.NewRecorder()
	h.ServeFileHandler(badWidthRec, badWidthReq)
	if badWidthRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for negative width, got %d", badWidthRec.Code)
	}
}
