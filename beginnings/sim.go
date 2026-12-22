package beginnings

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
	"strings"
)

const (
	StrategyRandom = "random"
	StrategyFocus  = "focus"
	StrategyMinMax = "min-max" // alias for StrategyFocus
)

// SimConfig configures a Monte Carlo simulation of 9-card Beginnings runs.
type SimConfig struct {
	Runs     int
	Seed     int64
	Strategy string // "random" (default), "focus", or alias "min-max"
	Target   string // canonical Status Pool, Attribute, or Skill name for focus/min-max strategy
}

// StatDistribution summarizes simulated final values for a single target across all runs.
type StatDistribution struct {
	Layer       Layer
	Target      string
	Base        int
	FloorCap    int
	CeilCap     int
	Mean        float64
	Min         int
	Max         int
	Median      float64 // P50
	P95         float64
	CapHits     int
	CapHitPct   float64
	FloorHits   int
	FloorHitPct float64
}

// AlignmentLeanings tracks final alignment distributions across simulated runs.
type AlignmentLeanings struct {
	// Single highest count across all 4 alignments; ties counted in Tied.
	Law   int
	Chaos int
	Good  int
	Evil  int
	Tied  int

	// Per-axis comparisons (Law vs Chaos, Good vs Evil).
	AxisLaw        int
	AxisChaos      int
	AxisLawChaosEq int
	AxisGood       int
	AxisEvil       int
	AxisGoodEvilEq int
}

// SimReport holds aggregate results from SimulateDeck.
type SimReport struct {
	CardCount    int
	Runs         int
	Seed         int64
	Strategy     string
	Target       string
	TargetLayer  Layer
	StatusStats  map[string]StatDistribution
	AttrStats    map[string]StatDistribution
	SkillStats   map[string]StatDistribution
	Alignments   AlignmentLeanings
}

