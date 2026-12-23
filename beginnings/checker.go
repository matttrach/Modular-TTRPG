package beginnings

import (
	"fmt"
	"sort"
)

// Issue represents a single balance or rules validation finding.
type Issue struct {
	CardTitle string
	PathName  string
	Field     string
	Message   string
}

func (i Issue) String() string {
	loc := i.CardTitle
	if i.PathName != "" {
		loc += " / " + i.PathName
	}
	if loc == "" {
		loc = "build"
	}
	return fmt.Sprintf("[%s] %s: %s", loc, i.Field, i.Message)
}

var (
	statusPoolSet = toSet(ValidStatusPools)
	attributeSet  = toSet(ValidAttributes)
	skillSet      = toSet(ValidSkills)
	alignmentSet  = map[Alignment]bool{
		AlignLaw:   true,
		AlignChaos: true,
		AlignGood:  true,
		AlignEvil:  true,
	}
)

func toSet(items []string) map[string]bool {
	m := make(map[string]bool, len(items))
	for _, it := range items {
		m[it] = true
	}
	return m
}

// areOppositeAlignments reports whether a and b are direct opposites on the
// 2-axis Gygaxian alignment track (Law/Chaos or Good/Evil).
func areOppositeAlignments(a, b Alignment) bool {
	return (a == AlignLaw && b == AlignChaos) ||
		(a == AlignChaos && b == AlignLaw) ||
		(a == AlignGood && b == AlignEvil) ||
		(a == AlignEvil && b == AlignGood)
}

// CheckCard validates a HookCard's metadata, alignment-pair rule (2 paths must
// be orthogonal/adjacent, never opposite or identical), and every alignment
// path against the locked-in budget for its Act.
func CheckCard(card HookCard) []Issue {
	var issues []Issue

	budget, ok := LockedActBudgets[card.Act]
	if !ok {
		return []Issue{{
			CardTitle: card.Title,
			Field:     "act",
			Message:   fmt.Sprintf("invalid Act %d (must be 1, 2, or 3)", card.Act),
		}}
	}

	if card.Title == "" {
		issues = append(issues, Issue{
			Field:   "title",
			Message: "card title is empty",
		})
	}

	if len(card.Paths) != 2 {
		issues = append(issues, Issue{
			CardTitle: card.Title,
			Field:     "paths",
			Message:   fmt.Sprintf("expected 2 alignment-tied paths, got %d", len(card.Paths)),
		})
	} else {
		a, b := card.Paths[0].Alignment, card.Paths[1].Alignment
		if alignmentSet[a] && alignmentSet[b] {
			if areOppositeAlignments(a, b) {
				issues = append(issues, Issue{
					CardTitle: card.Title,
					Field:     "alignment_pair",
					Message:   fmt.Sprintf("opposite alignments %s and %s are not allowed (use Law+Good, Law+Evil, Chaos+Good, or Chaos+Evil)", a, b),
				})
			} else if a == b {
				issues = append(issues, Issue{
					CardTitle: card.Title,
					Field:     "alignment_pair",
					Message:   fmt.Sprintf("duplicate alignment %s on both paths (use orthogonal pairs: Law+Good, Law+Evil, Chaos+Good, or Chaos+Evil)", a),
				})
			}
		}
	}

	if card.Act == ActI && card.Requirement != "" {
		issues = append(issues, Issue{
			CardTitle: card.Title,
			Field:     "requirement",
			Message:   fmt.Sprintf("Act I cards must have no prerequisite gate (got %q)", card.Requirement),
		})
	}

	if len(card.Paths) == 2 && pathModifierSignature(card.Paths[0]) == pathModifierSignature(card.Paths[1]) {
		issues = append(issues, Issue{
			CardTitle: card.Title,
			Field:     "identical_paths",
			Message:   "both paths have the exact same modifier set; differentiate at least one stat modifier",
		})
	}

	isHeritage := isHeritageOriginCard(card)
	if !isHeritage && len(card.Paths) == 2 && card.Paths[0].DC > 0 && card.Paths[0].DC == card.Paths[1].DC {
		issues = append(issues, Issue{
			CardTitle: card.Title,
			Field:     "identical_dc",
			Message:   fmt.Sprintf("both paths have the same DC (%d); vary the DC between paths", card.Paths[0].DC),
		})
	}
	for _, p := range card.Paths {
		issues = append(issues, checkPathDifficulty(card.Title, card.Act, isHeritage, p)...)
		issues = append(issues, CheckPath(card.Title, budget, p)...)
	}

	return issues
}

