package main

import (
	"fmt"
)

func commandExplore(cfg *config, args ...string) error {
	if len(args) == 0 {
		return fmt.Errorf("give an area name")
	}
	fmt.Printf("Exploring %v...\n", args[0])
	area, err := pokemonName(cfg, args[0])
	if err != nil {
		return fmt.Errorf("Give proper name of location!")
	}
	fmt.Println("Found Pokemon:")
	for _, pokemon := range area.PokemonEncounters {
		fmt.Printf(" - %v\n", pokemon.Pokemon.Name)

	}

	return nil

}
