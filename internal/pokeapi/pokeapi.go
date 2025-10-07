package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/vkopanja/pokedex-repl-bootdev/internal/pokecache"
)

const (
	baseUrl         = "https://pokeapi.co/api/v2"
	baseLocationUrl = "https://pokeapi.co/api/v2/location-area"
)

func FetchLocations(c *pokecache.Cache, url *string) (*LocationResponse, error) {
	if url == nil {
		return fetchLocationData(c, baseLocationUrl)
	} else {
		return fetchLocationData(c, *url)
	}
}

func FetchLocationByName(c *pokecache.Cache, name string) (*LocationByNameResponse, error) {
	cacheData, exists := c.Get(name)
	var body []byte

	if !exists {
		resp, err := http.Get(fmt.Sprintf("%s/%s", baseLocationUrl, name))
		if err != nil {
			return nil, err
		}
		defer func(Body io.ReadCloser) {
			err := Body.Close()
			if err != nil {

			}
		}(resp.Body)

		respBody, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, err
		} else {
			body = respBody
			c.Add(name, body)
		}
	} else {
		body = cacheData
	}

	var response LocationByNameResponse
	err := json.Unmarshal(body, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func fetchLocationData(c *pokecache.Cache, url string) (*LocationResponse, error) {
	cacheData, exists := c.Get(url)
	var body []byte

	if !exists {
		resp, err := http.Get(url)
		if err != nil {
			return nil, err
		}
		defer func(Body io.ReadCloser) {
			err := Body.Close()
			if err != nil {

			}
		}(resp.Body)

		respBody, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, err
		} else {
			body = respBody
			c.Add(url, body)
		}
	} else {
		body = cacheData
	}

	var response LocationResponse
	err := json.Unmarshal(body, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func FetchPokemonInfoByName(c *pokecache.Cache, name string) (*PokemonResponse, error) {
	cacheData, exists := c.Get(name)
	var body []byte

	if !exists {
		resp, err := http.Get(fmt.Sprintf("%s/pokemon/%s", baseUrl, name))
		if err != nil {
			return nil, err
		}
		defer func(Body io.ReadCloser) {
			err := Body.Close()
			if err != nil {

			}
		}(resp.Body)

		if resp.StatusCode < 200 || resp.StatusCode > 299 {
			return nil, fmt.Errorf("failed fetching Pokemon info: %s", resp.Status)
		}

		respBody, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, err
		} else {
			body = respBody
			c.Add(name, body)
		}
	} else {
		body = cacheData
	}

	var response PokemonResponse
	err := json.Unmarshal(body, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}
