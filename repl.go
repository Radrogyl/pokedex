package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/radrogyl/pokedex/internal/pokeapi"
)

type config struct {
	supportedCommands map[string]cliCommand
	pokeapiClient     pokeapi.Client
	pokedex           map[string]pokeapi.Pokemon
	nextLocationsURL  *string
	prevLocationsURL  *string
}

func cleanInput(text string) []string {
	lower := strings.ToLower(text)
	return strings.Fields(lower)
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config, ...string) error
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    helpCommand,
		},
		"map": {
			name:        "map",
			description: "Get the next page of locations",
			callback:    commandMapf,
		},
		"mapb": {
			name:        "mapb",
			description: "Get the previous page of locations",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "Lists all Pokemon located at the given location",
			callback:    exploreCommand,
		},
		"catch": {
			name:        "catch",
			description: "Tries to catch the given pokemon and adds it to your pokedex if successful",
			callback:    catchCommand,
		},
		"inspect": {
			name:        "inspect",
			description: "Inspects a pokemon in your pokedex",
			callback:    inspectCommand,
		},
		"pokedex": {
			name:        "pokedex",
			description: "View the names of pokemon you have caught",
			callback:    pokedexCommand,
		},
		"exit": {
			name:        "exit",
			description: "Exits the pokedex",
			callback:    commandExit,
		},
	}
}

func startRepl(cfg *config) error {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex >")
		ok := scanner.Scan()
		if err := scanner.Err(); !ok && err != nil {
			return err
		}

		if !ok {
			continue
		}

		raw := scanner.Text()
		input := cleanInput(raw)

		if len(input) == 0 {
			continue
		}

		command, ok := cfg.supportedCommands[input[0]]
		if !ok {
			fmt.Println("Unknown command")
			continue
		}
		err := command.callback(cfg, input[1:]...)
		if err != nil {
			fmt.Println(err.Error())
		}
	}
}
