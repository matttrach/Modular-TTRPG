// Command printrules generates the 4-page ink-saving US Letter printable
// Beginnings booklet (rules, Beginnings worksheet, and 4 non-Evil example builds).
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/matttrach/Modular-TTRPG/beginnings"
)

func main() {
	dir := flag.String("dir", "beginnings/cards", "directory containing Story Hook card JSON files")
	outPath := flag.String("out", "beginnings/print/rules.html", "output path for printable rules packet HTML")
	flag.Parse()

	cards, err := beginnings.LoadCardsFromDir(*dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error loading cards from %s: %v\n", *dir, err)
		os.Exit(1)
	}
	pregens, err := beginnings.BuildAllPreGens(cards)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error building example characters: %v\n", err)
		os.Exit(1)
	}

	if err := os.MkdirAll(filepath.Dir(*outPath), 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "error creating output directory: %v\n", err)
		os.Exit(1)
	}

	f, err := os.Create(*outPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error creating %s: %v\n", *outPath, err)
		os.Exit(1)
	}
	defer f.Close()

	if err := beginnings.RenderRulesPacketWithCardsHTML(f, cards, pregens); err != nil {
		fmt.Fprintf(os.Stderr, "error rendering rules HTML: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Generated %s (%d total pre-gen(s); Evil-aligned examples omitted from booklet).\n", *outPath, len(pregens))
}
