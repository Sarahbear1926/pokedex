package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/url"
)

type Pokemon struct {
	Name           string        `json:"name"`
	BaseExperience int           `json:"base_experience"`
	Height         int           `json:"height"`
	Weight         int           `json:"weight"`
	Stats          []PokemonStat `json:"stats"`
	Types          []PokemonType `json:"types"`
}

type PokemonStat struct {
	BaseStat int `json:"base_stat"`
	Stat     struct {
		Name string `json:"name"`
	} `json:"stat"`
}

type PokemonType struct {
	Type struct {
		Name string `json:"name"`
	} `json:"type"`
}

func commandCatch(cfg *config, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: catch <pokemon_name>")
	}

	name := args[0]
	fmt.Printf("Throwing a Pokeball at %s...\n", name)

	endpoint := cfg.apiBaseURL + "pokemon/" + url.PathEscape(name) + "/"
	var pokemon Pokemon
	_, err := fetchCachedResponse(cfg, endpoint, func(responseBytes []byte) error {
		return json.Unmarshal(responseBytes, &pokemon)
	})
	if err != nil {
		return fmt.Errorf("couldn't catch %s: %w", name, err)
	}

	// A fixed roll threshold makes higher-base-experience Pokemon harder to catch.
	rollRange := pokemon.BaseExperience
	if rollRange < 1 {
		rollRange = 1
	}
	if rand.Intn(rollRange) > 40 {
		fmt.Printf("%s escaped!\n", pokemon.Name)
		return nil
	}

	cfg.pokedex[pokemon.Name] = pokemon
	fmt.Printf("%s was caught!\n", pokemon.Name)
	return nil
}