// SimulateDeck runs cfg.Runs independent 9-card Beginnings character builds
// (3 distinct cards per Act, 1 chosen path per card) and returns summary statistics.
func SimulateDeck(cards []HookCard, cfg SimConfig) (SimReport, error) {
	if cfg.Runs <= 0 {
		return SimReport{}, fmt.Errorf("runs must be > 0, got %d", cfg.Runs)
	}

	strategy := strings.ToLower(strings.TrimSpace(cfg.Strategy))
	if strategy == "" {
		strategy = StrategyRandom
	}
	if strategy == StrategyMinMax {
		strategy = StrategyFocus
	}
	if strategy != StrategyRandom && strategy != StrategyFocus {
		return SimReport{}, fmt.Errorf("unknown strategy %q (want %q, %q, or %q)", cfg.Strategy, StrategyRandom, StrategyFocus, StrategyMinMax)
	}

	var targetLayer Layer
	targetName := strings.TrimSpace(cfg.Target)
	if strategy == StrategyFocus {
		if targetName == "" {
			return SimReport{}, fmt.Errorf("strategy %q requires a -target Status Pool, Attribute, or Skill name", strategy)
		}
		l, canonical, ok := lookupCanonicalTarget(targetName)
		if !ok {
			return SimReport{}, fmt.Errorf("unknown target %q (must be a canonical Status Pool, Attribute, or Skill)", targetName)
		}
		targetLayer = l
		targetName = canonical
	}

	byAct := map[Act][]HookCard{}
	for _, c := range cards {
		if _, ok := LockedActBudgets[c.Act]; ok {
			if len(c.Paths) == 0 {
				return SimReport{}, fmt.Errorf("card %q (%s) has no paths", c.Title, c.Act)
			}
			byAct[c.Act] = append(byAct[c.Act], c)
		}
	}
	for _, act := range []Act{ActI, ActII, ActIII} {
		if len(byAct[act]) < HooksPerAct {
			return SimReport{}, fmt.Errorf("%s has %d card(s); need at least %d cards per Act to simulate 9-card runs", act, len(byAct[act]), HooksPerAct)
		}
	}

	// Preallocate sample buffers per target.
	statusSamples := makeSamplesMap(ValidStatusPools, cfg.Runs)
	attrSamples := makeSamplesMap(ValidAttributes, cfg.Runs)
	skillSamples := makeSamplesMap(ValidSkills, cfg.Runs)

	// Reusable per-Act index buffers to avoid unnecessary allocations.
	actIndices := map[Act][]int{
		ActI:   makeSeq(len(byAct[ActI])),
		ActII:  makeSeq(len(byAct[ActII])),
		ActIII: makeSeq(len(byAct[ActIII])),
	}

	rng := rand.New(rand.NewSource(cfg.Seed))
	var aligns AlignmentLeanings

	for run := 0; run < cfg.Runs; run++ {
		ch := NewBlankCharacter()
		alignCounts := map[Alignment]int{
			AlignLaw:   0,
			AlignChaos: 0,
			AlignGood:  0,
			AlignEvil:  0,
		}

		for _, act := range []Act{ActI, ActII, ActIII} {
			actCards := byAct[act]
			idxs := actIndices[act]
			shuffleInts(rng, idxs)

			var chosenCards []int
			if strategy == StrategyRandom {
				chosenCards = idxs[:HooksPerAct]
			} else {
				// Pick the 3 cards whose best path yields the highest delta for targetName.
				// Ties are broken randomly because idxs was shuffled above.
				type scored struct {
					idx   int
					score int
				}
				best := make([]scored, 0, len(idxs))
				for _, idx := range idxs {
					c := actCards[idx]
					maxD := sumTargetDelta(c.Paths[0], targetLayer, targetName)
					for _, p := range c.Paths[1:] {
						if d := sumTargetDelta(p, targetLayer, targetName); d > maxD {
							maxD = d
						}
					}
					best = append(best, scored{idx: idx, score: maxD})
				}
				sort.SliceStable(best, func(i, j int) bool {
					return best[i].score > best[j].score
				})
				chosenCards = []int{best[0].idx, best[1].idx, best[2].idx}
			}

			for _, idx := range chosenCards {
				c := actCards[idx]
				var p HookPath
				if strategy == StrategyRandom {
					p = c.Paths[rng.Intn(len(c.Paths))]
				} else {
					bestD := sumTargetDelta(c.Paths[0], targetLayer, targetName)
					bestPaths := []HookPath{c.Paths[0]}
					for _, cand := range c.Paths[1:] {
						d := sumTargetDelta(cand, targetLayer, targetName)
						if d > bestD {
							bestD = d
							bestPaths = []HookPath{cand}
						} else if d == bestD {
							bestPaths = append(bestPaths, cand)
						}
					}
					p = bestPaths[rng.Intn(len(bestPaths))]
				}

				alignCounts[p.Alignment]++
				for _, m := range p.Modifiers {
					switch m.Layer {
					case LayerStatusPool:
						ch.StatusMax[m.Target] += m.Delta
					case LayerAttribute:
						ch.Attributes[m.Target] += m.Delta
					case LayerSkill:
						ch.SkillRanks[m.Target] += m.Delta
					}
				}
			}
		}

		// Record stat totals.
		for _, pool := range ValidStatusPools {
			statusSamples[pool][run] = ch.StatusMax[pool]
		}
		for _, attr := range ValidAttributes {
			attrSamples[attr][run] = ch.Attributes[attr]
		}
		for _, skill := range ValidSkills {
			skillSamples[skill][run] = ch.SkillRanks[skill]
		}

		// Record alignment leanings.
		switch {
		case alignCounts[AlignLaw] > alignCounts[AlignChaos]:
			aligns.AxisLaw++
		case alignCounts[AlignChaos] > alignCounts[AlignLaw]:
			aligns.AxisChaos++
		default:
			aligns.AxisLawChaosEq++
		}
		switch {
		case alignCounts[AlignGood] > alignCounts[AlignEvil]:
			aligns.AxisGood++
		case alignCounts[AlignEvil] > alignCounts[AlignGood]:
			aligns.AxisEvil++
		default:
			aligns.AxisGoodEvilEq++
		}

		maxA := alignCounts[AlignLaw]
		dom := AlignLaw
		tied := false
		for _, a := range []Alignment{AlignChaos, AlignGood, AlignEvil} {
			if alignCounts[a] > maxA {
				maxA = alignCounts[a]
				dom = a
				tied = false
			} else if alignCounts[a] == maxA {
				tied = true
			}
		}
		if tied {
			aligns.Tied++
		} else {
			switch dom {
			case AlignLaw:
				aligns.Law++
			case AlignChaos:
				aligns.Chaos++
			case AlignGood:
				aligns.Good++
			case AlignEvil:
				aligns.Evil++
			}
		}
	}

	report := SimReport{
		CardCount:   len(cards),
		Runs:        cfg.Runs,
		Seed:        cfg.Seed,
		Strategy:    strategy,
		Target:      targetName,
		TargetLayer: targetLayer,
		StatusStats: summarizeLayer(LayerStatusPool, ValidStatusPools, statusSamples, BaseStatusPool, MinStatusPool, MaxStatusPool),
		AttrStats:   summarizeLayer(LayerAttribute, ValidAttributes, attrSamples, BaseAttribute, MinAttribute, MaxAttribute),
		SkillStats:  summarizeLayer(LayerSkill, ValidSkills, skillSamples, BaseSkillRank, MinSkillRank, MaxSkillRank),
		Alignments:  aligns,
	}
	return report, nil
}

func lookupCanonicalTarget(name string) (Layer, string, bool) {
	lower := strings.ToLower(name)
	for _, t := range ValidStatusPools {
		if strings.ToLower(t) == lower {
			return LayerStatusPool, t, true
		}
	}
	for _, t := range ValidAttributes {
		if strings.ToLower(t) == lower {
			return LayerAttribute, t, true
		}
	}
	for _, t := range ValidSkills {
		if strings.ToLower(t) == lower {
			return LayerSkill, t, true
		}
	}
	return "", "", false
}

func makeSamplesMap(targets []string, n int) map[string][]int {
	m := make(map[string][]int, len(targets))
	for _, t := range targets {
		m[t] = make([]int, n)
	}
	return m
}

func makeSeq(n int) []int {
	s := make([]int, n)
	for i := 0; i < n; i++ {
		s[i] = i
	}
	return s
}

