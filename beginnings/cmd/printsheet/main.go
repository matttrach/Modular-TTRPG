// Command printsheet generates the 1-page US Letter printable HTML Core
// Modular Character Sheet matching docs/character-sheet.png.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/matttrach/Modular-TTRPG/beginnings"
)

func main() {
	outPath := flag.String("out", "docs/character-sheet.html", "output path for printable character sheet HTML")
	flag.Parse()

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

	if err := beginnings.RenderCharacterSheetHTML(f); err != nil {
		fmt.Fprintf(os.Stderr, "error rendering character sheet HTML: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Generated %s.\n", *outPath)
}
