// Command relay is the terminal relay embedded in the application and extracted to the data
// directory on the first interactive run. It reads a 0600 config file, deletes it, and then runs
// the program attached to the current console while mirroring its output into the raw log files.
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/gududege/tool-center/internal/infrastructure/relayproto"
	"github.com/gududege/tool-center/internal/infrastructure/relayrun"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: tool-center-relay <config.json>")
		os.Exit(2)
	}
	path := os.Args[1]
	raw, err := os.ReadFile(path)
	// The config may contain command arguments (including passwords): remove it as soon as it has
	// been read, regardless of whether parsing succeeds.
	_ = os.Remove(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read config: %v\n", err)
		os.Exit(2)
	}
	var cfg relayproto.Config
	if err := json.Unmarshal(raw, &cfg); err != nil {
		fmt.Fprintf(os.Stderr, "parse config: %v\n", err)
		os.Exit(2)
	}
	os.Exit(relayrun.Run(cfg))
}
