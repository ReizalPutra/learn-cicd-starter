package auth

import (
	"net/http"
	"testing"
)

func TestGetAPIKey(t *testing.T) {
	t.Run("returns API key", func(t *testing.T) {
		header := http.Header{}
		header.Set("Authorization", "ApiKey test-api-key")

		key, err := GetAPIKey(header)
		if err != nil {
			t.Fatalf("GetAPIKey() returned an unexpected error: %v", err)
		}
		if key != "test-api-key" {
			t.Errorf("GetAPIKey() = %q, want %q", key, "test-api-key")
		}
	})

	t.Run("returns error when header is missing", func(t *testing.T) {
		_, err := GetAPIKey(http.Header{})
		if err == nil {
			t.Fatal("GetAPIKey() returned nil error, want an error")
		}
	})
}
