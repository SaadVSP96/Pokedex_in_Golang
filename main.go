package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
)

type cliCommand struct {
	name        string
	description string
	callback    func(cfg *config, args []string) error
}

type config struct {
	Next     string
	Previous string
	pokedex  map[string]PokemonResponse
}

// commandExit prints a goodbye message and exits the program.
func commandExit(cfg *config, args []string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil // this line is never reached, but required for the signature
}

// Describes what all commands do in the REPL
func commandHelp(cfg *config, args []string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")

	// collect and sort the keys for stable output order
	keys := make([]string, 0, len(commandRegistry))
	for k := range commandRegistry {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, k := range keys {
		cmd := commandRegistry[k]
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}
	return nil
}

// Describes what all commands do in the REPL
func commandPokedex(cfg *config, args []string) error {
	fmt.Println("Your Pokedex:")

	// collect and sort the keys for stable output order
	keys := make([]string, 0, len(cfg.pokedex))
	for k := range cfg.pokedex {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// print the pokemon
	for _, k := range keys {
		pokemon := cfg.pokedex[k]
		fmt.Printf("%s\n", pokemon.Name)
	}
	return nil
}

// use var for package-level declaration (no initializer that refers to functions)
var commandRegistry map[string]cliCommand

func init() {
	// initialize the map inside init to avoid the init cycle
	commandRegistry = map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "displays the names of 20 different location areas in the Pokemon world with each call",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "displays the previous 20 location areas (goes back one page)",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "gives all the possible pokemon encounters at the provided location",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "allows user to attempt to catch a pokemon based on chance / odds, and add them to their pokedex",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "displays details about a caught pokemon",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "displays the names of all pokemon caught in the pokedex",
			callback:    commandPokedex,
		},
	}
}

func main() {
	// now all methods need this since we're doing the registry scheme and their
	// signatures need to match
	// initialize pokedex map to avoid "assignment to entry in nil map" panic
	cfg := &config{
		pokedex: make(map[string]PokemonResponse),
	}
	// Create a scanner to read user input
	scanner := bufio.NewScanner(os.Stdin)

	for {
		// print the prompt
		fmt.Print("Pokedex > ")

		// Wait for the input
		if !scanner.Scan() {
			// If user sends EOF (Ctrl+D / Ctrl+Z), break
			break
		}

		// Get the entered text
		line := scanner.Text()

		// Clean the input using the cleanInput function from repl.go
		words := cleanInput(line)

		// if the user just pressed enter, skip
		if len(words) == 0 {
			continue
		}

		// Dispatch the command based on the first word
		if cmd, ok := commandRegistry[words[0]]; ok {
			if cmd.callback != nil {
				if err := cmd.callback(cfg, words[1:]); err != nil {
					fmt.Fprintf(os.Stderr, "command '%s' failed: %v\n", words[0], err)
				}
			} else {
				fmt.Printf("command '%s' has no action\n", words[0])
			}
			continue
		}

		// unknown command
		fmt.Printf("Unknown command: %s\n", words[0])
	}
}
