package main

import (
	"time"

	"github.com/RaksololoWAIFU/pokedexcli/internal/pokecache"
)

//"fmt"

func main() {
	cfg := &config{
		commands: actions,
		poke:     pokecache.NewCache(5 * time.Minute),
		catchedPokemons: make(map[string]AllPokemons),
	}
	startRepl(cfg)
}
