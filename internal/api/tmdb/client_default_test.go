package tmdb

import (
	"os"
	"testing"
)

func TestNewClientDefaultsToTMDBBaseUrlWhenUnset(t *testing.T) {
	old, had := os.LookupEnv("TMDB__BaseUrl")
	if err := os.Unsetenv("TMDB__BaseUrl"); err != nil {
		t.Fatalf("failed to unset TMDB__BaseUrl: %v", err)
	}
	defer func() {
		if had {
			os.Setenv("TMDB__BaseUrl", old)
		} else {
			os.Unsetenv("TMDB__BaseUrl")
		}
	}()

	client := NewClient("test-key")
	if client.baseUrl != "https://api.themoviedb.org/3" {
		t.Fatalf("expected default base URL https://api.themoviedb.org/3, got %q", client.baseUrl)
	}
}
