package main

import "fmt"

func commandHelp(cfg *config, args []string) error {
	fmt.Println(`Welcome to the Pokedex!
Usage:

help: Displays a help message
exit: Exit the Pokedex
map: Show the next 20 location areas
mapb: Show the previous 20 location areas
explore <area_name>: List the Pokemon in a location area
catch <pokemon_name>: Attempt to catch a Pokemon
inspect <pokemon_name>: View details about a caught Pokemon`)
	return nil
}
