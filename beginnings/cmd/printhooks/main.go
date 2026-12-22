// Command printhooks generates an ink-saving US Letter (3x3) printable HTML
// sheet from a directory of Beginnings HookCard JSON files.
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
	outPath := flag.String("out", "beginnings/print/cards.html", "output path for printable HTML sheet")
	flag.Parse()

	cards, err := beginnings.LoadCardsFromDir(*dirPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error loading cards: %v\n", err)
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

	if err := beginnings.RenderPrintableHTML(f, cards); err != nil {
		fmt.Fprintf(os.Stderr, "error rendering HTML: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Generated %s with %d card(s).\n", *outPath, len(cards))
}
