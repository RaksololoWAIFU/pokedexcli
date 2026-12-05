package main

import (
	"fmt"
	"math/rand/v2"
)

func commandCatch(cfg *config, args ...string) error {

	fmt.Printf("Throwing a Pokeball at %v...\n", args[0])
	pokemon, err := pokemonID(cfg, args[0])
	if err != nil {
		return fmt.Errorf("Give proper pokemon name!")
	}
	if pokemon.Base_experience == 0 {
		pokemon.Base_experience = 1
	}
	randomnumber := rand.IntN(pokemon.Base_experience) + 1

	if randomnumber > 40 {
		fmt.Printf("%v escaped!\n", pokemon.Name)
	} else {
		fmt.Printf("%v was caught!\n", pokemon.Name)
		cfg.catchedPokemons[pokemon.Name] = pokemon
		fmt.Printf("may now inspect it with the inspect command.\n")
	}

	return nil

}
