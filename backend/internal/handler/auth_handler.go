package handler

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"dunia-snack-erp/backend/internal/config"
	"github.com/go-chi/chi/v5"
)

type failBucket struct {
	count   int
	resetAt time.Time
}

type AuthHandler struct {
	cfg    *config.Config
	mu     sync.Mutex
	failed map[string]*failBucket
}

func NewAuthHandler(cfg *config.Config) *AuthHandler {
	return &AuthHandler{
		cfg:    cfg,
		failed: make(map[string]*failBucket),
	}
}

type LoginRequest struct {
	PIN string `json:"pin"`
}

type LoginResponse struct {
	Authenticated bool   `json:"authenticated"`
	Token         string `json:"token"`
	ExpiresIn     int64  `json:"expires_in"`
}

func (h *AuthHandler) GenerateSessionToken() (string, int64) {
	const validity = 30 * 24 * 3600
	ts := time.Now().Unix()
	payload := fmt.Sprintf("dunia_owner:%d", ts)

	mac := hmac.New(sha256.New, []byte(h.cfg.AppSecret))
	mac.Write([]byte(payload))
	sig := hex.EncodeToString(mac.Sum(nil))

	return fmt.Sprintf("%x.%s", ts, sig), int64(validity)
}

func (h *AuthHandler) ValidateSessionToken(token string) bool {
	parts := strings.Split(token, ".")
	if len(parts) != 2 {
		return false
	}

	tsInt, err := strconv.ParseInt(parts[0], 16, 64)
	if err != nil {
		return false
	}
	if time.Now().Unix() > tsInt+(30*24*3600) {
		return false
	}

	payload := fmt.Sprintf("dunia_owner:%d", tsInt)
	mac := hmac.New(sha256.New, []byte(h.cfg.AppSecret))
	mac.Write([]byte(payload))
	expectedSig := hex.EncodeToString(mac.Sum(nil))

	return subtle.ConstantTimeCompare([]byte(parts[1]), []byte(expectedSig)) == 1
}

func (h *AuthHandler) clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func (h *AuthHandler) isRateLimited(ip string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	b, ok := h.failed[ip]
	if !ok {
		return false
	}
	if time.Now().After(b.resetAt) {
		delete(h.failed, ip)
		return false
	}
	return b.count >= 10
}

func (h *AuthHandler) recordFailure(ip string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	now := time.Now()
	b, ok := h.failed[ip]
	if !ok || now.After(b.resetAt) {
		h.failed[ip] = &failBucket{count: 1, resetAt: now.Add(10 * time.Minute)}
		return
	}
	b.count++
}

func (h *AuthHandler) clearFailures(ip string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.failed, ip)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	ip := h.clientIP(r)
	if h.isRateLimited(ip) {
		JSONError(w, http.StatusTooManyRequests, "Terlalu banyak percobaan PIN gagal, coba lagi nanti", "RATE_LIMITED", nil)
		return
	}

	var req LoginRequest
	if err := DecodeJSON(w, r, &req); err != nil {
		HandleError(w, err)
		return
	}

	if subtle.ConstantTimeCompare([]byte(strings.TrimSpace(req.PIN)), []byte(h.cfg.AppPIN)) != 1 {
		h.recordFailure(ip)
		time.Sleep(150 * time.Millisecond)
		JSONError(w, http.StatusUnauthorized, "PIN yang Anda masukkan salah", "INVALID_PIN", nil)
		return
	}
	h.clearFailures(ip)

	token, expiresIn := h.GenerateSessionToken()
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

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     "dunia_session",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	JSON(w, http.StatusOK, "Logout berhasil", map[string]bool{"authenticated": false})
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	if h.IsRequestAuthenticated(r) {
		JSON(w, http.StatusOK, "Authenticated", map[string]any{
			"authenticated": true,
			"role":          "owner",
		})
		return
	}
	JSON(w, http.StatusOK, "Unauthenticated", map[string]any{
		"authenticated": false,
	})
}

func (h *AuthHandler) IsRequestAuthenticated(r *http.Request) bool {
	if cookie, err := r.Cookie("dunia_session"); err == nil && cookie.Value != "" {
		if h.ValidateSessionToken(cookie.Value) {
			return true
		}
	}

	authHeader := r.Header.Get("Authorization")
	if strings.HasPrefix(authHeader, "Bearer ") {
		token := strings.TrimPrefix(authHeader, "Bearer ")
		if h.ValidateSessionToken(token) {
			return true
		}
	}

	if pinHeader := r.Header.Get("X-App-PIN"); pinHeader != "" {
		if subtle.ConstantTimeCompare([]byte(pinHeader), []byte(h.cfg.AppPIN)) == 1 {
			return true
		}
	}

	return false
}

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
