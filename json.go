package main

import (
	"encoding/json"
	"net/http"
)


func parseJSON(data []byte) (map[string]interface{}, error) {
	var result map[string]interface{}
	err := json.Unmarshal(data, &result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func respondWithJSON(w http.ResponseWriter, statusCode int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	// Encode writes directly to w (the ResponseWriter) - no return value needed!
	// The JSON is automatically sent to the client through w
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		// Error handling (status code already sent, but we can log it)
		return
	}
}      

func respondWithError(w http.ResponseWriter, statusCode int, message string) {
	respondWithJSON(w, statusCode, map[string]string{"error": message})
}