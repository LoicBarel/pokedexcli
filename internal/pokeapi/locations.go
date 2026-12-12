package pokeapi

import (
	"encoding/json"
	"io"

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

func (c *Client) GetLocations(page *string) (locationAreas, error) {
	var url = baseUrl + "/location-area/"
	if page != nil {
		url = *page
	}

	locations := locationAreas{}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return locationAreas{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return locationAreas{}, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return locationAreas{}, err
	}
	json.Unmarshal(respBody, &locations)

	return locations, nil
}
