package main

import (
	"strings"
)

// cleanInput takes a string and returns a slice of lowercase words that
// the input string was comprised of, i.e., it must remove white spaces and
// replace capitals with small case letters.
func cleanInput(text string) []string {
	// trim leading and trailing whitespaces
	text = strings.TrimSpace(text)

	// convert all letters to lowercase
	text = strings.ToLower(text)

	// Split by any amount of whitespaces
	if text == "" {
		return []string{}
	}

	return strings.Fields(text)
}
