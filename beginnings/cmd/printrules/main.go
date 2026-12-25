// Command printrules generates the 4-page ink-saving US Letter printable
// Beginnings booklet (rules, Beginnings worksheet, and 4 non-Evil example builds).
// Pass -booklet to emit pages in saddle-stitch order (4, 1, 2, 3) with mirrored
// spine/outer margins and outer-corner page numbers for pasting onto spreads.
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
	booklet := flag.Bool("booklet", false, "emit pages in saddle-stitch booklet order (4, 1, 2, 3) with mirrored margins")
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

	if err := beginnings.RenderRulesPacketBookletHTML(f, cards, pregens, *booklet); err != nil {
		fmt.Fprintf(os.Stderr, "error rendering rules HTML: %v\n", err)
		os.Exit(1)
	}

	mode := "reading order (1, 2, 3, 4)"
	if *booklet {
		mode = "booklet order (4, 1, 2, 3)"
	}
	fmt.Printf("Generated %s in %s (%d total pre-gen(s); Evil-aligned examples omitted).\n", *outPath, mode, len(pregens))
}
