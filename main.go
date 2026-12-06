package main

import (
	"github.com/LoicBarel/pokedexcli/internal/pokeapi"
)

func main() {
	cfg := &config{
		commands: getCommands(),
		pokeapi:  pokeapi.makeHttpClient(),
	}
	startRepl(cfg)
}
