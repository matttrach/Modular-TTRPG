// Command checkhooks validates Beginnings HookCard JSON files:
//   - -card <file.json>: validate a single Hook card file
//   - -dir <dir>:        strictly validate every .json card in a directory and print a deck balance report
//   - -file <file.json>: legacy flag supporting a JSON card array or single card object
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/matttrach/Modular-TTRPG/beginnings"
)

func main() {
	cardPath := flag.String("card", "", "path to a single HookCard JSON file")
	dirPath := flag.String("dir", "", "path to directory of HookCard JSON files for strict deck-wide validation")
	filePath := flag.String("file", "", "path to JSON file containing a HookCard array or single card")
	flag.Parse()

	modes := 0
	if *cardPath != "" {
		modes++
	}
	if *dirPath != "" {
		modes++
	}
	if *filePath != "" {
		modes++
	}
	if modes != 1 {
		fmt.Fprintln(os.Stderr, "usage: checkhooks (-card <card.json> | -dir <cards_dir> | -file <deck.json>)")
		os.Exit(2)
	}

	if *cardPath != "" {
		card, err := beginnings.LoadCardFile(*cardPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		issues := beginnings.CheckCard(card)
		if len(issues) == 0 {
			fmt.Printf("OK: %q (%s) validated with 0 errors.\n", card.Title, card.Act)
			return
		}
		fmt.Printf("FAILED: %d error(s) in %q (%s):\n", len(issues), card.Title, card.Act)
		for _, issue := range issues {
			fmt.Printf("  - %s\n", issue)
		}
		os.Exit(1)
	}

	var (
		cards []beginnings.HookCard
		err   error
	)
	if *dirPath != "" {
		cards, err = beginnings.LoadCardsFromDir(*dirPath)
	} else {
		cards, err = beginnings.LoadCardsFromFile(*filePath)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	report := beginnings.AnalyzeDeck(cards)
	fmt.Print(report.FormatText())
	if len(report.Issues) > 0 {
		os.Exit(1)
	}
}
