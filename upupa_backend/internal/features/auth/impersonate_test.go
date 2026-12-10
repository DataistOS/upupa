// upupa_backend/internal/features/auth/impersonate_test.go
package auth

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestImpersonateHandler(t *testing.T) {
	getReq := httptest.NewRequest(http.MethodGet, "/api/v1/auth/impersonate", nil)
	getRec := httptest.NewRecorder()
	ImpersonateHandler(getRec, getReq)
	if getRec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 for GET on ImpersonateHandler, got %d", getRec.Code)
	}

	emptyIDReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/impersonate", bytes.NewBufferString(`{"user_id":""}`))
	emptyIDRec := httptest.NewRecorder()
	ImpersonateHandler(emptyIDRec, emptyIDReq)
	if emptyIDRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when user_id is empty, got %d", emptyIDRec.Code)
	}

	badJSONReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/impersonate", bytes.NewBufferString(`{invalid`))
	badJSONRec := httptest.NewRecorder()
	ImpersonateHandler(badJSONRec, badJSONReq)
	if badJSONRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid JSON, got %d", badJSONRec.Code)
	}

	okReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/impersonate", bytes.NewBufferString(`{"user_id":"usr_99"}`))
	okRec := httptest.NewRecorder()
	ImpersonateHandler(okRec, okReq)

	if okRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for valid impersonate request, got %d; body=%s", okRec.Code, okRec.Body.String())
	}

	var resp struct {
		Token        string `json:"token"`
		RefreshToken string `json:"refresh_token"`
		Record       struct {
			ID    string `json:"id"`
			Email string `json:"email"`
		} `json:"record"`
	}
	if err := json.Unmarshal(okRec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal impersonate response: %v", err)
	}
	if resp.Token == "" || resp.RefreshToken == "" || resp.Record.ID != "usr_99" {
		t.Fatalf("unexpected impersonate response: %+v", resp)
	}
}
