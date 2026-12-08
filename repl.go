package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/Sarahbear1926/pokedex/internal/pokecache"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*config, []string) error
}

type config struct {
	commands             map[string]cliCommand
	apiBaseURL           string
	nextLocationsURL     string
	previousLocationsURL string
	cache                *pokecache.Cache
	pokedex              map[string]Pokemon
}

func cleanInput(text string) []string {
	return strings.Fields(strings.ToLower(text))
}

func startRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")

		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				fmt.Fprintln(os.Stderr, "Error reading input:", err)
			}
			return
		}

		words := cleanInput(scanner.Text())
		if len(words) == 0 {
			continue
		}

		command, ok := cfg.commands[words[0]]
		if !ok {
			fmt.Println("Unknown command")
			continue
		}

		if err := command.callback(cfg, words[1:]); err != nil {
			fmt.Println(err)
		}
	}
}
