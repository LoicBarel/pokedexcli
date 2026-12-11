package pokeapi

import (
	"encoding/json"
	"io"

	"log"
	"net/http"
)

type locationAreas struct {
	Count    int     `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

func (c *Client) GetLocations(page string) locationAreas {
	var apiUrl = baseUrl + "/location-area/"
	if len(page) > 0 {
		apiUrl = page
	}
	locations := locationAreas{}
	req, err := http.NewRequest("GET", apiUrl, nil)
	if err != nil {
		log.Fatal(err)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal(err)
	}
	json.Unmarshal(respBody, &locations)

	return locations
}
