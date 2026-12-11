// Command geektalk is a serverless, end-to-end encrypted terminal chat.
//
// The cobra command tree (identity, start, chat, dm, peers, history) is
// issue #1. Until then this binary only proves the module builds.
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "geektalk: CLI not implemented yet (see issue #1)")
	os.Exit(1)
}
