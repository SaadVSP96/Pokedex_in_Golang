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
	callback    func() error
}

// commandExit prints a goodbye message and exits the program.
func commandExit() error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil // this line is never reached, but required for the signature
}

// Describes what all commands do in the REPL
func commandHelp() error {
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
	}
}

func main() {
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
				if err := cmd.callback(); err != nil {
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
