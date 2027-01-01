package auth

import (
	"net/http"
	"testing"
)

func Test_GetApiKeyWithEmptyHeaders_ReturnsNoAuthHeaderIncludedError(t *testing.T) {
	header := http.Header{}
	key, err := GetAPIKey(header)
	if err == nil || key != "" {
		t.Fatalf("Should've returned an error after passing empty headers, got %s instead", key)
	}
}

func Test_GetApiKeyWithMalformedAuthorizationHeader_ReturnsError(t *testing.T) {
	header := http.Header{}
	header.Set("Authorization", "Bearertoken1234")

	key, err := GetAPIKey(header)
	if err == nil {
		t.Fatalf("Expected an error after passing a malformed token, got key %s with no error", key)
	}
}
