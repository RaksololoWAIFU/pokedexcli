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

func commandMap(cfg *config) error {
	page := "https://pokeapi.co/api/v2/location-area/"
	if cfg.next != nil {
		page = *cfg.next
	}
	res, err := http.Get(page)
	if err != nil {
		return fmt.Errorf("error creating request: %v", err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)

	if err != nil {
		return fmt.Errorf("error creating body: %v", err)
	}
	if res.StatusCode > 299 {
		return fmt.Errorf("Response failed with status code: %v and\nbody: %s\n", res.StatusCode, body)
	}

	var m mapfields
	if err := json.Unmarshal(body, &m); err != nil {
		return fmt.Errorf("error decoding json: %v", err)
	}
	cfg.next = m.Next
	cfg.previous = m.Previous
	for _, field := range m.Results {
		fmt.Println(field.Name)
	}

	return nil
}

func commandMapb(cfg *config) error {
	return nil
}
