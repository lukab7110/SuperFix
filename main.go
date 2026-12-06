package main

import (
	"fmt"
	"strings"
)

// ── Main ────────────────────────────────────
func main() {
	fmt.Println("Welcome to SuperFix!")

loop:
	for {
		fmt.Println("Would you like to proceed? [y/n]")

		var answer string
		if _, err := fmt.Scan(&answer); err != nil {
			fmt.Println("Error reading input:", err)
			return
		}

		switch strings.ToLower(answer) {
		case "y":
			fmt.Println("Initialising SuperFix...")
			break loop

		case "n":
			fmt.Println("Press 'Enter' to exit...")
			break loop

		default:
			fmt.Println("Input invalid.")
		}
	}
}
