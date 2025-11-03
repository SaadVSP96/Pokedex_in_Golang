package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"time"

	"github.com/SaadVSP96/Pokedex_in_Golang/internal/pokecache"
)

// PokeAPI base URL for locations
const baseLocationURL = "https://pokeapi.co/api/v2/location-area"
const basePokemonInfoURL = "https://pokeapi.co/api/v2/pokemon"

// cache instance for caching api reponses
var pageCache = pokecache.NewCache(5 * time.Second)
var locationAreaPokemonCache = pokecache.NewCache(5 * time.Second)
var pokemonInfoCache = pokecache.NewCache(5 * time.Second)

// Struct For the map and mapd commands
type locationAreaResponse struct {
	Count    int    `json:"count"`
	Next     string `json:"next"`
	Previous string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

// Structs For the explore command
type locationAreaNameResponse struct {
	PokemonEncounters []pokemonEncounter `json:"pokemon_encounters"`
}
type pokemonEncounter struct {
	Pokemon pokemonInfo `json:"pokemon"`
}
type pokemonInfo struct {
	Name string `json:"name"`
}

// Struct For the catch and inspect commands
type PokemonResponse struct {
	Name           string `json:"name"`
	BaseExperience int    `json:"base_experience"`
	Height         int    `json:"height"`
	Weight         int    `json:"weight"`
	Stats          []struct {
		BaseStat int `json:"base_stat"`
		Stat     struct {
			Name string `json:"name"`
		} `json:"stat"`
	} `json:"stats"`
	Types []struct {
		Type struct {
			Name string `json:"name"`
		} `json:"type"`
	} `json:"types"`
}

func commandInspect(cfg *config, args []string) error {
	if len(args) == 0 || args[0] == "" {
		return fmt.Errorf("cannot run command without pokemon name")
	}
	pokemonName := args[0]

	// Check if pokemon is in the pokedex
	pokemon, ok := cfg.pokedex[pokemonName]
	if !ok {
		fmt.Println("you have not caught that pokemon")
		return nil
	}

	// Print pokemon details
	fmt.Printf("Name: %s\n", pokemon.Name)
	fmt.Printf("Height: %d\n", pokemon.Height)
	fmt.Printf("Weight: %d\n", pokemon.Weight)

	fmt.Println("Stats:")
	for _, stat := range pokemon.Stats {
		fmt.Printf("  -%s: %d\n", stat.Stat.Name, stat.BaseStat)
	}

	fmt.Println("Types:")
	for _, typeInfo := range pokemon.Types {
		fmt.Printf("  - %s\n", typeInfo.Type.Name)
	}

	return nil
}

func commandCatch(cfg *config, args []string) error {
	if len(args) == 0 || args[0] == "" {
		return fmt.Errorf("cannot run command without pokemon name")
	}
	pokemon := args[0]

	// Print FIRST
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon)

	// construct url with slash separator
	url := basePokemonInfoURL + "/" + pokemon

	// declare the struct in which to unmarshal data from byte array
	var data PokemonResponse

	// 1) first try checking the cache for this data
	if bytes, ok := pokemonInfoCache.Get(url); ok {
		if err := json.Unmarshal(bytes, &data); err != nil {
			return fmt.Errorf("failed to decode cached json: %w", err)
		}
	} else {
		// 2) on cache miss, we make the request to pokeapi endpoint for this data.
		resp, err := http.Get(url)
		if err != nil {
			return fmt.Errorf("failed to fetch Pokemon Information: %w", err)
		}
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)

		if err != nil {
			return fmt.Errorf("failed to read response: %w", err)
		}

		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("unexpected status: %s", resp.Status)
		}

		if err := json.Unmarshal(body, &data); err != nil {
			return fmt.Errorf("failed to decode JSON: %w", err)
		}
		// Add data to the cache
		pokemonInfoCache.Add(url, body)
	}

	// now that we have data, we can proceed with the random and catching stuff
	chance := rand.Intn(100)
	catchThreshold := 100 - (data.BaseExperience / 4)

	// Ensure threshold doesn't go below 10 (always some chance)
	if catchThreshold < 10 {
		catchThreshold = 10
	}

	// true = caught
	if chance < catchThreshold {
		cfg.pokedex[data.Name] = data // Store it!
		fmt.Printf("%s was caught!\n", pokemon)
		fmt.Println("You may now inspect it with the inspect command.")
	} else {
		fmt.Printf("%s escaped!\n", pokemon)
	}
	return nil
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
	url := baseLocationURL + "/" + location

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
		url = baseLocationURL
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
