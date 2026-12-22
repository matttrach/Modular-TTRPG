// Command simhooks runs Monte Carlo simulations of 9-card Beginnings character builds
// (3 distinct cards per Act, 1 chosen path per card) against a HookCard directory.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/matttrach/Modular-TTRPG/beginnings"
)

func main() {
	dirPath := flag.String("dir", "beginnings/cards", "path to directory of HookCard JSON files")
	runs := flag.Int("runs", 10000, "number of 9-card runs to simulate")
	seed := flag.Int64("seed", 42, "PRNG seed for reproducible simulations")
	strategy := flag.String("strategy", beginnings.StrategyRandom, "selection strategy: random or focus (alias: min-max)")
	target := flag.String("target", "", "primary Status Pool, Attribute, or Skill to optimize when -strategy focus")
	flag.Parse()

	cards, err := beginnings.LoadCardsFromDir(*dirPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error loading cards: %v\n", err)
		os.Exit(1)
	}

	report, err := beginnings.SimulateDeck(cards, beginnings.SimConfig{
		Runs:     *runs,
		Seed:     *seed,
		Strategy: *strategy,
		Target:   *target,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "simulation error: %v\n", err)
		os.Exit(1)
	}

	fmt.Print(report.FormatText())
}
