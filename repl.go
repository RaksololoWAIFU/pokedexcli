package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type config struct {
	commands map[string]cliCommand
	next *string
	previous *string
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config) error
}

var actions = map[string]cliCommand{
	"exit": {
		name:        "exit",
		description: "Exit the pokedex",
		callback:    commandExit,
	},
	"help": {
		name:        "help",
		description: "Displays a help message",
		callback:    commandHelp,
	},
	"map": {
		name:        "map",
		description: "displays the names of 20 location areas in the Pokemon world",
		callback:    commandMap,
	},
	"mapb": {
		name:		 "mapb",
		description: "displays back the names of 20 location areas in the Pokemon world",
		callback: 	 commandMapb,
	},
}

func cleanInput(text string) []string {
	output := strings.ToLower(text)
	words := strings.Fields(output)

	return words

}

func startRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		answer := scanner.Text()
		cleaner := cleanInput(answer)
		if len(cleaner) == 0 {
			continue
		}
		first_word := cleaner[0]
		action, ok := cfg.commands[first_word]
		if ok {
			err := action.callback(cfg)
			if err != nil {
				fmt.Println(err)
			}
		} else {
			fmt.Println("Unknown command")
		}

	}
}
