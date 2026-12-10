// upupa_backend/internal/features/auth/mfa_test.go
package auth

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSetupMFAHandler(t *testing.T) {
	getReq := httptest.NewRequest(http.MethodGet, "/api/v1/auth/mfa/setup", nil)
	getRec := httptest.NewRecorder()
	SetupMFAHandler(getRec, getReq)
	if getRec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 for GET on SetupMFAHandler, got %d", getRec.Code)
	}

	postReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/mfa/setup", nil)
	postRec := httptest.NewRecorder()
	SetupMFAHandler(postRec, postReq)

	if postRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for POST on SetupMFAHandler, got %d; body=%s", postRec.Code, postRec.Body.String())
	}

	var resp MFASetupResponse
	if err := json.Unmarshal(postRec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal MFASetupResponse: %v", err)
	}
	if resp.Secret == "" || !strings.HasPrefix(resp.QRCodeURL, "otpauth://totp/") {
		t.Fatalf("unexpected MFASetupResponse payload: %+v", resp)
	}
}

func TestVerifyMFAHandler(t *testing.T) {
	getReq := httptest.NewRequest(http.MethodGet, "/api/v1/auth/mfa/verify", nil)
	getRec := httptest.NewRecorder()
	VerifyMFAHandler(getRec, getReq)
	if getRec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 for GET on VerifyMFAHandler, got %d", getRec.Code)
	}

	badReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/mfa/verify", bytes.NewBufferString(`{bad-json`))
	badRec := httptest.NewRecorder()
	VerifyMFAHandler(badRec, badReq)
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid JSON on VerifyMFAHandler, got %d", badRec.Code)
	}

	okReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/mfa/verify", bytes.NewBufferString(`{"email":"user@upupa.local","code":"123456"}`))
	okRec := httptest.NewRecorder()
	VerifyMFAHandler(okRec, okReq)

	if okRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for valid request on VerifyMFAHandler, got %d; body=%s", okRec.Code, okRec.Body.String())
	}

	var resp map[string]interface{}
	if err := json.Unmarshal(okRec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal VerifyMFAHandler response: %v", err)
	}
	if resp["success"] != true {
		t.Fatalf("expected success=true, got %#v", resp["success"])
	}
}
