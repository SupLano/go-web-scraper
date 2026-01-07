package auth

import (
	"errors"
	"net/http"
	"strings"
)

//ExtractApiKey extracts apikey from header of http request
//auth header value is "Bearer x-api-key value"
func ExtractApiKey(r *http.Request) (string, error) {
	apiKey := r.Header.Get("Authorization")
	apiKey = strings.TrimPrefix(apiKey, "Bearer ")
	if apiKey == "" {
		return "", errors.New("api key not found")
	}
	return apiKey, nil
}