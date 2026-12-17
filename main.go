package main

import (
	"fmt"
	"time"

	"github.com/vkopanja/pokedex-repl-bootdev/internal/pokeapi"
	"github.com/vkopanja/pokedex-repl-bootdev/internal/pokecache"
)

func main() {
	cache := pokecache.NewCache(15 * time.Second)

	cfg := &config{
		cache:        cache,
		pokedex:      make(map[string]pokeapi.PokemonResponse),
		nextPage:     nil,
		previousPage: nil,
		arg:          nil,
		commands: map[string]cliCommand{
			"exit": {
				name:        "exit",
				description: "Exit the Pokedex",
				callback:    commandExit,
			},
			"help": {
				name:        "help",
				description: "Displays a help message",
				callback:    showHelp,
			},
			"map": {
				name:        "map",
				description: "Fetches location data from PokeAPI",
				callback:    commandMap,
			},
			"mapb": {
				name:        "mapb",
				description: "Fetches location data from PokeAPI for previous page",
				callback:    commandMapBack,
			},
			"explore": {
				name:        "explore",
				description: "Explore a given PokeAPI location",
				callback:    commandExplore,
			},
			"catch": {
				name:        "catch",
				description: "Catch a Pokemon with a given name",
				callback:    commandCatch,
			},
			"inspect": {
				name:        "inspect",
				description: "Inspect a Pokemon from your pokedex",
				callback:    commandInspect,
			},
			"pokedex": {
				name:        "pokedex",
				description: "Displays your pokedex",
				callback: func(cfg *config) error {
					if len(cfg.pokedex) == 0 {
						fmt.Println("Your Pokedex is empty")
					} else {
						fmt.Println("Your Pokedex:")
						for k := range cfg.pokedex {
							fmt.Printf("- %s\n", k)
						}
					}
					return nil
				},
			},
		},
	}

	startRepl(cfg)
}
