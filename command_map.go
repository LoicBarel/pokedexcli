package main

import (
	"fmt"
)

func commandMap(cfg *config) error {
	var str string

	LocationsList, err := cfg.pokeapi.GetLocations(cfg.nextPage)
	if err != nil {
		return err
	}
	for _, location := range LocationsList.Results {
		str += location.Name + "\n"
	}

	cfg.nextPage = LocationsList.Next
	cfg.previousPage = LocationsList.Previous

	if cfg.nextPage == nil {
		str = "You are on the last page\n" + str
	}

	fmt.Println(str)
	return nil
}

func commandMapb(cfg *config) error {
	var str string

	LocationsList, err := cfg.pokeapi.GetLocations(cfg.previousPage)
	if err != nil {
		return err
	}
	for _, location := range LocationsList.Results {
		str += location.Name + "\n"
	}

	cfg.nextPage = LocationsList.Next
	cfg.previousPage = LocationsList.Previous

	if cfg.previousPage == nil {
		str = "You are on the first page\n" + str
	}

	fmt.Println(str)
	return nil
}
