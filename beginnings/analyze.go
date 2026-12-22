package beginnings

import (
	"fmt"
	"sort"
	"strings"
)

// StatReach summarizes modifier frequency and min/max reachable totals across
// legal 9-card builds (up to 3 distinct cards per Act) for a single target.
type StatReach struct {
	Layer         Layer
	Target        string
	Base          int
	FloorCap      int
	CeilCap       int
	MinPossible   int
	MaxPossible   int
	ExceedsFloor  bool
	ExceedsCeil   bool
	HitsFloor     bool
	HitsCeil      bool
	PathCount     int
	PositiveCount int
	NegativeCount int
	Uncovered     bool
}

// DeckReport holds strict per-card and deck-wide validation errors plus
// cross-card balance metrics. There is no separate warnings tier: every
// missing-Act count and theoretical 9-card cap/floor breach is a hard error
// in Issues.
type DeckReport struct {
	CardCount       int
	ActCounts       map[Act]int
	AlignmentCounts map[Alignment]int
	StatusReach     map[string]StatReach
	AttributeReach  map[string]StatReach
	SkillReach      map[string]StatReach
	ZeroCoverage    []string
	Issues          []Issue
}

// AnalyzeDeck runs strict per-card and deck-wide validation and computes
// Act counts, alignment path distribution, modifier frequency, zero-coverage
// stats, and exact min/max reachable totals across up to 3 distinct cards per Act.
// Missing/underfilled Acts (< 3 cards) and theoretical 9-card bounds outside
// global caps are recorded as hard errors in report.Issues.
func AnalyzeDeck(cards []HookCard) DeckReport {
	report := DeckReport{
		CardCount: len(cards),
		ActCounts: map[Act]int{
			ActI:   0,
			ActII:  0,
			ActIII: 0,
		},
		AlignmentCounts: map[Alignment]int{
			AlignLaw:   0,
			AlignChaos: 0,
			AlignGood:  0,
			AlignEvil:  0,
		},
		StatusReach:    make(map[string]StatReach, len(ValidStatusPools)),
		AttributeReach: make(map[string]StatReach, len(ValidAttributes)),
		SkillReach:     make(map[string]StatReach, len(ValidSkills)),
		Issues:         CheckDeck(cards),
	}

	cardsByAct := map[Act][]HookCard{}
	seenTitles := make(map[string]int, len(cards))
	for _, card := range cards {
		normTitle := strings.ToLower(strings.TrimSpace(card.Title))
		if normTitle != "" {
			seenTitles[normTitle]++
			if seenTitles[normTitle] > 1 {
				report.Issues = append(report.Issues, Issue{
					CardTitle: card.Title,
					Field:     "duplicate_title",
					Message:   fmt.Sprintf("duplicate card title %q (every card in a deck must have a unique title)", card.Title),
				})
			}
		}
		if _, ok := LockedActBudgets[card.Act]; ok {
			report.ActCounts[card.Act]++
			cardsByAct[card.Act] = append(cardsByAct[card.Act], card)
		}
		for _, p := range card.Paths {
			if alignmentSet[p.Alignment] {
				report.AlignmentCounts[p.Alignment]++
			}
		}
	}

	for _, act := range []Act{ActI, ActII, ActIII} {
		n := report.ActCounts[act]
		if n < HooksPerAct {
			report.Issues = append(report.Issues, Issue{
				Field:   "act_count",
				Message: fmt.Sprintf("%s has %d card(s); need at least %d for full 9-card reachability", act, n, HooksPerAct),
			})
		}
	}

	analyzeLayer(&report, LayerStatusPool, ValidStatusPools, BaseStatusPool, MinStatusPool, MaxStatusPool, cardsByAct, report.StatusReach)
	analyzeLayer(&report, LayerAttribute, ValidAttributes, BaseAttribute, MinAttribute, MaxAttribute, cardsByAct, report.AttributeReach)
	analyzeLayer(&report, LayerSkill, ValidSkills, BaseSkillRank, MinSkillRank, MaxSkillRank, cardsByAct, report.SkillReach)

	return report
}

