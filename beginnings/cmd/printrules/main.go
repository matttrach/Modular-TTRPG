// Command printrules generates a 2-page ink-saving US Letter printable HTML
// rules sheet for Beginnings.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/matttrach/Modular-TTRPG/beginnings"
)

func main() {
	outPath := flag.String("out", "beginnings/print/rules.html", "output path for printable rules HTML sheet")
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

	if err := beginnings.RenderRulesHTML(f); err != nil {
		fmt.Fprintf(os.Stderr, "error rendering rules HTML: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Generated %s.\n", *outPath)
}
