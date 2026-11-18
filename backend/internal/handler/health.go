package handler

import (
	"net/http"
)

func HealthCheck(w http.ResponseWriter, r *http.Request) {
	status := map[string]string{
		"service": "dunia-snack-erp-api",
		"status":  "healthy",
		"version": "1.0.0",
	}
	JSON(w, http.StatusOK, "Service is healthy", status)
}
