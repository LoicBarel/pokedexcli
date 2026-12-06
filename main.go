package main

import (
	"github.com/LoicBarel/pokedexcli/internal"
)

func main() {
	cfg := &config{
		commands: getCommands(),
		pokeapi:  pokeapi.newClient(10 * time.Second),
	}
	startRepl(cfg)
}
