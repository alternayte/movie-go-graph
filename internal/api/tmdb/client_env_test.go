package tmdb

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func TestNewClientUsesTMDBBaseUrlForAllRequests(t *testing.T) {
	var mu sync.Mutex
	var paths []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		paths = append(paths, r.URL.Path)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"id":1,"page":1,"results":[{"id":1}],"total_pages":1,"total_results":1}`)
	}))
	defer server.Close()

	baseURL := server.URL + "/3"
	t.Setenv("TMDB__BaseUrl", baseURL)
	client := NewClient("test-key")

	if _, err := client.GetMovie(1); err != nil {
		t.Fatalf("GetMovie returned error: %v", err)
	}
	if _, err := client.MovieChanges(); err != nil {
		t.Fatalf("MovieChanges returned error: %v", err)
	}
	if _, err := client.FetchMovies(1, time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatalf("FetchMovies returned error: %v", err)
	}
	if _, err := client.FetchSimilarMovies(1); err != nil {
		t.Fatalf("FetchSimilarMovies returned error: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(paths) != 4 {
		t.Fatalf("expected 4 requests to the configured base URL, got %d: %v", len(paths), paths)
	}
	for _, p := range paths {
		if len(p) < 2 || p[:2] != "/3" {
			t.Errorf("request path %q does not use configured base URL path /3", p)
		}
	}
}
