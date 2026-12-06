package main

import (
	"github.com/LoicBarel/pokedexcli/internal/pokeapi"
	"time"
)

func main() {
	cfg := &config{
		commands: getCommands(),
		pokeapi:  pokeapi.NewClient(10 * time.Second),
	}
	startRepl(cfg)
}
