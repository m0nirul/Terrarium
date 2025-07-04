package main

import (
	"log"
	"os"

	"github.com/terrarium-cli/terrarium/cmd"
)

func main() {
	// Disable timestamp in log messages, as Cobra will handle output
	log.SetFlags(0)

	if err := cmd.Execute(); err != nil {
		// Cobra's Execute method prints the error to stderr by default
		// We just need to ensure the process exits with a non-zero status code
		os.Exit(1)
	}
}
