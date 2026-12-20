package main

import (
	"fmt"
	"math/rand"
)

func catchCommand(cfg *config, args ...string) error {
	if len(args) != 1 {
		return fmt.Errorf("Expected a pokemon name as argument, got %v arguments", len(args))
	}
	name := args[0]
	fmt.Printf("Throwing a Pokeball at %s...\n", name)
	pokemon, err := cfg.pokeapiClient.GetPokemon(name)
	if err != nil {
		return err
	}

	res := rand.Intn(pokemon.BaseExperience)
	if res > 40 {
		fmt.Println(name, "was caught")
		cfg.pokedex[name] = pokemon
		return nil
	}

	fmt.Printf("%s escaped!\n", name)

	return nil
}
