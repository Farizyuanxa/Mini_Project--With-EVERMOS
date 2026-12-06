package utils

import (
	"encoding/json"
	"net/http"
)

// APIResponse represents the standard JSON envelope for HTTP responses.
type APIResponse struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
	Errors  any    `json:"errors,omitempty"`
	Data    any    `json:"data,omitempty"`
}

// WriteJSON encodes payload as JSON and writes it with the given HTTP status code.
func WriteJSON(w http.ResponseWriter, statusCode int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(payload)
}

// WriteSuccess writes a standardized success JSON response.
func WriteSuccess(w http.ResponseWriter, statusCode int, message string, data any) {
	WriteJSON(w, statusCode, APIResponse{
		Status:  true,
		Message: message,
		Data:    data,
	})
}

// WriteError writes a standardized error JSON response.
func WriteError(w http.ResponseWriter, statusCode int, message string, errs any) {
	WriteJSON(w, statusCode, APIResponse{
		Status:  false,
		Message: message,
		Errors:  errs,
	})
}
