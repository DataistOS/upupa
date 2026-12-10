// upupa_backend/internal/features/auth/otp_test.go
package auth

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"
)

func TestOTP_RequestAndLoginFlow(t *testing.T) {
	email := "otp-user@upupa.local"
	t.Cleanup(func() {
		otpStorage.Lock()
		delete(otpStorage.codes, email)
		otpStorage.Unlock()
	})

	getReq := httptest.NewRequest(http.MethodGet, "/api/v1/auth/otp/request", nil)
	getRec := httptest.NewRecorder()
	RequestOTPHandler(getRec, getReq)
	if getRec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 for GET on RequestOTPHandler, got %d", getRec.Code)
	}

	reqBody := []byte(`{"email":"otp-user@upupa.local"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/otp/request", bytes.NewReader(reqBody))
	rec := httptest.NewRecorder()
	RequestOTPHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on RequestOTPHandler, got %d; body=%s", rec.Code, rec.Body.String())
	}

	otpStorage.Lock()
	saved, ok := otpStorage.codes[email]
	otpStorage.Unlock()
	if !ok || saved.Code == "" {
		t.Fatalf("expected non-empty OTP stored for %s, got ok=%v code=%q", email, ok, saved.Code)
	}
	if _, err := strconv.Atoi(saved.Code); err != nil {
		t.Fatalf("expected numeric OTP code for %s, got %q: %v", email, saved.Code, err)
	}

	badBody, _ := json.Marshal(OTPLoginRequest{Email: email, Code: "000000"})
	badReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/otp/login", bytes.NewReader(badBody))
	badRec := httptest.NewRecorder()
	LoginOTPHandler(badRec, badReq)
	if badRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on invalid OTP code, got %d", badRec.Code)
	}

	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/auth/otp/request", bytes.NewReader(reqBody))
	rec2 := httptest.NewRecorder()
	RequestOTPHandler(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("expected 200 on second RequestOTPHandler, got %d", rec2.Code)
	}

	otpStorage.Lock()
	validCode := otpStorage.codes[email].Code
	otpStorage.Unlock()

	okBody, _ := json.Marshal(OTPLoginRequest{Email: email, Code: validCode})
	okReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/otp/login", bytes.NewReader(okBody))
	okRec := httptest.NewRecorder()
	LoginOTPHandler(okRec, okReq)

	if okRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on valid OTP login, got %d; body=%s", okRec.Code, okRec.Body.String())
	}

	replayReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/otp/login", bytes.NewReader(okBody))
	replayRec := httptest.NewRecorder()
	LoginOTPHandler(replayRec, replayReq)
	if replayRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on replayed OTP code, got %d", replayRec.Code)
	}
}

func TestOTP_ExpiredCodeRejected(t *testing.T) {
	email := "expired-otp@upupa.local"
	otpStorage.Lock()
	otpStorage.codes[email] = otpRecord{
		Code:      "123456",
		ExpiresAt: time.Now().Add(-1 * time.Minute),
	}
	otpStorage.Unlock()

	t.Cleanup(func() {
		otpStorage.Lock()
		delete(otpStorage.codes, email)
		otpStorage.Unlock()
	})

	body, _ := json.Marshal(OTPLoginRequest{Email: email, Code: "123456"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/otp/login", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	LoginOTPHandler(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for expired OTP code, got %d", rec.Code)
	}
}
