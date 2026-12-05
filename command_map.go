package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type mapfields struct {
	Count    int     `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		Url  string `json:"url"`
	} `json:"results"`
}

type PokemonFields struct {
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			Url  string `json:"url"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

type AllPokemons struct {
	Name            string `json:"name"`
	Base_experience int    `json:"base_experience"`
	Height          int    `json:"height"`
	Weight          int    `json:"weight"`
	Stats           []struct {
		BaseStat int `json:"base_stat"`
		Stat     struct {
			Name string `json:"name"`
		} `json:"stat"`
	} `json:"stats"`
	Types []struct {
		Type struct {
			Name string `json:"name"`
		} `json:"type"`
	} `json:"types"`
}

func commandMap(cfg *config, args ...string) error {
	page := "https://pokeapi.co/api/v2/location-area/"
	if cfg.next != nil {
		page = *cfg.next
	}
	return helpcommand(cfg, page)

}

func pokemonID(cfg *config, pokemonIDName string) (AllPokemons, error) {
	page := "https://pokeapi.co/api/v2/pokemon/" + pokemonIDName
	if data, ok := cfg.poke.Get(page); ok {
		var id_pokemon AllPokemons
		err := json.Unmarshal(data, &id_pokemon)
		if err != nil {
			return AllPokemons{}, err
		}
		return id_pokemon, nil
	}
	res, err := http.Get(page)
	if err != nil {
		return AllPokemons{}, err

	}

	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)

	if err != nil {
		return AllPokemons{}, fmt.Errorf("error creating body: %v", err)
	}
	if res.StatusCode > 299 {
		return AllPokemons{}, fmt.Errorf("Response failed with status code: %v and\nbody: %s\n", res.StatusCode, body)
	}

	var id_pokemon AllPokemons
	if err := json.Unmarshal(body, &id_pokemon); err != nil {
		return AllPokemons{}, err
	}
	cfg.poke.Add(page, body)
	return id_pokemon, nil
}

func pokemonName(cfg *config, locationAreaName string) (PokemonFields, error) {
	page := "https://pokeapi.co/api/v2/location-area/" + locationAreaName
	if data, ok := cfg.poke.Get(page); ok {
		var area PokemonFields
		err := json.Unmarshal(data, &area)
		if err != nil {
			return PokemonFields{}, err
		}
		return area, nil
	}
	res, err := http.Get(page)
	if err != nil {
		return PokemonFields{}, err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return PokemonFields{}, fmt.Errorf("error creating body: %v", err)
	}
	if res.StatusCode > 299 {
		return PokemonFields{}, fmt.Errorf("Response failed with status code: %v and\nbody: %s\n", res.StatusCode, body)
	}
	var area PokemonFields
	if err := json.Unmarshal(body, &area); err != nil {
		return PokemonFields{}, err
	}
	cfg.poke.Add(page, body)
	return area, nil
}

func commandMapb(cfg *config, args ...string) error {
	if cfg.previous == nil {
		fmt.Println("You are on first page!")
		return nil

	}
	return helpcommand(cfg, *cfg.previous)

}

func helpcommand(cfg *config, page string) error {
	var body []byte
	data, ok := cfg.poke.Get(page)
	if ok {
		body = data

	} else {

		res, err := http.Get(page)
		if err != nil {
			return fmt.Errorf("error creating request: %v", err)
		}
		defer res.Body.Close()
		body, err = io.ReadAll(res.Body)

		if err != nil {
			return fmt.Errorf("error creating body: %v", err)
		}
		if res.StatusCode > 299 {
			return fmt.Errorf("Response failed with status code: %v and\nbody: %s\n", res.StatusCode, body)
		}

	}

	var m mapfields
	if err := json.Unmarshal(body, &m); err != nil {
		return fmt.Errorf("error decoding json: %v", err)
	}
	cfg.poke.Add(page, body)
	cfg.next = m.Next
	cfg.previous = m.Previous
	for _, field := range m.Results {
		fmt.Println(field.Name)
	}

	return nil

}
