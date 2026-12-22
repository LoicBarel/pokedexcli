package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/LoicBarel/pokedexcli/internal/pokeapi"
	"github.com/LoicBarel/pokedexcli/internal/pokecache"
)

type config struct {
	commands     map[string]cliCommand
	previousPage *string
	nextPage     *string
	pokeapi      pokeapi.Client
	pokecache    pokecache.Cache
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config) error
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Help of the pokedex",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Get a list of locations",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Get a previous page of locations",
			callback:    commandMapb,
		},
	}
}

func cleanInput(text string) []string {
	ouput := strings.ToLower(text)
	words := strings.Fields(ouput)
	return words
}

func startRepl(cfg *config) {
	cache := &cfg.pokecache
	go cache.ReapLoop()

	var commandName string
	reader := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")

		if err := reader.Err(); err != nil {
			log.Fatal("Scan error: ", err)
		}
		reader.Scan()

		words := cleanInput(reader.Text())
		if len(words) == 0 {
			continue
		}

		commandName = words[0]
		command, exist := cfg.commands[commandName]
		if exist {
			err := command.callback(cfg)
			if err != nil {
				fmt.Println("An error occurd : %v", err)
			}
		} else {
			fmt.Println("Unknown command :", commandName)
		}
	}
}
