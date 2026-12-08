package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"dunia-snack-erp/backend/internal/config"
)

func TestAuthLoginAndMiddleware(t *testing.T) {
	cfg := &config.Config{
		Environment: "development",
		AppPIN:      "123456",
		AppSecret:   "test_secret_key_for_unit_tests",
	}
	h := NewAuthHandler(cfg)

	// Invalid PIN -> 401
	badBody := bytes.NewBufferString(`{"pin":"000000"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", badBody)
	req.RemoteAddr = "127.0.0.1:1234"
	rec := httptest.NewRecorder()
	h.Login(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for wrong PIN, got %d", rec.Code)
	}

	// Valid PIN -> 200 + session cookie + token
	goodBody := bytes.NewBufferString(`{"pin":"123456"}`)
	req = httptest.NewRequest(http.MethodPost, "/api/auth/login", goodBody)
	req.RemoteAddr = "127.0.0.1:1234"
	rec = httptest.NewRecorder()
	h.Login(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for valid PIN, got %d: %s", rec.Code, rec.Body.String())
	}

	var env Response
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode login json: %v", err)
	}

	// Cookie auth passes middleware
	cookies := rec.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatal("expected session cookie to be set")
	}

	protected := h.AuthMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// Unauthenticated blocked
	unauthReq := httptest.NewRequest(http.MethodGet, "/api/variants", nil)
	unauthRec := httptest.NewRecorder()
	protected.ServeHTTP(unauthRec, unauthReq)
	if unauthRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without auth, got %d", unauthRec.Code)
	}

	// Cookie auth allowed
	cookieReq := httptest.NewRequest(http.MethodGet, "/api/variants", nil)
	cookieReq.AddCookie(cookies[0])
	cookieRec := httptest.NewRecorder()
	protected.ServeHTTP(cookieRec, cookieReq)
	if cookieRec.Code != http.StatusOK {
		t.Fatalf("expected 200 with session cookie, got %d", cookieRec.Code)
	}

	// /auth/me unauthenticated -> 200 OK with authenticated: false
	meUnauthReq := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	meUnauthRec := httptest.NewRecorder()
	h.Me(meUnauthRec, meUnauthReq)
	if meUnauthRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on unauthenticated /auth/me, got %d", meUnauthRec.Code)
	}
	var meUnauthEnv struct {
		Data struct {
			Authenticated bool `json:"authenticated"`
		} `json:"data"`
	}
	if err := json.Unmarshal(meUnauthRec.Body.Bytes(), &meUnauthEnv); err != nil {
		t.Fatalf("decode unauth me json: %v", err)
	}
	if meUnauthEnv.Data.Authenticated {
		t.Fatal("expected data.authenticated == false without cookie")
	}

	// /auth/me authenticated -> 200 OK with authenticated: true
	meAuthReq := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	meAuthReq.AddCookie(cookies[0])
	meAuthRec := httptest.NewRecorder()
	h.Me(meAuthRec, meAuthReq)
	if meAuthRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on authenticated /auth/me, got %d", meAuthRec.Code)
	}
	var meAuthEnv struct {
		Data struct {
			Authenticated bool `json:"authenticated"`
		} `json:"data"`
	}
	if err := json.Unmarshal(meAuthRec.Body.Bytes(), &meAuthEnv); err != nil {
		t.Fatalf("decode auth me json: %v", err)
	}
	if !meAuthEnv.Data.Authenticated {
		t.Fatal("expected data.authenticated == true with cookie")
	}
}