var canonicalHeritages = map[string]bool{
	"Human":          true,
	"Dark Elf":       true,
	"Gnome":          true,
	"Half-Elf":       true,
	"Half-Orc":       true,
	"Halfling":       true,
	"High Elf":       true,
	"Hill Dwarf":     true,
	"Mountain Dwarf": true,
	"Orc":            true,
	"Wood Elf":       true,
}

func isHeritageOriginCard(card HookCard) bool {
	if card.Act != ActI || len(card.Paths) == 0 {
		return false
	}
	for _, p := range card.Paths {
		if !canonicalHeritages[p.Name] {
			return false
		}
	}
	return true
}

func checkPathDifficulty(cardTitle string, act Act, isHeritage bool, p HookPath) []Issue {
	var issues []Issue
	if isHeritage {
		if p.Check != "" {
			issues = append(issues, Issue{
				CardTitle: cardTitle,
				PathName:  p.Name,
				Field:     "check",
				Message:   fmt.Sprintf("Act I heritage origin cards are auto-choice and must not have a check (got %q)", p.Check),
			})
		}
		if p.DC != 0 {
			issues = append(issues, Issue{
				CardTitle: cardTitle,
				PathName:  p.Name,
				Field:     "dc",
				Message:   fmt.Sprintf("Act I heritage origin cards are auto-choice and must not have a DC (got %d)", p.DC),
			})
		}
		return issues
	}

	if !attributeSet[p.Check] && !skillSet[p.Check] {
		issues = append(issues, Issue{
			CardTitle: cardTitle,
			PathName:  p.Name,
			Field:     "check",
			Message:   fmt.Sprintf("rollable path check %q must be a valid Attribute or Skill", p.Check),
		})
	}
	switch act {
	case ActI:
		if p.DC < 11 || p.DC > 13 {
			issues = append(issues, Issue{
				CardTitle: cardTitle,
				PathName:  p.Name,
				Field:     "dc",
				Message:   fmt.Sprintf("Act I event path DC must be 11, 12, or 13 (got %d)", p.DC),
			})
		}
	case ActII:
		if p.DC != 14 && p.DC != 15 {
			issues = append(issues, Issue{
				CardTitle: cardTitle,
				PathName:  p.Name,
				Field:     "dc",
				Message:   fmt.Sprintf("Act II path DC must be 14 or 15 (got %d)", p.DC),
			})
		}
	case ActIII:
		if p.DC < 16 || p.DC > 18 {
			issues = append(issues, Issue{
				CardTitle: cardTitle,
				PathName:  p.Name,
				Field:     "dc",
				Message:   fmt.Sprintf("Act III path DC must be 16, 17, or 18 (got %d)", p.DC),
			})
		}
	}
	return issues
}

