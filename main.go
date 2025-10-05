package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/vkopanja/pokedex-repl-bootdev/internal/pokeapi"
	"github.com/vkopanja/pokedex-repl-bootdev/internal/pokecache"
)

type cliCommand struct {
	name        string
	description string
	callback    func(param *string) error
}

func main() {
	var commands map[string]cliCommand
	var nextPage *string
	var previousPage *string
	cache := pokecache.NewCache(15 * time.Second)

	commands = map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    func(param *string) error { return showHelp(commands) },
		},
		"map": {
			name:        "map",
			description: "Fetches location data from PokeAPI",
			callback: func(param *string) error {
				resp, err := pokeapi.FetchLocations(cache, nextPage)
				if err != nil {
					log.Fatalf("failed fetching PokeAPI locations: %s\n", err)
				}

				nextPage = resp.Next
				previousPage = resp.Previous

				for _, loc := range resp.Results {
					fmt.Println(loc.Name)
				}

				return nil
			},
		},
		"mapb": {
			name:        "mapb",
			description: "Fetches location data from PokeAPI for previous page",
			callback: func(param *string) error {
				resp, err := pokeapi.FetchLocations(cache, previousPage)
				if err != nil {
					log.Fatalf("failed fetching PokeAPI locations: %s\n", err)
				}

				nextPage = resp.Next
				previousPage = resp.Previous

				for _, loc := range resp.Results {
					fmt.Println(loc.Name)
				}

				return nil
			},
		},
		"explore": {
			name:        "explore",
			description: "Explore a given PokeAPI location",
			callback: func(param *string) error {
				resp, err := pokeapi.FetchLocationByName(cache, *param)
				if err != nil {
					return err
				}

				fmt.Println("Found Pokemon:")
				for _, pokeByLocation := range resp.PokemonEncounters {
					fmt.Printf("- %s\n", strings.ToLower(pokeByLocation.Pokemon.Name))
				}

				return nil
			},
		},
	}

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")

		if scanner.Scan() {
			words := strings.Fields(scanner.Text())
			if len(words) > 0 {
				command := strings.ToLower(words[0])
				if cmd, ok := commands[command]; !ok {
					fmt.Println("Unknown command")
				} else {
					if len(words) > 1 {
						if err := cmd.callback(&words[1]); err != nil {
							fmt.Println(err)
						}
					} else {
						if err := cmd.callback(nil); err != nil {
							fmt.Println(err)
						}
					}
				}
			}
		}
	}
}

func commandExit(_ *string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func showHelp(commands map[string]cliCommand) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println("")
	for k, v := range commands {
		fmt.Printf("%s: %s\n", k, v.description)
	}
	return nil
}
