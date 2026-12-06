package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)

type locationAreas struct {
	Count    int    `json:"count"`
	Next     string `json:"next"`
	Previous string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

func commandMap(cfg *config) error {
	var baseUrl string = "https://pokeapi.co/api/v2/location-area/"
	currentPage := locationAreas{}
	if cfg.next != "" {
		baseUrl = cfg.next
	}
	res, err := http.Get(baseUrl)
	if err != nil {
		log.Fatal(err)
	}
	dat, err := io.ReadAll(res.Body)
	res.Body.Close()
	if err != nil {
		log.Fatal(err)
	}
	err = json.Unmarshal(dat, &currentPage)
	if err != nil {
		log.Fatal("Could not unmarshal data %v", err)
	}
	for _, value := range currentPage.Results {
		fmt.Println(value.Name)
	}
	cfg.previous = currentPage.Previous
	cfg.next = currentPage.Next
	return nil
}

func commandMapb(cfg *config) error {
	var baseUrl string = "https://pokeapi.co/api/v2/location-area/"
	previousPage := locationAreas{}
	if cfg.previous != "" {
		baseUrl = cfg.previous
	} else {
		fmt.Println("You are already on the first page")
	}
	res, err := http.Get(baseUrl)
	if err != nil {
		log.Fatal(err)
	}
	dat, err := io.ReadAll(res.Body)
	res.Body.Close()
	if err != nil {
		log.Fatal(err)
	}
	err = json.Unmarshal(dat, &previousPage)
	if err != nil {
		log.Fatal("Could not unmarshal data %v", err)
	}
	for _, value := range previousPage.Results {
		fmt.Println(value.Name)
	}
	cfg.previous = previousPage.Previous
	cfg.next = previousPage.Next
	return nil
}
