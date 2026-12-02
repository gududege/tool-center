// One-off cleanup for the removed history feature.
//
// It deletes the per-plugin history logs (<data>/log/plugin_*_history*.log, including the rotated
// files) and any legacy <plugins>/<id>/history.json. Nothing in the application reads or writes
// these files anymore.
//
// Usage (from the repository root):
//
//	go run scripts/clean-history.go -data bin/data
//	go run scripts/clean-history.go -data bin/data -dry-run
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	dataDir := flag.String("data", filepath.Join("bin", "data"), "data directory that holds log/ and plugins/")
	dryRun := flag.Bool("dry-run", false, "print the files that would be deleted without deleting them")
	flag.Parse()

	targets := make([]string, 0)

	logs, err := filepath.Glob(filepath.Join(*dataDir, "log", "plugin_*_history*.log"))
	if err != nil {
		fmt.Fprintf(os.Stderr, "scan logs: %v\n", err)
		os.Exit(1)
	}
	targets = append(targets, logs...)

	legacy, err := filepath.Glob(filepath.Join(*dataDir, "plugins", "*", "history.json"))
	if err != nil {
		fmt.Fprintf(os.Stderr, "scan plugins: %v\n", err)
		os.Exit(1)
	}
	targets = append(targets, legacy...)

	if len(targets) == 0 {
		fmt.Println("No history files found.")
		return
	}

	for _, path := range targets {
		if *dryRun {
			fmt.Printf("would delete %s\n", path)
			continue
		}
		if err := os.Remove(path); err != nil {
			fmt.Fprintf(os.Stderr, "delete %s: %v\n", path, err)
			continue
		}
		fmt.Printf("deleted %s\n", path)
	}
}
