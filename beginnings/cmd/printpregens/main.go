// Command printpregens generates a 3-page ink-saving US Letter printable HTML
// sheet containing 6 ready-to-play Beginnings example characters (2 per page).
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/matttrach/Modular-TTRPG/beginnings"
)

func main() {
	dirPath := flag.String("dir", "beginnings/cards", "path to directory of HookCard JSON files")
	outPath := flag.String("out", "beginnings/print/pregens.html", "output path for printable pre-gens HTML sheet")
	flag.Parse()

	cards, err := beginnings.LoadCardsFromDir(*dirPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error loading cards: %v\n", err)
		os.Exit(1)
	}

	pregens, err := beginnings.BuildAllPreGens(cards)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error building pre-gens: %v\n", err)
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

	if err := beginnings.RenderPreGensHTML(f, pregens); err != nil {
		fmt.Fprintf(os.Stderr, "error rendering pre-gens HTML: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Generated %s with %d example character(s).\n", *outPath, len(pregens))
}
