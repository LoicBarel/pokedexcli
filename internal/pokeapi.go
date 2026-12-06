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

func newClient(timeout time.Duration) pokeClient {
	return pokeClient{
		httpClient: http.Client{
			Timeout: time.Second * timeout,
		},
	}
}
