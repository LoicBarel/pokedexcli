package main

import (
	"fmt"
)

func commandMap(cfg *config) error {
	var page string
	var str string

	if cfg.next != nil {
		page = *cfg.next
	}

	LocationsList := cfg.pokeapi.GetLocations(page)
	for _, location := range LocationsList.Results {
		str += location.Name + "\n"
	}
	cfg.next = LocationsList.Next
	cfg.previous = LocationsList.Previous
	if cfg.previous == nil {
		str = "You are on the first page\n" + str
	}

	fmt.Println(str)
	// fmt.Printf("cfg.next = %s | cfg.previous = %s | page = %s\n", cfg.next, cfg.previous, page)
	return nil
}

func commandMapb(cfg *config) error {
	var page string
	var str string

	if cfg.previous != nil {
		page = *cfg.previous
	}

	LocationsList := cfg.pokeapi.GetLocations(page)
	for _, location := range LocationsList.Results {
		str += location.Name + "\n"
	}

	cfg.next = LocationsList.Next
	cfg.previous = LocationsList.Previous
	if cfg.next == nil {
		str = "You are on the last page\n" + str
	}

	fmt.Println(str)
	// fmt.Printf("cfg.next = %s | cfg.previous = %s | page = %s\n", cfg.next, cfg.previous, page)
	return nil
}
