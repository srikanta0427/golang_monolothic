package httpx

import (
	"encoding/json"
	"net/http"
)

// for nested error response
type ErrorEnvlope struct {
	Error ErrorResponse `json:"error"`
}

type ErrorResponse struct {
	Message string `json:"message"`
	Code string `json:"code"`
}

// Error is a helper function to send error response in JSON format
func Error(w http.ResponseWriter, status int, msg , code string) {
	w.Header().Set("Content-Type","application/json")
	w.WriteHeader(int(status))

	_ = json.NewEncoder(w).Encode(ErrorEnvlope{
		Error: ErrorResponse{
			Message: msg,
			Code: code,
		},
	})
}