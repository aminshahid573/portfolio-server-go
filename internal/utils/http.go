package utils

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// ResponseEnvelope standardizes JSON responses across handlers.
type ResponseEnvelope struct {
	Data  interface{} `json:"data,omitempty"`
	Meta  interface{} `json:"meta,omitempty"`
	Error string      `json:"error,omitempty"`
}

// RespondSuccess writes a JSON success payload with optional metadata.
func RespondSuccess(w http.ResponseWriter, status int, data interface{}, meta interface{}) error {
	return respondJSON(w, status, ResponseEnvelope{
		Data: data,
		Meta: meta,
	})
}

// RespondError writes a JSON error payload.
func RespondError(w http.ResponseWriter, status int, message string) error {
	return respondJSON(w, status, ResponseEnvelope{Error: message})
}

// EnsureMethod short-circuits the handler if the method doesn't match.
func EnsureMethod(w http.ResponseWriter, r *http.Request, method string) bool {
	if r.Method != method {
		_ = RespondError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return false
	}
	return true
}

// DecodeJSONBody safely reads and decodes a JSON body with optional limits.
func DecodeJSONBody(w http.ResponseWriter, r *http.Request, dst interface{}, maxBytes int64) error {
	body := r.Body
	if maxBytes > 0 {
		body = http.MaxBytesReader(w, r.Body, maxBytes)
	}
	defer body.Close()

	decoder := json.NewDecoder(body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(dst); err != nil {
		return err
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return fmt.Errorf("request body must contain only a single JSON object")
	}

	return nil
}

func respondJSON(w http.ResponseWriter, status int, data interface{}) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		return fmt.Errorf("encode response: %w", err)
	}
	return nil
}
