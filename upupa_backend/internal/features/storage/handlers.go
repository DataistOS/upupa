// upupa_backend/internal/features/storage/handlers.go
package storage

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"upupa_backend/internal/store"

	"github.com/go-chi/chi/v5"
)

const (
	uploadDir         = "./storage/uploads"
	maxUploadFileSize = 10 << 20 // 10 MiB
)

type Handler struct {
	dbStore  *store.SQLiteStore
	provider Provider
}

func NewHandler(dbStore *store.SQLiteStore) *Handler {
	prov, err := NewProviderFromEnv()
	if err != nil {
		log.Printf("Storage provider fallback to local (%v)", err)
		prov = NewLocalProvider(uploadDir)
	}
	return &Handler{
		dbStore:  dbStore,
		provider: prov,
	}
}

func NewHandlerWithProvider(dbStore *store.SQLiteStore, provider Provider) *Handler {
	if provider == nil {
		provider = NewLocalProvider(uploadDir)
	}
	return &Handler{
		dbStore:  dbStore,
		provider: provider,
	}
}

func sanitizeKey(filename string) (string, bool) {
	cleaned := filepath.Base(strings.TrimSpace(filename))
	if cleaned == "" || cleaned == "." || cleaned == "/" || strings.Contains(cleaned, "..") {
		return "", false
	}
	return cleaned, true
}

func parseImageTransformQuery(r *http.Request) (ImageTransformOptions, bool, error) {
	q := r.URL.Query()
	thumbParam := strings.ToLower(strings.TrimSpace(q.Get("thumb")))
	isThumb := thumbParam == "1" || thumbParam == "true"

	var width, height int
	if wStr := strings.TrimSpace(q.Get("w")); wStr != "" {
		w, err := strconv.Atoi(wStr)
		if err != nil || w < 0 {
			return ImageTransformOptions{}, false, errors.New("invalid width parameter")
		}
		width = w
	}
	if hStr := strings.TrimSpace(q.Get("h")); hStr != "" {
		h, err := strconv.Atoi(hStr)
		if err != nil || h < 0 {
			return ImageTransformOptions{}, false, errors.New("invalid height parameter")
		}
		height = h
	}

	if isThumb && width == 0 && height == 0 {
		width = defaultThumbSize
		height = defaultThumbSize
	}

	hasTransform := width > 0 || height > 0
	return ImageTransformOptions{
		Width:   width,
		Height:  height,
		Quality: 85,
	}, hasTransform, nil
}

func (h *Handler) UploadFileHandler(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadFileSize)

	if err := r.ParseMultipartForm(maxUploadFileSize); err != nil {
		h.respondWithError(w, http.StatusBadRequest, "File size exceeds limit or invalid form")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		h.respondWithError(w, http.StatusBadRequest, "No file uploaded or invalid file field")
		return
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, maxUploadFileSize+1))
	if err != nil {
		h.respondWithError(w, http.StatusInternalServerError, "Failed to read uploaded file")
		return
	}
	if int64(len(data)) > maxUploadFileSize {
		h.respondWithError(w, http.StatusBadRequest, "File size exceeds 10MB limit")
		return
	}

	randBytes := make([]byte, 6)
	if _, err := rand.Read(randBytes); err != nil {
		h.respondWithError(w, http.StatusInternalServerError, "Failed to generate file identifier")
		return
	}
	fileHash := hex.EncodeToString(randBytes)

	baseOriginal := filepath.Base(header.Filename)
	if baseOriginal == "" || baseOriginal == "." {
		baseOriginal = "upload.bin"
	}
	safeFilename := fileHash + "_" + baseOriginal

	contentType := header.Header.Get("Content-Type")
	if contentType == "" || contentType == "application/octet-stream" {
		contentType = http.DetectContentType(data)
	}

	if err := h.provider.Put(r.Context(), safeFilename, data, contentType); err != nil {
		log.Printf("Error storing file '%s': %v", safeFilename, err)
		h.respondWithError(w, http.StatusInternalServerError, "Failed to save file in storage")
		return
	}

	h.respondWithJSON(w, http.StatusCreated, map[string]string{
		"filename": safeFilename,
		"original": header.Filename,
		"url":      "/api/v1/files/" + safeFilename,
	})
}

func (h *Handler) ServeFileHandler(w http.ResponseWriter, r *http.Request) {
	key, ok := sanitizeKey(chi.URLParam(r, "filename"))
	if !ok {
		h.respondWithError(w, http.StatusBadRequest, "Invalid filename")
		return
	}

	opts, hasTransform, err := parseImageTransformQuery(r)
	if err != nil {
		h.respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	data, contentType, err := h.provider.Get(r.Context(), key)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			h.respondWithError(w, http.StatusNotFound, "File not found")
			return
		}
		log.Printf("Error retrieving file '%s': %v", key, err)
		h.respondWithError(w, http.StatusInternalServerError, "Failed to retrieve file from storage")
		return
	}

	if contentType == "" {
		contentType = http.DetectContentType(data)
	}

	if hasTransform && IsSupportedImage(key, contentType) {
		transformed, outCT, trErr := TransformImage(data, contentType, opts)
		if trErr != nil {
			h.respondWithError(w, http.StatusBadRequest, trErr.Error())
			return
		}
		data = transformed
		if outCT != "" {
			contentType = outCT
		}
	}

	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func (h *Handler) DeleteFileHandler(w http.ResponseWriter, r *http.Request) {
	key, ok := sanitizeKey(chi.URLParam(r, "filename"))
	if !ok {
		h.respondWithError(w, http.StatusBadRequest, "Invalid filename")
		return
	}

	if err := h.provider.Delete(r.Context(), key); err != nil {
		log.Printf("Error deleting file '%s': %v", key, err)
		h.respondWithError(w, http.StatusInternalServerError, "Failed to delete file from storage")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) respondWithError(w http.ResponseWriter, code int, message string) {
	h.respondWithJSON(w, code, map[string]string{"error": message})
}

func (h *Handler) respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, err := json.Marshal(payload)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_, _ = w.Write(response)
}
