package handler

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"dunia-snack-erp/backend/internal/domain"
)

type Response struct {
	StatusCode int        `json:"status_code"`
	Message    string     `json:"message"`
	Timestamp  string     `json:"timestamp"`
	Data       any        `json:"data,omitempty"`
	Error      *ErrorBody `json:"error,omitempty"`
}

type ErrorBody struct {
	Code    string `json:"code"`
	Details any    `json:"details,omitempty"`
}

func JSON(w http.ResponseWriter, status int, message string, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(Response{
		StatusCode: status,
		Message:    message,
		Timestamp:  time.Now().UTC().Format(time.RFC3339),
		Data:       data,
	})
}

func JSONError(w http.ResponseWriter, status int, message, code string, details any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(Response{
		StatusCode: status,
		Message:    message,
		Timestamp:  time.Now().UTC().Format(time.RFC3339),
		Error: &ErrorBody{
			Code:    code,
			Details: details,
		},
	})
}

func DecodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1MB body guard
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		if errors.Is(err, io.EOF) {
			return domain.ErrBadRequest("EMPTY_BODY", "Body permintaan tidak boleh kosong")
		}
		if strings.Contains(err.Error(), "http: request body too large") {
			return &domain.DomainError{Status: http.StatusRequestEntityTooLarge, Code: "BODY_TOO_LARGE", Message: "Ukuran payload melebihi batas 1MB"}
		}
		return domain.ErrBadRequest("INVALID_JSON", "Format JSON tidak valid")
	}
	return nil
}

func HandleError(w http.ResponseWriter, err error) {
	var dErr *domain.DomainError
	if errors.As(err, &dErr) {
		JSONError(w, dErr.Status, dErr.Message, dErr.Code, dErr.Details)
		return
	}
	log.Printf("ERROR internal handler failure: %v", err)
	JSONError(w, http.StatusInternalServerError, "Terjadi kesalahan internal server", "INTERNAL_ERROR", nil)
}
