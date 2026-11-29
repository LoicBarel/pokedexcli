package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

type cliCommand struct {
	name string
	description string
	callback func() error
}

var commands = map[string]cliCommand{
	"exit": {
		name: "exit",
		description: "Exit the Pokedex",
		callback: commandExit,
	},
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
		if len(words) == 1 {
			if _, exist := commands[commandName]; exist {
				commands[commandName].callback()
			}
		}

		fmt.Println("Unknowned command :", commandName)

	}
}
