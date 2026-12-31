// Package response provides shared HTTP response helpers for API handlers.
package response

import (
	"encoding/json"
	"log"
	"net/http"
)

// WriteJSON encodes response as JSON with the application/json content type.
func WriteJSON(w http.ResponseWriter, response any) {
	WriteJSONStatus(w, http.StatusOK, response)
}

// WriteJSONStatus is WriteJSON with an explicit status code, such as 201.
func WriteJSONStatus(w http.ResponseWriter, status int, response any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("write response: %v", err)
	}
}
