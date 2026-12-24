package handler

import (
	"encoding/json"
	"net/http"
)

func responseWithJSON(w http.ResponseWriter, statusCode int, payload interface{}, contentType string) {
	w.Header().Set("Content-type", contentType)
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(payload)
}

func responseWithError(w http.ResponseWriter, statusCode int, message string, contentType string) {
	responseWithJSON(w, statusCode, map[string]string{"message": message}, contentType)
}
