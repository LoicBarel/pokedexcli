package pokeapi

import (
	"net/http"
	"time"
)

const (
	baseUrl = "https://pokeapi.co/api/v2"
)

type PokeClient struct {
	httpClient http.Client
}

func NewClient(timeout time.Duration) PokeClient {
	return PokeClient{
		httpClient: http.Client{
			Timeout: timeout,
		},
	}
}
