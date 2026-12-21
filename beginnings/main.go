// Command checkhooks reads a JSON array of Beginnings HookCard definitions and
// validates them against the locked-in Fixed Act Budgets and exact tuple menus.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/matttrach/Modular-TTRPG/beginnings"
)

func main() {
	file := flag.String("file", "", "path to JSON file containing an array of HookCard objects")
	flag.Parse()

	if *file == "" {
		fmt.Fprintln(os.Stderr, "usage: checkhooks -file <path-to-hooks.json>")
		os.Exit(2)
	}

	raw, err := os.ReadFile(*file)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading %s: %v\n", *file, err)
		os.Exit(1)
	}

	var cards []beginnings.HookCard
	if err := json.Unmarshal(raw, &cards); err != nil {
		fmt.Fprintf(os.Stderr, "error parsing JSON: %v\n", err)
		os.Exit(1)
	}

	issues := beginnings.CheckDeck(cards)
	if len(issues) == 0 {
		fmt.Printf("OK: %d card(s) validated with 0 issues.\n", len(cards))
		return
	}

	fmt.Printf("FOUND %d issue(s) across %d card(s):\n", len(issues), len(cards))
	for _, issue := range issues {
		fmt.Printf("  - %s\n", issue)
	}
	os.Exit(1)
}
