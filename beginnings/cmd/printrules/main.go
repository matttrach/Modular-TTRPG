// Command printrules generates the 8-page ink-saving US Letter printable
// Beginnings booklet (front cover rules, 12 non-Evil example builds across
// pages 2-7, and borderless back cover Beginnings worksheet on page 8).
// Pass -booklet to emit pages in saddle-stitch order (8, 1, 2, 7, 6, 3, 4, 5)
// with mirrored spine/outer margins and outer-corner page numbers for pasting
// onto facing spreads.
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
	booklet := flag.Bool("booklet", false, "emit pages in saddle-stitch booklet order (8, 1, 2, 7, 6, 3, 4, 5) with mirrored margins")
	flag.Parse()

	cards, err := beginnings.LoadCardsFromDir(*dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error loading cards from %s: %v\n", *dir, err)
		os.Exit(1)
	}
	pregens, err := beginnings.BuildBookletPreGens(cards)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error building booklet example characters: %v\n", err)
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

	mode := "reading order (1, 2, 3, 4, 5, 6, 7, 8)"
	if *booklet {
		mode = "booklet order (8, 1, 2, 7, 6, 3, 4, 5)"
	}
	fmt.Printf("Generated %s in %s (%d non-Evil booklet pre-gen(s)).\n", *outPath, mode, len(pregens))
}
