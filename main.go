package main

import (
	"time"

	"github.com/LoicBarel/pokedexcli/internal/pokeapi"
	"github.com/LoicBarel/pokedexcli/internal/pokecache"
)

func main() {
	cfg := &config{
		commands:  getCommands(),
		pokeapi:   pokeapi.NewClient(10 * time.Second),
		pokecache: pokecache.NewCache(),
	}
	startRepl(cfg)
}
