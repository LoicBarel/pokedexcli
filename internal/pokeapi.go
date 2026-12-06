package pokeapi

import (
	"net/http"
	"time"
)

const (
	baseUrl = "https://pokeapi.co/api/v2"
)

type pokeClient struct {
	httpClient http.Client
}

func makeHttpClient() http.Client {
	client := http.Client{
		Timeout: time.Second * 10,
	}
	return client
}
