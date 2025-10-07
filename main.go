package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"math/rand/v2"
	"os"
	"strings"
	"time"

	"github.com/chzyer/readline"
	"github.com/vkopanja/pokedex-repl-bootdev/internal/pokeapi"
	"github.com/vkopanja/pokedex-repl-bootdev/internal/pokecache"
)

type cliCommand struct {
	name        string
	description string
	callback    func(param *string) error
}

func main() {
	pokedex := make(map[string]pokeapi.PokemonResponse)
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
				return commandMap(cache, &nextPage, &previousPage)
			},
		},
		"mapb": {
			name:        "mapb",
			description: "Fetches location data from PokeAPI for previous page",
			callback: func(param *string) error {
				return commandMapBack(cache, &nextPage, &previousPage)
			},
		},
		"explore": {
			name:        "explore",
			description: "Explore a given PokeAPI location",
			callback: func(param *string) error {
				return commandExplore(cache, param)
			},
		},
		"catch": {
			name:        "catch",
			description: "Catch a Pokemon with a given name",
			callback: func(param *string) error {
				return commandCatch(cache, param, &pokedex)
			},
		},
		"inspect": {
			name:        "inspect",
			description: "Inspect a Pokemon from your pokedex",
			callback: func(param *string) error {
				return commandInspect(param, &pokedex)
			},
		},
		"pokedex": {
			name:        "pokedex",
			description: "Displays your pokedex",
			callback: func(param *string) error {
				if len(pokedex) == 0 {
					fmt.Println("Your Pokedex is empty")
				} else {
					fmt.Println("Your Pokedex:")
					for k := range pokedex {
						fmt.Printf("- %s\n", k)
					}
				}
				return nil
			},
		},
	}

	rl, err := readline.NewEx(&readline.Config{
		Prompt:          "Pokedex > ",
		HistoryFile:     os.TempDir() + "/.pokedex_history",
		InterruptPrompt: "^C",
	})
	if err != nil {
		log.Fatal(err)
	}
	defer func(rl *readline.Instance) {
		err := rl.Close()
		if err != nil {
		}
	}(rl)

	for {
		line, err := rl.Readline()
		if err == io.EOF || errors.Is(err, readline.ErrInterrupt) {
			break
		}
		if err != nil {
			fmt.Println(err)
			break
		}

		words := strings.Fields(line)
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

func commandMap(cache *pokecache.Cache, nextPage, previousPage **string) error {
	resp, err := pokeapi.FetchLocations(cache, *nextPage)
	if err != nil {
		log.Fatalf("failed fetching PokeAPI locations: %s\n", err)
	}

	*nextPage = resp.Next
	*previousPage = resp.Previous

	for _, loc := range resp.Results {
		fmt.Println(loc.Name)
	}

	return nil
}

func commandMapBack(cache *pokecache.Cache, nextPage, previousPage **string) error {
	resp, err := pokeapi.FetchLocations(cache, *previousPage)
	if err != nil {
		log.Fatalf("failed fetching PokeAPI locations: %s\n", err)
	}

	*nextPage = resp.Next
	*previousPage = resp.Previous

	for _, loc := range resp.Results {
		fmt.Println(loc.Name)
	}

	return nil
}

func commandExplore(cache *pokecache.Cache, param *string) error {
	resp, err := pokeapi.FetchLocationByName(cache, *param)
	if err != nil {
		return err
	}

	fmt.Println("Found Pokemon:")
	for _, pokeByLocation := range resp.PokemonEncounters {
		fmt.Printf("- %s\n", strings.ToLower(pokeByLocation.Pokemon.Name))
	}

	return nil
}

func commandCatch(cache *pokecache.Cache, param *string, pokedex *map[string]pokeapi.PokemonResponse) error {
	resp, err := pokeapi.FetchPokemonInfoByName(cache, *param)
	if err != nil {
		return err
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", resp.Name)
	chance := float64(rand.IntN(resp.BaseExperience)) * 1.5
	if chance >= float64(resp.BaseExperience) {
		(*pokedex)[resp.Name] = *resp
		fmt.Printf("%s was caught!\n", resp.Name)
		fmt.Printf("You may now inspect it with the inspect command\n")
	} else {
		fmt.Printf("%s escaped!\n", resp.Name)
	}
	return nil
}

func commandInspect(param *string, pokedex *map[string]pokeapi.PokemonResponse) error {
	if pokemon, ok := (*pokedex)[*param]; !ok {
		fmt.Printf("you have not caught that pokemon\n")
	} else {
		fmt.Printf("Name: %s\n", pokemon.Name)
		fmt.Printf("Height: %d\n", pokemon.Height)
		fmt.Printf("Weight: %d\n", pokemon.Weight)
		fmt.Printf("Stats:\n")
		for _, stat := range pokemon.Stats {
			fmt.Printf("\t- %s: %d\n", stat.Stat.Name, stat.BaseStat)
		}
		fmt.Printf("Types:\n")
		for _, type_ := range pokemon.Types {
			fmt.Printf("\t- %s\n", type_.Type.Name)
		}
	}
	return nil
}
