package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"dunia-snack-erp/backend/internal/config"
	"github.com/go-chi/chi/v5"
)

func setupTestAuthHandler() (*AuthHandler, *chi.Mux) {
	cfg := &config.Config{
		AppPIN:      "123456",
		AppSecret:   "super-secret-test-key-32-chars-long",
		Environment: "testing",
	}
	h := NewAuthHandler(cfg)

	r := chi.NewRouter()
	r.Post("/api/auth/login", h.Login)
	r.Post("/api/auth/logout", h.Logout)
	r.Get("/api/auth/me", h.Me)

	r.Group(func(protected chi.Router) {
		protected.Use(h.AuthMiddleware)
		protected.Get("/api/protected-resource", func(w http.ResponseWriter, r *http.Request) {
			JSON(w, http.StatusOK, "Success", map[string]string{"secret": "data"})
		})
	})

	return h, r
}

func TestAuth_CorrectPIN(t *testing.T) {
	_, r := setupTestAuthHandler()

	body, _ := json.Marshal(map[string]string{"pin": "123456"})
	req := httptest.NewRequest("POST", "/api/auth/login", bytes.NewBuffer(body))
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var resp ResponseEnvelope
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	dataMap, ok := resp.Data.(map[string]interface{})
	if !ok || dataMap["authenticated"] != true {
		t.Fatalf("expected authenticated=true, got %v", resp.Data)
	}

	token, ok := dataMap["token"].(string)
	if !ok || token == "" {
		t.Fatalf("expected non-empty token")
	}

	// Verify cookie is set
	cookies := w.Result().Cookies()
	foundCookie := false
	for _, c := range cookies {
		if c.Name == "dunia_session" && c.Value == token {
			foundCookie = true
			if !c.HttpOnly {
				t.Errorf("cookie should be HttpOnly")
			}
		}
	}
	if !foundCookie {
		t.Errorf("expected dunia_session cookie to be set")
	}
}

func TestAuth_WrongPIN(t *testing.T) {
	_, r := setupTestAuthHandler()

	body, _ := json.Marshal(map[string]string{"pin": "9999"})
	req := httptest.NewRequest("POST", "/api/auth/login", bytes.NewBuffer(body))
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", w.Code)
	}
}

func TestAuth_ProtectedEndpointWithoutAuth(t *testing.T) {
	_, r := setupTestAuthHandler()

	req := httptest.NewRequest("GET", "/api/protected-resource", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401 for unauthenticated request, got %d", w.Code)
	}
}

func TestAuth_ProtectedEndpointWithBearerToken(t *testing.T) {
	h, r := setupTestAuthHandler()
	token, _ := h.GenerateSessionToken()

	req := httptest.NewRequest("GET", "/api/protected-resource", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200 with Bearer token, got %d", w.Code)
	}
}

func TestAuth_ProtectedEndpointWithCookie(t *testing.T) {
	h, r := setupTestAuthHandler()
	token, _ := h.GenerateSessionToken()

	req := httptest.NewRequest("GET", "/api/protected-resource", nil)
	req.AddCookie(&http.Cookie{Name: "dunia_session", Value: token})
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200 with Cookie, got %d", w.Code)
	}
}

func TestAuth_ProtectedEndpointWithPINHeader(t *testing.T) {
	_, r := setupTestAuthHandler()

	req := httptest.NewRequest("GET", "/api/protected-resource", nil)
	req.Header.Set("X-App-PIN", "123456")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200 with X-App-PIN header, got %d", w.Code)
	}
}

func TestAuth_Logout(t *testing.T) {
	_, r := setupTestAuthHandler()

	req := httptest.NewRequest("POST", "/api/auth/logout", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	cookies := w.Result().Cookies()
	for _, c := range cookies {
		if c.Name == "dunia_session" {
			if c.MaxAge != -1 {
				t.Errorf("expected MaxAge -1 for logout, got %d", c.MaxAge)
			}
		}
	}
}
