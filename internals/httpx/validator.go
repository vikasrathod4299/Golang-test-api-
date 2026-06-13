// Package httpx provides utilities for handling HTTP requests and responses in a web server.
package httpx

import (
	"encoding/json"
	"net/http"
)

type Validatable interface {
	Validate() map[string]string
}

func DecodeAndValidate(w http.ResponseWriter, r *http.Request, dst Validatable) bool {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(dst); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON body"})
		return false
	}

	if decoder.More() {
		w.WriteHeader(http.StatusBadRequest)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"error": "Multiple JSON objects not allowed"})
		return false
	}

	if validationErrors := dst.Validate(); len(validationErrors) > 0 {
		w.WriteHeader(http.StatusBadRequest)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"error":   "Validation failed",
			"details": validationErrors,
		})
		return false
	}

	return true
}
