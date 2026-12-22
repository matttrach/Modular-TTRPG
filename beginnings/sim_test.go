package beginnings

import (
	"strings"
	"testing"
)

func TestSimulateDeck_DeterministicAndWithinBounds(t *testing.T) {
	cards, err := LoadCardsFromDir("cards")
	if err != nil {
		t.Fatalf("LoadCardsFromDir(cards) failed: %v", err)
	}

	cfg := SimConfig{Runs: 500, Seed: 12345, Strategy: StrategyRandom}
	r1, err := SimulateDeck(cards, cfg)
	if err != nil {
		t.Fatalf("SimulateDeck run 1 failed: %v", err)
	}
	r2, err := SimulateDeck(cards, cfg)
	if err != nil {
		t.Fatalf("SimulateDeck run 2 failed: %v", err)
	}

	if r1.Runs != 500 || r1.CardCount != 108 {
		t.Fatalf("unexpected report header: runs=%d cards=%d", r1.Runs, r1.CardCount)
	}

	// Deterministic seeding check.
	if r1.Alignments != r2.Alignments {
		t.Errorf("expected identical alignment leanings for same seed, got %+v vs %+v", r1.Alignments, r2.Alignments)
	}
	for _, attr := range ValidAttributes {
		if r1.AttrStats[attr] != r2.AttrStats[attr] {
			t.Errorf("non-deterministic %s stats: %+v vs %+v", attr, r1.AttrStats[attr], r2.AttrStats[attr])
		}
		sd := r1.AttrStats[attr]
		if sd.Min < MinAttribute || sd.Max > MaxAttribute {
			t.Errorf("attribute %s out of bounds [%d..%d]: min=%d max=%d", attr, MinAttribute, MaxAttribute, sd.Min, sd.Max)
		}
	}
	for _, pool := range ValidStatusPools {
		sd := r1.StatusStats[pool]
		if sd.Min < MinStatusPool || sd.Max > MaxStatusPool {
			t.Errorf("status pool %s out of bounds [%d..%d]: min=%d max=%d", pool, MinStatusPool, MaxStatusPool, sd.Min, sd.Max)
		}
	}
	for _, skill := range ValidSkills {
		sd := r1.SkillStats[skill]
		if sd.Min < MinSkillRank || sd.Max > MaxSkillRank {
			t.Errorf("skill %s out of bounds [%d..%d]: min=%d max=%d", skill, MinSkillRank, MaxSkillRank, sd.Min, sd.Max)
		}
	}

	// Alignment totals must sum to Runs.
	a := r1.Alignments
	if total := a.Law + a.Chaos + a.Good + a.Evil + a.Tied; total != cfg.Runs {
		t.Errorf("dominant alignment counts sum to %d, want %d", total, cfg.Runs)
	}
	if total := a.AxisLaw + a.AxisChaos + a.AxisLawChaosEq; total != cfg.Runs {
		t.Errorf("Law/Chaos axis counts sum to %d, want %d", total, cfg.Runs)
	}
	if total := a.AxisGood + a.AxisEvil + a.AxisGoodEvilEq; total != cfg.Runs {
		t.Errorf("Good/Evil axis counts sum to %d, want %d", total, cfg.Runs)
	}

	out := r1.FormatText()
	if !strings.Contains(out, "Cap%") || !strings.Contains(out, "Floor%") {
		t.Errorf("FormatText missing clear column headers:\n%s", out)
	}
}

func TestSimulateDeck_FocusRaisesTargetMeanAndSupportsMinMaxAlias(t *testing.T) {
	cards, err := LoadCardsFromDir("cards")
	if err != nil {
		t.Fatalf("LoadCardsFromDir(cards) failed: %v", err)
	}

	randReport, err := SimulateDeck(cards, SimConfig{Runs: 500, Seed: 42, Strategy: StrategyRandom})
	if err != nil {
		t.Fatalf("random sim failed: %v", err)
	}
	focusReport, err := SimulateDeck(cards, SimConfig{Runs: 500, Seed: 42, Strategy: StrategyFocus, Target: "Strength"})
	if err != nil {
		t.Fatalf("focus sim failed: %v", err)
	}
	aliasReport, err := SimulateDeck(cards, SimConfig{Runs: 500, Seed: 42, Strategy: StrategyMinMax, Target: "strength"})
	if err != nil {
		t.Fatalf("min-max alias sim failed: %v", err)
	}

	if focusReport.AttrStats["Strength"].Mean <= randReport.AttrStats["Strength"].Mean {
		t.Errorf("expected focus Strength mean (%.2f) > random mean (%.2f)",
			focusReport.AttrStats["Strength"].Mean, randReport.AttrStats["Strength"].Mean)
	}
	if focusReport.AttrStats["Strength"] != aliasReport.AttrStats["Strength"] {
		t.Errorf("expected min-max alias to match focus strategy exactly")
	}

	// Skill focus check.
	skillFocus, err := SimulateDeck(cards, SimConfig{Runs: 500, Seed: 42, Strategy: StrategyFocus, Target: "Melee"})
	if err != nil {
		t.Fatalf("skill focus sim failed: %v", err)
	}
	if skillFocus.SkillStats["Melee"].Mean <= randReport.SkillStats["Melee"].Mean {
		t.Errorf("expected focus Melee mean (%.2f) > random mean (%.2f)",
			skillFocus.SkillStats["Melee"].Mean, randReport.SkillStats["Melee"].Mean)
	}
}

func TestSimulateDeck_ValidationErrors(t *testing.T) {
	cards, err := LoadCardsFromDir("cards")
	if err != nil {
		t.Fatalf("LoadCardsFromDir(cards) failed: %v", err)
	}
	if _, err := SimulateDeck(cards, SimConfig{Runs: 0}); err == nil {
		t.Error("expected error for runs=0")
	}
	if _, err := SimulateDeck(cards, SimConfig{Runs: 10, Strategy: "bogus"}); err == nil {
		t.Error("expected error for unknown strategy")
	}
	if _, err := SimulateDeck(cards, SimConfig{Runs: 10, Strategy: StrategyFocus}); err == nil {
		t.Error("expected error for focus strategy without target")
	}
	if _, err := SimulateDeck(cards, SimConfig{Runs: 10, Strategy: StrategyFocus, Target: "NonExistent"}); err == nil {
		t.Error("expected error for unknown focus target")
	}
}
