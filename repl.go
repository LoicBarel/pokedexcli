package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

type cliCommand struct {
	name        string
	description string
	callback    func() error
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
	}
}

func cleanInput(text string) []string {
	ouput := strings.ToLower(text)
	words := strings.Fields(ouput)
	return words
}

func startRepl() {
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
		command, exist := getCommands()[commandName]
		if exist {
			err := command.callback()
			if err != nil {
				fmt.Println("An error occurd : %v", err)
			}
		} else {
			fmt.Println("Unknown command :", commandName)
		}
	}
}