// CheckPath validates one HookPath against the given ActBudget.
func CheckPath(cardTitle string, budget ActBudget, path HookPath) []Issue {
	var issues []Issue

	if !alignmentSet[path.Alignment] {
		issues = append(issues, Issue{
			CardTitle: cardTitle,
			PathName:  path.Name,
			Field:     "alignment",
			Message:   fmt.Sprintf("invalid alignment %q (must be Law, Chaos, Good, or Evil)", path.Alignment),
		})
	}

	statusDeltas := make(map[string]int)
	attrDeltas := make(map[string]int)
	skillDeltas := make(map[string]int)

	for _, m := range path.Modifiers {
		if m.Delta == 0 {
			issues = append(issues, Issue{
				CardTitle: cardTitle,
				PathName:  path.Name,
				Field:     "modifier",
				Message:   fmt.Sprintf("modifier for %q has zero delta", m.Target),
			})
			continue
		}

		switch m.Layer {
		case LayerStatusPool:
			if !statusPoolSet[m.Target] {
				issues = append(issues, Issue{
					CardTitle: cardTitle,
					PathName:  path.Name,
					Field:     "status_pool",
					Message:   fmt.Sprintf("unknown status pool %q", m.Target),
				})
				continue
			}
			statusDeltas[m.Target] += m.Delta

		case LayerAttribute:
			if !attributeSet[m.Target] {
				issues = append(issues, Issue{
					CardTitle: cardTitle,
					PathName:  path.Name,
					Field:     "attribute",
					Message:   fmt.Sprintf("unknown attribute %q", m.Target),
				})
				continue
			}
			attrDeltas[m.Target] += m.Delta

		case LayerSkill:
			if !skillSet[m.Target] {
				issues = append(issues, Issue{
					CardTitle: cardTitle,
					PathName:  path.Name,
					Field:     "skill",
					Message:   fmt.Sprintf("unknown skill %q", m.Target),
				})
				continue
			}
			skillDeltas[m.Target] += m.Delta

		default:
			issues = append(issues, Issue{
				CardTitle: cardTitle,
				PathName:  path.Name,
				Field:     "layer",
				Message:   fmt.Sprintf("unknown layer %q for target %q", m.Layer, m.Target),
			})
		}
	}

	issues = append(issues, checkLayerBudget(cardTitle, path.Name, "status_pool", statusDeltas, budget.StatusMaxNet, budget.LegalStatusTuples)...)
	issues = append(issues, checkLayerBudget(cardTitle, path.Name, "attribute", attrDeltas, budget.AttributeNet, budget.LegalAbilityTuples)...)
	issues = append(issues, checkLayerBudget(cardTitle, path.Name, "skill", skillDeltas, budget.SkillRankNet, budget.LegalSkillTuples)...)

	return issues
}

func checkLayerBudget(cardTitle, pathName, field string, deltas map[string]int, wantNet int, legalTuples [][]int) []Issue {
	var issues []Issue

	tuple := make([]int, 0, len(deltas))
	net := 0
	for target, val := range deltas {
		if val == 0 {
			continue
		}
		if val > MaxSingleStatDelta || val < -MaxSingleStatDelta {
			issues = append(issues, Issue{
				CardTitle: cardTitle,
				PathName:  pathName,
				Field:     field,
				Message:   fmt.Sprintf("%s delta %+d exceeds per-card single-stat cap (±%d)", target, val, MaxSingleStatDelta),
			})
		}
		tuple = append(tuple, val)
		net += val
	}

	if net != wantNet {
		issues = append(issues, Issue{
			CardTitle: cardTitle,
			PathName:  pathName,
			Field:     field,
			Message:   fmt.Sprintf("net delta is %+d, want %+d (tuple %v)", net, wantNet, sortedDesc(tuple)),
		})
	} else if !matchesAnyTuple(tuple, legalTuples) {
		issues = append(issues, Issue{
			CardTitle: cardTitle,
			PathName:  pathName,
			Field:     field,
			Message:   fmt.Sprintf("tuple %v is not in the legal menu %v", sortedDesc(tuple), legalTuples),
		})
	}

	return issues
}