func analyzeLayer(
	report *DeckReport,
	layer Layer,
	targets []string,
	base, floorCap, ceilCap int,
	cardsByAct map[Act][]HookCard,
	out map[string]StatReach,
) {
	for _, target := range targets {
		sr := StatReach{
			Layer:    layer,
			Target:   target,
			Base:     base,
			FloorCap: floorCap,
			CeilCap:  ceilCap,
		}

		minSum := base
		maxSum := base

		for _, act := range []Act{ActI, ActII, ActIII} {
			actCards := cardsByAct[act]
			if len(actCards) == 0 {
				continue
			}

			cardMins := make([]int, 0, len(actCards))
			cardMaxs := make([]int, 0, len(actCards))

			for _, card := range actCards {
				if len(card.Paths) == 0 {
					continue
				}
				cMin := 0
				cMax := 0
				first := true

				for _, p := range card.Paths {
					delta := sumTargetDelta(p, layer, target)
					if delta != 0 {
						sr.PathCount++
						if delta > 0 {
							sr.PositiveCount++
						} else {
							sr.NegativeCount++
						}
					}
					if first {
						cMin = delta
						cMax = delta
						first = false
					} else {
						if delta < cMin {
							cMin = delta
						}
						if delta > cMax {
							cMax = delta
						}
					}
				}
				cardMins = append(cardMins, cMin)
				cardMaxs = append(cardMaxs, cMax)
			}

			sort.Ints(cardMins)
			sort.Slice(cardMaxs, func(i, j int) bool {
				return cardMaxs[i] > cardMaxs[j]
			})

			pickCount := HooksPerAct
			if len(cardMins) < pickCount {
				pickCount = len(cardMins)
			}

			for i := 0; i < pickCount; i++ {
				if cardMins[i] < 0 {
					minSum += cardMins[i]
				}
			}
			for i := 0; i < pickCount; i++ {
				if cardMaxs[i] > 0 {
					maxSum += cardMaxs[i]
				}
			}
		}

		sr.MinPossible = minSum
		sr.MaxPossible = maxSum
		sr.ExceedsFloor = sr.MinPossible < floorCap
		sr.ExceedsCeil = sr.MaxPossible > ceilCap
		sr.HitsFloor = sr.MinPossible == floorCap && (sr.NegativeCount > 0 || base > floorCap)
		sr.HitsCeil = sr.MaxPossible == ceilCap
		sr.Uncovered = sr.PathCount == 0

		if sr.Uncovered {
			report.ZeroCoverage = append(report.ZeroCoverage, fmt.Sprintf("%s:%s", layer, target))
		}
		if sr.ExceedsFloor {
			report.Issues = append(report.Issues, Issue{
				Field:   fmt.Sprintf("%s_floor", layer),
				Message: fmt.Sprintf("%s %s min possible %d drops below floor %d", layer, target, sr.MinPossible, floorCap),
			})
		}
		if sr.ExceedsCeil {
			report.Issues = append(report.Issues, Issue{
				Field:   fmt.Sprintf("%s_cap", layer),
				Message: fmt.Sprintf("%s %s max possible %d exceeds cap %d", layer, target, sr.MaxPossible, ceilCap),
			})
		}

		out[target] = sr
	}
}

func sumTargetDelta(p HookPath, layer Layer, target string) int {
	sum := 0
	for _, m := range p.Modifiers {
		if m.Layer == layer && m.Target == target {
			sum += m.Delta
		}
	}
	return sum
}

// FormatText returns a human-readable strict deck validation and balance report.
func (r DeckReport) FormatText() string {
	var b strings.Builder

	fmt.Fprintf(&b, "Deck Summary: %d card(s)\n", r.CardCount)
	fmt.Fprintf(&b, "  Acts:       Act I=%d | Act II=%d | Act III=%d\n",
		r.ActCounts[ActI], r.ActCounts[ActII], r.ActCounts[ActIII])
	fmt.Fprintf(&b, "  Alignments: Law=%d | Chaos=%d | Good=%d | Evil=%d\n",
		r.AlignmentCounts[AlignLaw], r.AlignmentCounts[AlignChaos],
		r.AlignmentCounts[AlignGood], r.AlignmentCounts[AlignEvil])

	if len(r.ZeroCoverage) > 0 {
		fmt.Fprintf(&b, "\nZero-Coverage Targets (%d):\n", len(r.ZeroCoverage))
		fmt.Fprintf(&b, "  %s\n", strings.Join(r.ZeroCoverage, ", "))
	}

	writeLayerSection := func(title string, targets []string, m map[string]StatReach) {
		fmt.Fprintf(&b, "\n%s (Target: Min..Max | Cap | Appears On (+pos/-neg)):\n", title)
		for _, t := range targets {
			sr := m[t]
			flag := ""
			switch {
			case sr.ExceedsFloor && sr.ExceedsCeil:
				flag = " [EXCEEDS FLOOR & CAP]"
			case sr.ExceedsFloor:
				flag = " [EXCEEDS FLOOR]"
			case sr.ExceedsCeil:
				flag = " [EXCEEDS CAP]"
			case sr.Uncovered:
				flag = " [UNCOVERED]"
			case sr.HitsFloor || sr.HitsCeil:
				flag = " [HITS BOUND]"
			}
			fmt.Fprintf(&b, "  %-13s %2d..%2d | %2d..%2d | %d (+%d/-%d)%s\n",
				t+":", sr.MinPossible, sr.MaxPossible,
				sr.FloorCap, sr.CeilCap,
				sr.PathCount, sr.PositiveCount, sr.NegativeCount, flag)
		}
	}

	writeLayerSection("Status Pools", ValidStatusPools, r.StatusReach)
	writeLayerSection("Attributes", ValidAttributes, r.AttributeReach)
	writeLayerSection("Skills", ValidSkills, r.SkillReach)

	if len(r.Issues) == 0 {
		fmt.Fprintf(&b, "\nValidation: OK (0 errors across %d card(s))\n", r.CardCount)
	} else {
		fmt.Fprintf(&b, "\nValidation: FAILED (%d error(s) across %d card(s)):\n", len(r.Issues), r.CardCount)
		for _, issue := range r.Issues {
			fmt.Fprintf(&b, "  - %s\n", issue)
		}
	}

	return b.String()
}
