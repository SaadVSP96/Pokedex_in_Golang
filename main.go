package main

import (
	"bufio"
	"fmt"
	"os"
)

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

		// if user typed exit only then break out
		if (len(words) == 1) && (words[0] == "exit") {
			fmt.Println("Exiting...")
			break
		}

		fmt.Printf("Your command was: %v \n", words[0])
	}

}