func matchesAnyTuple(got []int, legal [][]int) bool {
	g := sortedDesc(got)
	for _, candidate := range legal {
		c := sortedDesc(candidate)
		if len(g) != len(c) {
			continue
		}
		match := true
		for i := range g {
			if g[i] != c[i] {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}

func sortedDesc(in []int) []int {
	out := make([]int, len(in))
	copy(out, in)
	sort.Slice(out, func(i, j int) bool {
		return out[i] > out[j]
	})
	return out
}

// SelectedPick pairs an Act with a chosen HookPath for simulating a 9-card run.
type SelectedPick struct {
	CardTitle string
	Act       Act
	Path      HookPath
}

// CheckBuild applies up to 9 picked paths to a blank Character and checks both
// per-card Act budgets and end-of-Beginnings global caps (Status Max 0–15,
// Attributes 4–18, Skill Ranks 0–8).
func CheckBuild(picks []SelectedPick) (*Character, []Issue) {
	c := NewBlankCharacter()
	var issues []Issue

	actCounts := map[Act]int{ActI: 0, ActII: 0, ActIII: 0}
	for _, pick := range picks {
		budget, ok := LockedActBudgets[pick.Act]
		if !ok {
			issues = append(issues, Issue{
				CardTitle: pick.CardTitle,
				PathName:  pick.Path.Name,
				Field:     "act",
				Message:   fmt.Sprintf("invalid Act %d", pick.Act),
			})
			continue
		}

		actCounts[pick.Act]++
		issues = append(issues, CheckPath(pick.CardTitle, budget, pick.Path)...)

		for _, m := range pick.Path.Modifiers {
			switch m.Layer {
			case LayerStatusPool:
				if statusPoolSet[m.Target] {
					c.StatusMax[m.Target] += m.Delta
				}
			case LayerAttribute:
				if attributeSet[m.Target] {
					c.Attributes[m.Target] += m.Delta
				}
			case LayerSkill:
				if skillSet[m.Target] {
					c.SkillRanks[m.Target] += m.Delta
				}
			}
		}
		if alignmentSet[pick.Path.Alignment] {
			c.Alignments[pick.Path.Alignment]++
		}
		if pick.Path.CharacterHook != "" {
			c.Hooks = append(c.Hooks, pick.Path.CharacterHook)
		}
	}

	if len(picks) != TotalHooks {
		issues = append(issues, Issue{
			Field:   "total_hooks",
			Message: fmt.Sprintf("expected %d hooks across 3 Acts, got %d", TotalHooks, len(picks)),
		})
	}
	for _, act := range []Act{ActI, ActII, ActIII} {
		if actCounts[act] != HooksPerAct {
			issues = append(issues, Issue{
				Field:   "act_count",
				Message: fmt.Sprintf("%s has %d hooks, want %d", act, actCounts[act], HooksPerAct),
			})
		}
	}

	for _, pool := range ValidStatusPools {
		v := c.StatusMax[pool]
		if v < MinStatusPool || v > MaxStatusPool {
			issues = append(issues, Issue{
				Field:   "status_cap",
				Message: fmt.Sprintf("%s max is %d (outside %d–%d cap)", pool, v, MinStatusPool, MaxStatusPool),
			})
		}
	}
	for _, attr := range ValidAttributes {
		v := c.Attributes[attr]
		if v < MinAttribute || v > MaxAttribute {
			issues = append(issues, Issue{
				Field:   "attribute_cap",
				Message: fmt.Sprintf("%s is %d (outside %d–%d cap)", attr, v, MinAttribute, MaxAttribute),
			})
		}
	}
	for _, skill := range ValidSkills {
		v := c.SkillRanks[skill]
		if v < MinSkillRank || v > MaxSkillRank {
			issues = append(issues, Issue{
				Field:   "skill_cap",
				Message: fmt.Sprintf("%s rank is %d (outside %d–%d cap)", skill, v, MinSkillRank, MaxSkillRank),
			})
		}
	}

	return c, issues
}

// CheckDeck validates every HookCard in a slice and returns total issues.
func CheckDeck(cards []HookCard) []Issue {
	var all []Issue
	for _, card := range cards {
		all = append(all, CheckCard(card)...)
	}
	return all
}

// pathModifierSignature returns a canonical string of aggregated non-zero
// modifiers for a path so order-independent duplicate modifier sets are caught.
func pathModifierSignature(p HookPath) string {
	net := make(map[string]int, len(p.Modifiers))
	for _, m := range p.Modifiers {
		if m.Delta == 0 {
			continue
		}
		key := fmt.Sprintf("%s:%s", m.Layer, m.Target)
		net[key] += m.Delta
	}
	keys := make([]string, 0, len(net))
	for k, v := range net {
		if v != 0 {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	out := ""
	for _, k := range keys {
		out += fmt.Sprintf("%s=%+d;", k, net[k])
	}
	return out
}
