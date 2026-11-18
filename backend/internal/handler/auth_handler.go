package handler

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"dunia-snack-erp/backend/internal/config"
	"github.com/go-chi/chi/v5"
)

type AuthHandler struct {
	cfg *config.Config
}

func NewAuthHandler(cfg *config.Config) *AuthHandler {
	return &AuthHandler{cfg: cfg}
}

type LoginRequest struct {
	PIN string `json:"pin"`
}

type LoginResponse struct {
	Authenticated bool   `json:"authenticated"`
	Token         string `json:"token"`
	ExpiresIn     int64  `json:"expires_in"`
}

// GenerateSessionToken creates a stateless HMAC-signed token valid for 30 days
func (h *AuthHandler) GenerateSessionToken() (string, int64) {
	const validity = 30 * 24 * 3600 // 30 days in seconds
	ts := time.Now().Unix()
	payload := fmt.Sprintf("dunia_owner:%d", ts)

	mac := hmac.New(sha256.New, []byte(h.cfg.AppSecret))
	mac.Write([]byte(payload))
	sig := hex.EncodeToString(mac.Sum(nil))

	token := fmt.Sprintf("%x.%s", ts, sig)
	return token, int64(validity)
}

// ValidateSessionToken verifies the HMAC signature and expiration
func (h *AuthHandler) ValidateSessionToken(token string) bool {
	parts := strings.Split(token, ".")
	if len(parts) != 2 {
		return false
	}

	tsInt, err := strconv.ParseInt(parts[0], 16, 64)
	if err != nil {
		return false
	}

	// Check 30 days expiration
	if time.Now().Unix() > tsInt+(30*24*3600) {
		return false
	}

	payload := fmt.Sprintf("dunia_owner:%d", tsInt)
	mac := hmac.New(sha256.New, []byte(h.cfg.AppSecret))
	mac.Write([]byte(payload))
	expectedSig := hex.EncodeToString(mac.Sum(nil))

	return subtle.ConstantTimeCompare([]byte(parts[1]), []byte(expectedSig)) == 1
}

// Login verifies the owner/cashier PIN and issues a session cookie + bearer token
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		JSONError(w, http.StatusBadRequest, "Invalid request body", "BAD_REQUEST", nil)
		return
	}

	// Constant-time compare PIN to prevent timing side-channel attacks
	expectedPIN := h.cfg.AppPIN
	if subtle.ConstantTimeCompare([]byte(req.PIN), []byte(expectedPIN)) != 1 {
		// Delay slightly to thwart brute force
		time.Sleep(300 * time.Millisecond)
		JSONError(w, http.StatusUnauthorized, "PIN yang Anda masukkan salah", "INVALID_PIN", nil)
		return
	}

	token, expiresIn := h.GenerateSessionToken()

	// Set HTTP-only secure cookie
	isProd := h.cfg.Environment == "production"
	http.SetCookie(w, &http.Cookie{
		Name:     "dunia_session",
		Value:    token,
		Path:     "/",
		MaxAge:   int(expiresIn),
		HttpOnly: true,
		Secure:   isProd,
		SameSite: http.SameSiteLaxMode,
	})

	JSON(w, http.StatusOK, "Login berhasil", LoginResponse{
		Authenticated: true,
		Token:         token,
		ExpiresIn:     expiresIn,
	})
}

// Logout clears the session cookie
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     "dunia_session",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
	})

	JSON(w, http.StatusOK, "Logout berhasil", map[string]bool{"authenticated": false})
}

// Me checks current authentication status
func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	if h.IsRequestAuthenticated(r) {
		JSON(w, http.StatusOK, "Authenticated", map[string]interface{}{
			"authenticated": true,
			"role":          "owner",
		})
		return
	}

	JSONError(w, http.StatusUnauthorized, "Belum terautentikasi", "UNAUTHORIZED", map[string]bool{"authenticated": false})
}

// IsRequestAuthenticated checks cookie, Bearer token, or X-App-PIN
func (h *AuthHandler) IsRequestAuthenticated(r *http.Request) bool {
	// 1. Check HTTP-only Cookie
	if cookie, err := r.Cookie("dunia_session"); err == nil && cookie.Value != "" {
		if h.ValidateSessionToken(cookie.Value) {
			return true
		}
	}

	// 2. Check Authorization: Bearer <token>
	authHeader := r.Header.Get("Authorization")
	if strings.HasPrefix(authHeader, "Bearer ") {
		token := strings.TrimPrefix(authHeader, "Bearer ")
		if h.ValidateSessionToken(token) {
			return true
		}
	}

	// 3. Check X-App-PIN / Idempotency automated test header
	if pinHeader := r.Header.Get("X-App-PIN"); pinHeader != "" {
		if subtle.ConstantTimeCompare([]byte(pinHeader), []byte(h.cfg.AppPIN)) == 1 {
			return true
		}
	}

	return false
}

// AuthMiddleware protects routes from unauthenticated access
func (h *AuthHandler) AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !h.IsRequestAuthenticated(r) {
			JSONError(w, http.StatusUnauthorized, "Akses ditolak: Silakan masukkan PIN toko", "UNAUTHORIZED", nil)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (h *AuthHandler) RegisterRoutes(r chi.Router) {
	r.Post("/auth/login", h.Login)
	r.Post("/auth/logout", h.Logout)
	r.Get("/auth/me", h.Me)
}
