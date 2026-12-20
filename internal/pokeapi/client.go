package pokeapi

import (
	"net/http"
	"time"

	"github.com/radrogyl/pokedex/internal/pokecache"
)

// Client -
type Client struct {
	httpClient http.Client
	cache      pokecache.Cache
}

// NewClient -
func NewClient(timeout time.Duration, lifeTime time.Duration) Client {
	return Client{
		httpClient: http.Client{
			Timeout: timeout,
		},
		cache: pokecache.NewCache(lifeTime),
	}
}
