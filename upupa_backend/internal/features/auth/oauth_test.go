// upupa_backend/internal/features/auth/oauth_test.go
package auth

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGetOAuthURLHandler(t *testing.T) {
	// Non-GET methods should return 405 Method Not Allowed.
	postReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/oauth2?provider=google", nil)
	postRec := httptest.NewRecorder()
	GetOAuthURLHandler(postRec, postReq)
	if postRec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 for POST on GetOAuthURLHandler, got %d", postRec.Code)
	}

	// Missing provider query parameter should return 400 Bad Request.
	missingReq := httptest.NewRequest(http.MethodGet, "/api/v1/auth/oauth2", nil)
	missingRec := httptest.NewRecorder()
	GetOAuthURLHandler(missingRec, missingReq)
	if missingRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when provider is missing, got %d", missingRec.Code)
	}

	// Unsupported provider should return 400 Bad Request.
	unsupportedReq := httptest.NewRequest(http.MethodGet, "/api/v1/auth/oauth2?provider=gitlab", nil)
	unsupportedRec := httptest.NewRecorder()
	GetOAuthURLHandler(unsupportedRec, unsupportedReq)
	if unsupportedRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for unsupported provider, got %d", unsupportedRec.Code)
	}

	// Supported providers should return 200 OK with an HTTPS URL.
	for _, prov := range []string{"google", "github"} {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/oauth2?provider="+prov, nil)
		rec := httptest.NewRecorder()
		GetOAuthURLHandler(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200 for provider %s, got %d; body=%s", prov, rec.Code, rec.Body.String())
		}

		var resp OAuthUrlResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatalf("failed to unmarshal OAuthUrlResponse for %s: %v", prov, err)
		}
		if !strings.HasPrefix(resp.URL, "https://") {
			t.Fatalf("expected https URL for provider %s, got %q", prov, resp.URL)
		}
	}
}

func TestOAuthAuthHandler(t *testing.T) {
	// Non-POST methods should return 405 Method Not Allowed.
	getReq := httptest.NewRequest(http.MethodGet, "/api/v1/auth/oauth2/auth", nil)
	getRec := httptest.NewRecorder()
	OAuthAuthHandler(getRec, getReq)
	if getRec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 for GET on OAuthAuthHandler, got %d", getRec.Code)
	}

	// Invalid JSON payload should return 400 Bad Request.
	badReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/oauth2/auth", bytes.NewBufferString(`{invalid`))
	badRec := httptest.NewRecorder()
	OAuthAuthHandler(badRec, badReq)
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid JSON on OAuthAuthHandler, got %d", badRec.Code)
	}

	// Valid OAuth code exchange request should return tokens and provider record.
	okReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/oauth2/auth", bytes.NewBufferString(`{"provider":"github","code":"auth-code-123"}`))
	okRec := httptest.NewRecorder()
	OAuthAuthHandler(okRec, okReq)

	if okRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for valid request on OAuthAuthHandler, got %d; body=%s", okRec.Code, okRec.Body.String())
	}

	var resp struct {
		Token        string `json:"token"`
		RefreshToken string `json:"refresh_token"`
		Record       struct {
			Email    string `json:"email"`
			Provider string `json:"provider"`
		} `json:"record"`
	}
	if err := json.Unmarshal(okRec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal OAuthAuthHandler response: %v", err)
	}
	if resp.Token == "" || resp.RefreshToken == "" || resp.Record.Provider != "github" {
		t.Fatalf("unexpected OAuthAuthHandler response: %+v", resp)
	}
}
