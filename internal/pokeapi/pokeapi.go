package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/vkopanja/pokedex-repl-bootdev/internal/pokecache"
)

const (
	baseUrl = "https://pokeapi.co/api/v2/location-area"
)

type LocationResponse struct {
	Count    int        `json:"count"`
	Next     *string    `json:"next"`
	Previous *string    `json:"previous"`
	Results  []Location `json:"results"`
}

type Location struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type LocationByNameResponse struct {
	EncounterMethodRates []struct {
		EncounterMethod struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"encounter_method"`
		VersionDetails []struct {
			Rate    int `json:"rate"`
			Version struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version"`
		} `json:"version_details"`
	} `json:"encounter_method_rates"`
	GameIndex int `json:"game_index"`
	ID        int `json:"id"`
	Location  struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"location"`
	Name  string `json:"name"`
	Names []struct {
		Language struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"language"`
		Name string `json:"name"`
	} `json:"names"`
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
		VersionDetails []struct {
			EncounterDetails []struct {
				Chance          int           `json:"chance"`
				ConditionValues []interface{} `json:"condition_values"`
				MaxLevel        int           `json:"max_level"`
				Method          struct {
					Name string `json:"name"`
					URL  string `json:"url"`
				} `json:"method"`
				MinLevel int `json:"min_level"`
			} `json:"encounter_details"`
			MaxChance int `json:"max_chance"`
			Version   struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version"`
		} `json:"version_details"`
	} `json:"pokemon_encounters"`
}

func FetchLocations(c *pokecache.Cache, url *string) (*LocationResponse, error) {
	if url == nil {
		return fetchLocationData(c, baseUrl)
	} else {
		return fetchLocationData(c, *url)
	}
}

func FetchLocationByName(c *pokecache.Cache, name string) (*LocationByNameResponse, error) {
	cacheData, exists := c.Get(name)
	var body []byte

	if !exists {
		resp, err := http.Get(fmt.Sprintf("%s/%s", baseUrl, name))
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
