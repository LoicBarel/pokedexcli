package main

import "fmt"

func commandHelp() error {
	help := `
Welcome to the Pokedex!
Usage:

help: Displays a help message
exit: Exit the Pokedex
`
	fmt.Println(help)
	return nil
}
