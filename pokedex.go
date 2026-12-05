package main

import (
	"fmt"
)

func commandPokedex(cfg *config, args ...string) error {
	if len(cfg.catchedPokemons) == 0 {
		return fmt.Errorf("U dont have any pokemons!\n")
	}
	fmt.Println("Your Pokedex:")
	for _, pokemon := range cfg.catchedPokemons {
		fmt.Printf(" - %v\n", pokemon.Name)

	}
	return nil
}
