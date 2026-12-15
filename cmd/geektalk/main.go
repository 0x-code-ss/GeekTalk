// Command geektalk is a serverless, end-to-end encrypted terminal chat.
//
// The command tree is built with Cobra, with placeholder subcommands
// ready for functionality implemented in future issues.
package main

import (
	"fmt"
	"os"
)

func main() {
	if err := newRootCmd().Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "geektalk: %v\n", err)
		os.Exit(1)
	}
}
