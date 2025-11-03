package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/SaadVSP96/Pokedex_in_Golang/internal/pokecache"
)

// PokeAPI base URL for locations
const baseURL = "https://pokeapi.co/api/v2/location-area"

// cache instance for caching api reponses
var pageCache = pokecache.NewCache(5 * time.Second)
var locationAreaPokemonCache = pokecache.NewCache(5 * time.Second)

// Struct For the Response
type locationAreaResponse struct {
	Count    int    `json:"count"`
	Next     string `json:"next"`
	Previous string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

type locationAreaNameResponse struct {
	PokemonEncounters []pokemonEncounter `json:"pokemon_encounters"`
}

type pokemonEncounter struct {
	Pokemon pokemonInfo `json:"pokemon"`
}

type pokemonInfo struct {
	Name string `json:"name"`
}

func getLocationAreaPokemon(url string) (*locationAreaNameResponse, error) {
	if url == "" {
		return nil, fmt.Errorf("cannot run command without the location name")
	}

	// 1) first try checking the cache for this data
	if bytes, ok := locationAreaPokemonCache.Get(url); ok {
		var data locationAreaNameResponse
		if err := json.Unmarshal(bytes, &data); err != nil {
			return nil, fmt.Errorf("failed to decode cached json: %w", err)
		}
		return &data, nil
	}

	// 2) on cache miss, we make the request to pokeapi endpoint for this data.
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch location area pokemon: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status: %s", resp.Status)
	}

	var data locationAreaNameResponse
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, fmt.Errorf("failed to decode JSON: %w", err)
	}

	// Add data to the cache
	locationAreaPokemonCache.Add(url, body)

	return &data, nil
}

func commandExplore(cfg *config, args []string) error {
	if len(args) == 0 || args[0] == "" {
		return fmt.Errorf("cannot run command without the location name")
	}

	location := args[0]
	// build URL with slash separator
	url := baseURL + "/" + location

	data, err := getLocationAreaPokemon(url)
	if err != nil {
		return err
	}

	for _, Encounter := range data.PokemonEncounters {
		fmt.Println(Encounter.Pokemon.Name)
	}

	return nil
}

func getLocationAreas(url string) (*locationAreaResponse, error) {
	if url == "" {
		url = baseURL
	}

	// 1) first try checking the cache for this data
	if bytes, ok := pageCache.Get(url); ok {
		var data locationAreaResponse
		if err := json.Unmarshal(bytes, &data); err != nil {
			return nil, fmt.Errorf("failed to decode cached json: %w", err)
		}
		return &data, nil
	}

	// 2) on cache miss, we make the request to pokeapi endpoint for this data.
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch location areas: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status: %s", resp.Status)
	}

	var data locationAreaResponse
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, fmt.Errorf("failed to decode JSON: %w", err)
	}

	// Add data to the cache
	pageCache.Add(url, body)

	return &data, nil
}

func commandMap(cfg *config, args []string) error {
	data, err := getLocationAreas(cfg.Next)
	if err != nil {
		return err
	}

	for _, area := range data.Results {
		fmt.Println(area.Name)
	}

	cfg.Next = data.Next
	cfg.Previous = data.Previous

	return nil
}

func commandMapb(cfg *config, args []string) error {
	if cfg.Previous == "" {
		fmt.Println("You're on the first page")
		return nil
	}

	data, err := getLocationAreas(cfg.Previous)
	if err != nil {
		return err
	}

	for _, area := range data.Results {
		fmt.Println(area.Name)
	}

	cfg.Next = data.Next
	cfg.Previous = data.Previous

	return nil
}
