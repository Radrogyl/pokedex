package main

import "fmt"

func exploreCommand(cfg *config, args ...string) error {
	if len(args) != 1 {
		return fmt.Errorf("Expected a location name as argument, got %v arguments", len(args))
	}

	pokemon, err := cfg.pokeapiClient.GetPokemonAt(args[0])
	if err != nil {
		return err
	}

	fmt.Println("Found Pokemon:")
	for _, p := range pokemon {
		fmt.Println(" -", p)
	}
	return nil
}
