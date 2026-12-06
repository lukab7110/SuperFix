package main

import (
	"fmt"
	"bufio"
	"strings"
	"os"
)

// ── Main ────────────────────────────────────
func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("Welcome to SuperFix!")

	for {
		fmt.Println("Would you like to proceed? [y/n]")

		input, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Error reading input:", err)
			return
		}

		switch strings.ToLower(strings.TrimSpace(input)) {
		case "y":
			fmt.Println("Initialising SuperFix...")
			runSuperFix()
			return

		case "n":
			fmt.Println("Press 'Enter' to exit...")
			reader.ReadString('\n')
			return

		default:
			fmt.Println("Input invalid.")
		}
	}
}

func runSuperFix() {

}
