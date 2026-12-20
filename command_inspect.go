package main

import (
	"fmt"
)

func inspectCommand(cfg *config, args ...string) error {
	if len(args) != 1 {
		return fmt.Errorf("Expected a pokemon name as argument, got %v arguments", len(args))
	}

	pokemon, ok := cfg.pokedex[args[0]]
	if !ok {
		return fmt.Errorf("you have not caught that pokemon")
	}

	fmt.Printf("Name: %s\n", pokemon.Name)
	fmt.Printf("Weight: %v\n", pokemon.Weight)

	fmt.Println("Stats:")
	for _, stat := range pokemon.Stats {
		fmt.Printf("  -%s: %v\n", stat.Stat.Name, stat.BaseStat)
	}

	fmt.Println("Types:")
	for _, t := range pokemon.Types {
		fmt.Printf("  - %s\n", t.Type.Name)
	}

	return nil
}
