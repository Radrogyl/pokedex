package main

import "fmt"

func helpCommand(cfg *config, args ...string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()
	for _, c := range cfg.supportedCommands {
		fmt.Printf("%s: %s\n", c.name, c.description)
	}

	return nil
}
