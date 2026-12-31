// Command shellevision is a live, read-only dashboard of Claude Code subagents and their main session.
package main

import (
	"fmt"
	"os"

	"github.com/RenTheProgrammer/shellevision/internal/app"
)

func main() {
	if err := app.Run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
