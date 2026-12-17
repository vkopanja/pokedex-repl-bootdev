package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"math/rand/v2"
	"os"
	"strings"

	"github.com/chzyer/readline"
	"github.com/vkopanja/pokedex-repl-bootdev/internal/pokeapi"
	"github.com/vkopanja/pokedex-repl-bootdev/internal/pokecache"
)

type config struct {
	cache        *pokecache.Cache
	pokedex      map[string]pokeapi.PokemonResponse
	nextPage     *string
	previousPage *string
	arg          *string
	commands     map[string]cliCommand
}

type cliCommand struct {
	name        string
	description string
	callback    func(cfg *config) error
}

func startRepl(cfg *config) {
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
			if cmd, ok := cfg.commands[command]; !ok {
				fmt.Println("Unknown command")
			} else {
				if len(words) > 1 {
					cfg.arg = &words[1]
				} else {
					cfg.arg = nil
				}
				if err := cmd.callback(cfg); err != nil {
					fmt.Println(err)
				}
			}
		}
	}
}

func commandExit(cfg *config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func showHelp(cfg *config) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println("")
	for k, v := range cfg.commands {
		fmt.Printf("%s: %s\n", k, v.description)
	}
	return nil
}

func commandMap(cfg *config) error {
	resp, err := pokeapi.FetchLocations(cfg.cache, cfg.nextPage)
	if err != nil {
		log.Fatalf("failed fetching PokeAPI locations: %s\n", err)
	}

	cfg.nextPage = resp.Next
	cfg.previousPage = resp.Previous

	for _, loc := range resp.Results {
		fmt.Println(loc.Name)
	}

	return nil
}

func commandMapBack(cfg *config) error {
	resp, err := pokeapi.FetchLocations(cfg.cache, cfg.previousPage)
	if err != nil {
		log.Fatalf("failed fetching PokeAPI locations: %s\n", err)
	}

	cfg.nextPage = resp.Next
	cfg.previousPage = resp.Previous

	for _, loc := range resp.Results {
		fmt.Println(loc.Name)
	}

	return nil
}

func commandExplore(cfg *config) error {
	resp, err := pokeapi.FetchLocationByName(cfg.cache, *cfg.arg)
	if err != nil {
		return err
	}

	fmt.Println("Found Pokemon:")
	for _, pokeByLocation := range resp.PokemonEncounters {
		fmt.Printf("- %s\n", strings.ToLower(pokeByLocation.Pokemon.Name))
	}

	return nil
}

func commandCatch(cfg *config) error {
	resp, err := pokeapi.FetchPokemonInfoByName(cfg.cache, *cfg.arg)
	if err != nil {
		return err
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", resp.Name)
	chance := float64(rand.IntN(resp.BaseExperience)) * 1.5
	if chance >= float64(resp.BaseExperience) {
		cfg.pokedex[resp.Name] = *resp
		fmt.Printf("%s was caught!\n", resp.Name)
		fmt.Printf("You may now inspect it with the inspect command\n")
	} else {
		fmt.Printf("%s escaped!\n", resp.Name)
	}
	return nil
}

func commandInspect(cfg *config) error {
	if pokemon, ok := cfg.pokedex[*cfg.arg]; !ok {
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
