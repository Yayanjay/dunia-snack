package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"
)

type ResponseEnvelope struct {
	StatusCode int         `json:"status_code"`
	Message    string      `json:"message"`
	Timestamp  string      `json:"timestamp"`
	Data       interface{} `json:"data,omitempty"`
	Error      interface{} `json:"error,omitempty"`
}

type PaginationMetadata struct {
	Page       int  `json:"page"`
	Limit      int  `json:"limit"`
	TotalItems int  `json:"total_items"`
	TotalPages int  `json:"total_pages"`
	HasNext    bool `json:"has_next"`
	HasPrev    bool `json:"has_prev"`
}

type PaginatedData struct {
	Items      interface{}        `json:"items"`
	Pagination PaginationMetadata `json:"pagination"`
}

func JSON(w http.ResponseWriter, statusCode int, message string, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	resp := ResponseEnvelope{
		StatusCode: statusCode,
		Message:    message,
		Timestamp:  time.Now().UTC().Format(time.RFC3339),
		Data:       data,
	}

	_ = json.NewEncoder(w).Encode(resp)
}

func JSONPaginated(w http.ResponseWriter, statusCode int, message string, items interface{}, page, limit, totalItems int) {
	totalPages := 0
	if limit > 0 {
		totalPages = (totalItems + limit - 1) / limit
	}

	pagData := PaginatedData{
		Items: items,
		Pagination: PaginationMetadata{
			Page:       page,
			Limit:      limit,
			TotalItems: totalItems,
			TotalPages: totalPages,
			HasNext:    page < totalPages,
			HasPrev:    page > 1,
		},
	}

	JSON(w, statusCode, message, pagData)
}

func JSONError(w http.ResponseWriter, statusCode int, message, errorCode string, details interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	errObj := map[string]interface{}{
		"code": errorCode,
	}
	if details != nil {
		errObj["details"] = details
	}

	resp := ResponseEnvelope{
		StatusCode: statusCode,
		Message:    message,
		Timestamp:  time.Now().UTC().Format(time.RFC3339),
		Error:      errObj,
	}

	_ = json.NewEncoder(w).Encode(resp)
}

func WriteJSON(w http.ResponseWriter, statusCode int, message string, data interface{}) {
	JSON(w, statusCode, message, data)
}

func WritePaginated(w http.ResponseWriter, statusCode int, message string, items interface{}, page, limit, totalItems int) {
	JSONPaginated(w, statusCode, message, items, page, limit, totalItems)
}

func WriteError(w http.ResponseWriter, statusCode int, message string) {
	JSONError(w, statusCode, message, "ERROR", nil)
}

func parsePagination(r *http.Request) (int, int) {
	page := 1
	if p, err := strconv.Atoi(r.URL.Query().Get("page")); err == nil && p > 0 {
		page = p
	}

	limit := 20
	if l, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && l > 0 {
		limit = l
	}
	return page, limit
}
