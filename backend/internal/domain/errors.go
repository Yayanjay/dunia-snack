package domain

import "net/http"

type DomainError struct {
	Status  int    `json:"-"`
	Code    string `json:"code"`
	Message string `json:"message"`
	Details any    `json:"details,omitempty"`
}

func (e *DomainError) Error() string {
	return e.Message
}

func ErrBadRequest(code, msg string, details ...any) *DomainError {
	var d any
	if len(details) > 0 {
		d = details[0]
	}
	return &DomainError{Status: http.StatusBadRequest, Code: code, Message: msg, Details: d}
}

func ErrNotFound(code, msg string) *DomainError {
	return &DomainError{Status: http.StatusNotFound, Code: code, Message: msg}
}

func ErrConflict(code, msg string) *DomainError {
	return &DomainError{Status: http.StatusConflict, Code: code, Message: msg}
}

func ErrUnprocessable(code, msg string, details ...any) *DomainError {
	var d any
	if len(details) > 0 {
		d = details[0]
	}
	return &DomainError{Status: http.StatusUnprocessableEntity, Code: code, Message: msg, Details: d}
}

func ErrUnauthorized(code, msg string) *DomainError {
	return &DomainError{Status: http.StatusUnauthorized, Code: code, Message: msg}
}
