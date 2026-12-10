// upupa_backend/internal/features/auth/handlers_test.go
package auth

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"upupa_backend/internal/store"
	pkgauth "upupa_backend/pkg/auth"
	"upupa_backend/pkg/models"
)

func newAuthTestHandler(t *testing.T) *Handler {
	t.Helper()
	st, err := store.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatalf("NewSQLiteStore failed: %v", err)
	}
	t.Cleanup(func() {
		_ = st.DB().Close()
	})
	if err := st.InitSchema(); err != nil {
		t.Fatalf("InitSchema failed: %v", err)
	}

	now := time.Now().UTC()
	if _, err := st.CreateCollection(models.Collection{
		ID:      "col_users",
		Name:    "users",
		Type:    models.CollectionTypeBase,
		Created: now,
		Updated: now,
	}); err != nil {
		t.Fatalf("CreateCollection users failed: %v", err)
	}

	return NewHandler(st)
}

func TestRegisterAndLoginHandlers(t *testing.T) {
	h := newAuthTestHandler(t)

	regBody := []byte(`{"email":"member@upupa.local","password":"StrongPassword123!"}`)
	regReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(regBody))
	regRec := httptest.NewRecorder()
	h.RegisterHandler(regRec, regReq)

	if regRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 on RegisterHandler, got %d; body=%s", regRec.Code, regRec.Body.String())
	}

	var regResp authResponse
	if err := json.Unmarshal(regRec.Body.Bytes(), &regResp); err != nil {
		t.Fatalf("unmarshal register response failed: %v", err)
	}
	if regResp.Token == "" || regResp.User.Email != "member@upupa.local" || regResp.User.PasswordHash != "" {
		t.Fatalf("unexpected register response: %+v", regResp)
	}

	userID, err := pkgauth.ValidateJWT(regResp.Token)
	if err != nil || userID != regResp.User.ID {
		t.Fatalf("expected valid JWT for user %q, got userID=%q err=%v", regResp.User.ID, userID, err)
	}

	dupReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(regBody))
	dupRec := httptest.NewRecorder()
	h.RegisterHandler(dupRec, dupReq)
	if dupRec.Code != http.StatusConflict {
		t.Fatalf("expected 409 on duplicate email registration, got %d", dupRec.Code)
	}

	badLoginReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(`{"email":"member@upupa.local","password":"WrongPassword"}`))
	badLoginRec := httptest.NewRecorder()
	h.LoginHandler(badLoginRec, badLoginReq)
	if badLoginRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on wrong password, got %d", badLoginRec.Code)
	}

	okLoginReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(`{"email":"member@upupa.local","password":"StrongPassword123!"}`))
	okLoginRec := httptest.NewRecorder()
	h.LoginHandler(okLoginRec, okLoginReq)
	if okLoginRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on valid login, got %d; body=%s", okLoginRec.Code, okLoginRec.Body.String())
	}

	var loginResp authResponse
	if err := json.Unmarshal(okLoginRec.Body.Bytes(), &loginResp); err != nil {
		t.Fatalf("unmarshal login response failed: %v", err)
	}
	if loginResp.Token == "" || loginResp.User.PasswordHash != "" {
		t.Fatalf("unexpected login response: %+v", loginResp)
	}
}
