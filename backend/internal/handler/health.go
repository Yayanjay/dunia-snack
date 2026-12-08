package handler

import (
	"database/sql"
	"net/http"
)

type HealthHandler struct {
	db *sql.DB
}

func NewHealthHandler(db *sql.DB) *HealthHandler {
	return &HealthHandler{db: db}
}

func (h *HealthHandler) Check(w http.ResponseWriter, r *http.Request) {
	if err := h.db.PingContext(r.Context()); err != nil {
		JSONError(w, http.StatusServiceUnavailable, "Database SQLite tidak siap", "DB_UNAVAILABLE", nil)
		return
	}
	JSON(w, http.StatusOK, "OK", map[string]string{"status": "healthy", "engine": "sqlite"})
}
