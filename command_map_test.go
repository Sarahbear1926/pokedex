package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Sarahbear1926/pokedex/internal/pokecache"
)

func TestFetchLocationAreasCachesAndExpiresResponses(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		fmt.Fprint(w, `{"count":1,"next":"","previous":"","results":[{"name":"test-area"}]}`)
	}))
	defer server.Close()

	cfg := &config{cache: pokecache.NewCache(25 * time.Millisecond)}
	if err := fetchLocationAreas(cfg, server.URL); err != nil {
		t.Fatalf("first fetch returned error: %v", err)
	}
	if err := fetchLocationAreas(cfg, server.URL); err != nil {
		t.Fatalf("cached fetch returned error: %v", err)
	}
	if got := requests.Load(); got != 1 {
		t.Fatalf("request count after cache hit = %d, want 1", got)
	}

	time.Sleep(60 * time.Millisecond)
	if err := fetchLocationAreas(cfg, server.URL); err != nil {
		t.Fatalf("fetch after expiration returned error: %v", err)
	}
	if got := requests.Load(); got != 2 {
		t.Fatalf("request count after expiration = %d, want 2", got)
	}
}
