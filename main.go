package main

import (
	"time"

	"github.com/Sarahbear1926/pokedex/internal/pokecache"
)

func main() {
	cfg := &config{
		apiBaseURL:       "https://pokeapi.co/api/v2/",
		nextLocationsURL: "https://pokeapi.co/api/v2/location-area?offset=0&limit=20",
		cache:            pokecache.NewCache(5 * time.Minute),
		pokedex:          make(map[string]Pokemon),
		commands: map[string]cliCommand{
			"exit": {
				name:        "exit",
				description: "Exit the Pokedex",
				callback:    commandExit,
			},
			"help": {
				name:        "help",
				description: "Displays a help message",
				callback:    commandHelp,
			},
			"map": {
				name:        "map",
				description: "Show the next 20 location areas",
				callback:    commandMap,
			},
			"mapb": {
				name:        "mapb",
				description: "Show the previous 20 location areas",
				callback:    commandMapBack,
			},
			"explore": {
				name:        "explore",
				description: "List the Pokemon in a location area",
				callback:    commandExplore,
			},
			"catch": {
				name:        "catch",
				description: "Attempt to catch a Pokemon",
				callback:    commandCatch,
			},
			"inspect": {
				name:        "inspect",
				description: "View details about a caught Pokemon",
				callback:    commandInspect,
			},
		},
	}
	startRepl(cfg)
}