func shuffleInts(rng *rand.Rand, s []int) {
	for i := len(s) - 1; i > 0; i-- {
		j := rng.Intn(i + 1)
		s[i], s[j] = s[j], s[i]
	}
}

func summarizeLayer(layer Layer, targets []string, samples map[string][]int, base, floorCap, ceilCap int) map[string]StatDistribution {
	out := make(map[string]StatDistribution, len(targets))
	for _, t := range targets {
		vals := samples[t]
		sort.Ints(vals)
		n := len(vals)
		sum := 0
		capHits := 0
		floorHits := 0
		for _, v := range vals {
			sum += v
			if v >= ceilCap {
				capHits++
			}
			if v <= floorCap {
				floorHits++
			}
		}
		out[t] = StatDistribution{
			Layer:       layer,
			Target:      t,
			Base:        base,
			FloorCap:    floorCap,
			CeilCap:     ceilCap,
			Mean:        float64(sum) / float64(n),
			Min:         vals[0],
			Max:         vals[n-1],
			Median:      percentile(vals, 0.50),
			P95:         percentile(vals, 0.95),
			CapHits:     capHits,
			CapHitPct:   100.0 * float64(capHits) / float64(n),
			FloorHits:   floorHits,
			FloorHitPct: 100.0 * float64(floorHits) / float64(n),
		}
	}
	return out
}

func percentile(sorted []int, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	if len(sorted) == 1 {
		return float64(sorted[0])
	}
	pos := p * float64(len(sorted)-1)
	lo := int(math.Floor(pos))
	hi := int(math.Ceil(pos))
	if lo == hi {
		return float64(sorted[lo])
	}
	frac := pos - float64(lo)
	return float64(sorted[lo]) + frac*float64(sorted[hi]-sorted[lo])
}

// FormatText formats the Monte Carlo simulation report with clear, unmistakable column headers.
func (r SimReport) FormatText() string {
	var b strings.Builder

	fmt.Fprintf(&b, "Monte Carlo Simulation: %d runs (seed %d)\n", r.Runs, r.Seed)
	fmt.Fprintf(&b, "  Deck:     %d card(s)\n", r.CardCount)
	if r.Strategy == StrategyFocus {
		fmt.Fprintf(&b, "  Strategy: focus (optimizing %s %s)\n", r.TargetLayer, r.Target)
	} else {
		fmt.Fprintf(&b, "  Strategy: %s\n", r.Strategy)
	}

	writeSection := func(title string, targets []string, m map[string]StatDistribution) {
		fmt.Fprintf(&b, "\n%s (Bounds %d..%d, Base %d):\n", title, m[targets[0]].FloorCap, m[targets[0]].CeilCap, m[targets[0]].Base)
		fmt.Fprintf(&b, "  %-13s %6s %4s %5s %5s %4s %7s %8s\n",
			"Target", "Mean", "Min", "P50", "P95", "Max", "Cap%", "Floor%")
		for _, t := range targets {
			sd := m[t]
			marker := ""
			if r.Strategy == StrategyFocus && t == r.Target {
				marker = "  <-- target"
			}
			fmt.Fprintf(&b, "  %-13s %6.2f %4d %5.1f %5.1f %4d %6.2f%% %7.2f%%%s\n",
				t, sd.Mean, sd.Min, sd.Median, sd.P95, sd.Max, sd.CapHitPct, sd.FloorHitPct, marker)
		}
	}

	writeSection("Status Pools", ValidStatusPools, r.StatusStats)
	writeSection("Attributes", ValidAttributes, r.AttrStats)
	writeSection("Skills", ValidSkills, r.SkillStats)

	pct := func(count int) float64 {
		return 100.0 * float64(count) / float64(r.Runs)
	}
	a := r.Alignments
	fmt.Fprintf(&b, "\nFinal Alignment Leanings (across %d runs):\n", r.Runs)
	fmt.Fprintf(&b, "  Dominant Single Alignment: Law=%d (%.1f%%) | Chaos=%d (%.1f%%) | Good=%d (%.1f%%) | Evil=%d (%.1f%%) | Tied=%d (%.1f%%)\n",
		a.Law, pct(a.Law), a.Chaos, pct(a.Chaos), a.Good, pct(a.Good), a.Evil, pct(a.Evil), a.Tied, pct(a.Tied))
	fmt.Fprintf(&b, "  Law vs Chaos Axis:         Law=%d (%.1f%%) | Chaos=%d (%.1f%%) | Tied=%d (%.1f%%)\n",
		a.AxisLaw, pct(a.AxisLaw), a.AxisChaos, pct(a.AxisChaos), a.AxisLawChaosEq, pct(a.AxisLawChaosEq))
	fmt.Fprintf(&b, "  Good vs Evil Axis:         Good=%d (%.1f%%) | Evil=%d (%.1f%%) | Tied=%d (%.1f%%)\n",
		a.AxisGood, pct(a.AxisGood), a.AxisEvil, pct(a.AxisEvil), a.AxisGoodEvilEq, pct(a.AxisGoodEvilEq))

	return b.String()
}
