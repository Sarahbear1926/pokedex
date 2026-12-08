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

func TestCommandExploreCachesLocationArea(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.URL.Path != "/location-area/test-area/" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/location-area/test-area/")
		}
		fmt.Fprint(w, `{"pokemon_encounters":[{"pokemon":{"name":"pikachu"}},{"pokemon":{"name":"raichu"}}]}`)
	}))
	defer server.Close()

	cfg := &config{
		apiBaseURL: server.URL + "/",
		cache:      pokecache.NewCache(time.Minute),
	}
	for range 2 {
		if err := commandExplore(cfg, []string{"test-area"}); err != nil {
			t.Fatalf("commandExplore() returned error: %v", err)
		}
	}
	if got := requests.Load(); got != 1 {
		t.Fatalf("request count = %d, want 1 after exploring cached area", got)
	}
}

func TestCommandExploreRequiresAreaName(t *testing.T) {
	if err := commandExplore(&config{}, nil); err == nil {
		t.Fatal("commandExplore() with no area name returned no error")
	}
}
