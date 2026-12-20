package main

import "fmt"

func pokedexCommand(cfg *config, args ...string) error {
	if len(cfg.pokedex) == 0 {
		fmt.Println("Your pokedex is empty!")
		return nil
	}

	fmt.Println("Your Pokedex:")
	for k, _ := range cfg.pokedex {
		fmt.Printf("  - %s\n", k)
	}

	return nil
}
