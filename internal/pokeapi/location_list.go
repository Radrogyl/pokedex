package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

func (c *Client) GetPokemon(name string) (Pokemon, error) {
	url := baseURL + "/pokemon/" + name

	// try cache
	var dat []byte
	if e, ok := c.cache.Get(url); ok {
		dat = e
	}

	if len(dat) == 0 {
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return Pokemon{}, err
		}

		res, err := c.httpClient.Do(req)
		if err != nil {
			return Pokemon{}, err
		}
		defer res.Body.Close()

		dat, err = io.ReadAll(res.Body)
		if err != nil {
			return Pokemon{}, err
		}

		c.cache.Add(url, dat)
	}

	pokemonDetails := Pokemon{}
	err := json.Unmarshal(dat, &pokemonDetails)
	if err != nil {
		return Pokemon{}, err
	}

	return pokemonDetails, nil
}

func (c *Client) GetPokemonAt(location string) ([]string, error) {
	url := baseURL + "/location-area/" + location

	// try cache
	var dat []byte
	if e, ok := c.cache.Get(url); ok {
		dat = e
	}

	if len(dat) == 0 {
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return nil, err
		}

		res, err := c.httpClient.Do(req)
		if err != nil {
			return nil, err
		}
		defer res.Body.Close()

		dat, err = io.ReadAll(res.Body)
		if err != nil {
			return nil, err
		}

		c.cache.Add(url, dat)
	}

	locationDetailResp := RespShallowLocationDetails{}
	err := json.Unmarshal(dat, &locationDetailResp)
	if err != nil {
		return nil, err
	}

	pokemon := make([]string, len(locationDetailResp.PokemonEncounters))
	for i, enc := range locationDetailResp.PokemonEncounters {
		pokemon[i] = enc.Pokemon.Name
	}

	return pokemon, nil
}

// ListLocations -
func (c *Client) ListLocations(pageURL *string) (RespShallowLocations, error) {
	url := baseURL + "/location-area"
	if pageURL != nil {
		url = *pageURL
	}

	// try cache
	var dat []byte
	if e, ok := c.cache.Get(url); ok {
		dat = e
	}

	if len(dat) == 0 {
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return RespShallowLocations{}, err
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			return RespShallowLocations{}, err
		}
		defer resp.Body.Close()

		dat, err = io.ReadAll(resp.Body)
		if err != nil {
			return RespShallowLocations{}, err
		}

		// cache for next time
		c.cache.Add(url, dat)
	}

	locationsResp := RespShallowLocations{}
	err := json.Unmarshal(dat, &locationsResp)
	if err != nil {
		return RespShallowLocations{}, err
	}

	return locationsResp, nil
}
