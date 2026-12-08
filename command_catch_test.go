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

func TestCommandCatchCachesPokemonAndAddsCaughtPokemon(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.URL.Path != "/pokemon/pikachu/" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/pokemon/pikachu/")
		}
		fmt.Fprint(w, `{"name":"pikachu","base_experience":1,"height":4,"weight":60,"stats":[{"base_stat":35,"stat":{"name":"hp"}}],"types":[{"type":{"name":"electric"}}]}`)
	}))
	defer server.Close()

	cfg := &config{
		apiBaseURL: server.URL + "/",
		cache:      pokecache.NewCache(time.Minute),
		pokedex:    make(map[string]Pokemon),
	}
	for range 2 {
		if err := commandCatch(cfg, []string{"pikachu"}); err != nil {
			t.Fatalf("commandCatch() returned error: %v", err)
		}
	}

	if got := requests.Load(); got != 1 {
		t.Fatalf("request count = %d, want 1 after cached catch", got)
	}
	if pokemon, ok := cfg.pokedex["pikachu"]; !ok || pokemon.Name != "pikachu" {
		t.Fatalf("Pokedex does not contain caught pikachu: %#v", cfg.pokedex)
	} else {
		if pokemon.Height != 4 || pokemon.Weight != 60 {
			t.Errorf("stored height/weight = %d/%d, want 4/60", pokemon.Height, pokemon.Weight)
		}
		if len(pokemon.Stats) != 1 || pokemon.Stats[0].Stat.Name != "hp" || pokemon.Stats[0].BaseStat != 35 {
			t.Errorf("stored stats = %#v, want hp 35", pokemon.Stats)
		}
		if len(pokemon.Types) != 1 || pokemon.Types[0].Type.Name != "electric" {
			t.Errorf("stored types = %#v, want electric", pokemon.Types)
		}
	}
}

func TestCommandCatchRequiresPokemonName(t *testing.T) {
	if err := commandCatch(&config{}, nil); err == nil {
		t.Fatal("commandCatch() with no Pokemon name returned no error")
	}
}
