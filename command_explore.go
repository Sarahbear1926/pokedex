package main

import (
	"encoding/json"
	"fmt"
	"net/url"
)

type locationAreaDetailResponse struct {
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

func commandExplore(cfg *config, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: explore <area_name>")
	}

	areaName := args[0]
	endpoint := cfg.apiBaseURL + "location-area/" + url.PathEscape(areaName) + "/"
	var data locationAreaDetailResponse
	_, err := fetchCachedResponse(cfg, endpoint, func(responseBytes []byte) error {
		return json.Unmarshal(responseBytes, &data)
	})
	if err != nil {
		return fmt.Errorf("couldn't explore %s: %w", areaName, err)
	}

	fmt.Printf("Exploring %s...\n", areaName)
	fmt.Println("Found Pokemon:")
	for _, encounter := range data.PokemonEncounters {
		fmt.Printf(" - %s\n", encounter.Pokemon.Name)
	}
	return nil
}
