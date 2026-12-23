package beginnings

import (
	"strings"
	"testing"
)

func TestExpectedNineCardTotals(t *testing.T) {
	status, attr, skill := ExpectedNineCardTotals()
	// Act I (0, +2, +1) × 3 + Act II (0, +2, +2) × 3 + Act III (+1, +1, +3) × 3
	if status != 3 {
		t.Errorf("expected StatusMax net +3, got %+d", status)
	}
	if attr != 15 {
		t.Errorf("expected Attribute net +15, got %+d", attr)
	}
	if skill != 18 {
		t.Errorf("expected SkillRank net +18, got %+d", skill)
	}
}

func TestCheckCard_AlignmentPairRules(t *testing.T) {
	makeActICard := func(a, b Alignment) HookCard {
		return HookCard{
			Title: "Pair Test",
			Act:   ActI,
			Paths: []HookPath{
				{Name: "P1", Alignment: a, Check: "Strength", DC: 12, Modifiers: []Modifier{
					{Layer: LayerAttribute, Target: "Strength", Delta: 2},
					{Layer: LayerSkill, Target: "Melee", Delta: 1},
				}},
				{Name: "P2", Alignment: b, Check: "Dexterity", DC: 12, Modifiers: []Modifier{
					{Layer: LayerAttribute, Target: "Dexterity", Delta: 2},
					{Layer: LayerSkill, Target: "Aim", Delta: 1},
				}},
			},
		}
	}

	// All 4 orthogonal (adjacent) pairs must pass (in both orders).
	validPairs := [][2]Alignment{
		{AlignLaw, AlignGood}, {AlignGood, AlignLaw},
		{AlignLaw, AlignEvil}, {AlignEvil, AlignLaw},
		{AlignChaos, AlignGood}, {AlignGood, AlignChaos},
		{AlignChaos, AlignEvil}, {AlignEvil, AlignChaos},
	}
	for _, pair := range validPairs {
		if issues := CheckCard(makeActICard(pair[0], pair[1])); len(issues) != 0 {
			t.Errorf("expected orthogonal pair %s+%s to pass, got: %v", pair[0], pair[1], issues)
		}
	}

	// Opposite pairs must be rejected.
	oppositePairs := [][2]Alignment{
		{AlignLaw, AlignChaos}, {AlignChaos, AlignLaw},
		{AlignGood, AlignEvil}, {AlignEvil, AlignGood},
	}
	for _, pair := range oppositePairs {
		issues := CheckCard(makeActICard(pair[0], pair[1]))
		if len(issues) != 1 || issues[0].Field != "alignment_pair" || !strings.Contains(issues[0].Message, "opposite") {
			t.Errorf("expected opposite pair %s+%s to fail with alignment_pair, got: %v", pair[0], pair[1], issues)
		}
	}

	// Duplicate alignments must also be rejected.
	for _, a := range []Alignment{AlignLaw, AlignChaos, AlignGood, AlignEvil} {
		issues := CheckCard(makeActICard(a, a))
		if len(issues) != 1 || issues[0].Field != "alignment_pair" || !strings.Contains(issues[0].Message, "duplicate") {
			t.Errorf("expected duplicate pair %s+%s to fail with alignment_pair, got: %v", a, a, issues)
		}
	}
}

func TestCheckCard_BornAnOrcParity(t *testing.T) {
	// Legacy inline parity check: orthogonal Chaos+Evil pair, Peaceful-like -3 vs +4 fails net budget.
	card := HookCard{
		Title:   "Parity Fixture",
		Act:     ActI,
		Subtype: "ORIGIN",
		Paths: []HookPath{
			{
				Name:      "Path A",
				Alignment: AlignLaw,
				Check:     "Strength",
				DC:        12,
				Modifiers: []Modifier{
					{Layer: LayerAttribute, Target: "Strength", Delta: 2},
					{Layer: LayerAttribute, Target: "Endurance", Delta: 2},
					{Layer: LayerAttribute, Target: "Empathy", Delta: -2},
					{Layer: LayerSkill, Target: "Melee", Delta: 1},
				},
			},
			{
				Name:      "Path B",
				Alignment: AlignGood,
				Check:     "Endurance",
				DC:        12,
				Modifiers: []Modifier{
					{Layer: LayerAttribute, Target: "Endurance", Delta: 2},
					{Layer: LayerAttribute, Target: "Empathy", Delta: 2},
					{Layer: LayerAttribute, Target: "Intellect", Delta: -2},
					{Layer: LayerAttribute, Target: "Wits", Delta: -1},
					{Layer: LayerSkill, Target: "Athletics", Delta: 1},
				},
			},
		},
	}

	issues := CheckCard(card)
	if len(issues) != 1 {
		t.Fatalf("expected exactly 1 issue (Path B net +1), got %d: %v", len(issues), issues)
	}
	if issues[0].PathName != "Path B" || issues[0].Field != "attribute" {
		t.Errorf("unexpected issue: %v", issues[0])
	}

	// Dropping -1 Wits fixes parity to Net +2.
	card.Paths[1].Modifiers = []Modifier{
		{Layer: LayerAttribute, Target: "Endurance", Delta: 2},
		{Layer: LayerAttribute, Target: "Empathy", Delta: 2},
		{Layer: LayerAttribute, Target: "Intellect", Delta: -2},
		{Layer: LayerSkill, Target: "Athletics", Delta: 1},
	}
	if fixedIssues := CheckCard(card); len(fixedIssues) != 0 {
		t.Errorf("expected 0 issues after dropping -1 Wits, got: %v", fixedIssues)
	}
}

func TestCheckCard_RejectsSingleStatSpike(t *testing.T) {
	card := HookCard{
		Title: "Spike Test",
		Act:   ActII,
		Paths: []HookPath{
			{
				Name:      "MinMax",
				Alignment: AlignChaos,
				Modifiers: []Modifier{
					{Layer: LayerAttribute, Target: "Dexterity", Delta: 4},
					{Layer: LayerAttribute, Target: "Empathy", Delta: -2},
					{Layer: LayerSkill, Target: "Aim", Delta: 2},
				},
			},
			{
				Name:      "Legal",
				Alignment: AlignGood,
				Modifiers: []Modifier{
					{Layer: LayerAttribute, Target: "Strength", Delta: 2},
					{Layer: LayerSkill, Target: "Melee", Delta: 1},
					{Layer: LayerSkill, Target: "Athletics", Delta: 1},
				},
			},
		},
	}

	issues := CheckCard(card)
	if len(issues) == 0 {
		t.Fatal("expected issues for +4 Dexterity spike, got none")
	}
	foundCap := false
	for _, iss := range issues {
		if strings.Contains(iss.Message, "exceeds per-card single-stat cap") {
			foundCap = true
		}
	}
	if !foundCap {
		t.Errorf("expected single-stat cap issue, got: %v", issues)
	}
}

func TestCheckCard_RejectsActIGateAndIllegalTuple(t *testing.T) {
	card := HookCard{
		Title:       "Gated Origin",
		Act:         ActI,
		Requirement: "Lawful 1+",
		Paths: []HookPath{
			{
				Name:      "Illegal Tuple",
				Alignment: AlignLaw,
				Check:     "Strength",
				DC:        12,
				Modifiers: []Modifier{
					// Net +2, but (1, 1, 1, 1, -2) is NOT in Act I's legal tuple menu.
					{Layer: LayerAttribute, Target: "Strength", Delta: 1},
					{Layer: LayerAttribute, Target: "Dexterity", Delta: 1},
					{Layer: LayerAttribute, Target: "Endurance", Delta: 1},
					{Layer: LayerAttribute, Target: "Intellect", Delta: 1},
					{Layer: LayerAttribute, Target: "Empathy", Delta: -2},
					{Layer: LayerSkill, Target: "Melee", Delta: 1},
				},
			},
			{
				Name:      "Valid Path",
				Alignment: AlignGood,
				Check:     "Charisma",
				DC:        12,
				Modifiers: []Modifier{
					{Layer: LayerAttribute, Target: "Charisma", Delta: 1},
					{Layer: LayerAttribute, Target: "Empathy", Delta: 1},
					{Layer: LayerSkill, Target: "Persuasion", Delta: 1},
				},
			},
		},
	}

	issues := CheckCard(card)
	if len(issues) != 2 {
		t.Fatalf("expected 2 issues (Act I gate + illegal tuple), got %d: %v", len(issues), issues)
	}
}

func TestCheckCard_RejectsLegacyUnknownSkill(t *testing.T) {
	card := HookCard{
		Title: "Legacy Skill Name",
		Act:   ActI,
		Paths: []HookPath{
			{
				Name:      "Uses Archery",
				Alignment: AlignLaw,
				Modifiers: []Modifier{
					{Layer: LayerAttribute, Target: "Dexterity", Delta: 2},
					{Layer: LayerSkill, Target: "Archery", Delta: 1}, // Renamed to Aim
				},
			},
			{
				Name:      "Uses Aim",
				Alignment: AlignGood,
				Modifiers: []Modifier{
					{Layer: LayerAttribute, Target: "Dexterity", Delta: 2},
					{Layer: LayerSkill, Target: "Aim", Delta: 1},
				},
			},
		},
	}

	issues := CheckCard(card)
	if len(issues) == 0 {
		t.Fatal("expected unknown skill error for legacy 'Archery', got none")
	}
}

func TestCheckBuild_BalancedNineCardRunPasses(t *testing.T) {
	picks := []SelectedPick{
		// Act I (3 cards: Status 0, Attr +2, Skill +1)
		{CardTitle: "I-1", Act: ActI, Path: HookPath{Name: "A", Alignment: AlignLaw, Modifiers: []Modifier{
			{Layer: LayerAttribute, Target: "Strength", Delta: 2},
			{Layer: LayerSkill, Target: "Melee", Delta: 1},
		}}},
		{CardTitle: "I-2", Act: ActI, Path: HookPath{Name: "A", Alignment: AlignGood, Modifiers: []Modifier{
			{Layer: LayerAttribute, Target: "Endurance", Delta: 1},
			{Layer: LayerAttribute, Target: "Resolve", Delta: 1},
			{Layer: LayerSkill, Target: "Fortitude", Delta: 1},
		}}},
		{CardTitle: "I-3", Act: ActI, Path: HookPath{Name: "A", Alignment: AlignLaw, Modifiers: []Modifier{
			{Layer: LayerAttribute, Target: "Dexterity", Delta: 2},
			{Layer: LayerAttribute, Target: "Wits", Delta: 1},
			{Layer: LayerAttribute, Target: "Empathy", Delta: -1},
			{Layer: LayerSkill, Target: "Aim", Delta: 1},
		}}},
		// Act II (3 cards: Status 0, Attr +2, Skill +2)
		{CardTitle: "II-1", Act: ActII, Path: HookPath{Name: "B", Alignment: AlignLaw, Modifiers: []Modifier{
			{Layer: LayerStatusPool, Target: "Body", Delta: 1},
			{Layer: LayerStatusPool, Target: "Emotion", Delta: -1},
			{Layer: LayerAttribute, Target: "Strength", Delta: 2},
			{Layer: LayerSkill, Target: "Athletics", Delta: 1},
			{Layer: LayerSkill, Target: "Exertion", Delta: 1},
		}}},
		{CardTitle: "II-2", Act: ActII, Path: HookPath{Name: "B", Alignment: AlignGood, Modifiers: []Modifier{
			{Layer: LayerAttribute, Target: "Intellect", Delta: 1},
			{Layer: LayerAttribute, Target: "Charisma", Delta: 1},
			{Layer: LayerSkill, Target: "Perception", Delta: 1},
			{Layer: LayerSkill, Target: "Insight", Delta: 1},
		}}},
		{CardTitle: "II-3", Act: ActII, Path: HookPath{Name: "B", Alignment: AlignChaos, Modifiers: []Modifier{
			{Layer: LayerAttribute, Target: "Presence", Delta: 2},
			{Layer: LayerAttribute, Target: "Empathy", Delta: 1},
			{Layer: LayerAttribute, Target: "Intellect", Delta: -1},
			{Layer: LayerSkill, Target: "Intimidation", Delta: 2},
		}}},
		// Act III (3 cards: Status +1, Attr +1, Skill +3)
		{CardTitle: "III-1", Act: ActIII, Path: HookPath{Name: "C", Alignment: AlignGood, Modifiers: []Modifier{
			{Layer: LayerStatusPool, Target: "Body", Delta: 1},
			{Layer: LayerAttribute, Target: "Resolve", Delta: 1},
			{Layer: LayerSkill, Target: "Melee", Delta: 2},
			{Layer: LayerSkill, Target: "Leadership", Delta: 1},
		}}},
		{CardTitle: "III-2", Act: ActIII, Path: HookPath{Name: "C", Alignment: AlignLaw, Modifiers: []Modifier{
			{Layer: LayerStatusPool, Target: "Mind", Delta: 1},
			{Layer: LayerAttribute, Target: "Wits", Delta: 1},
			{Layer: LayerSkill, Target: "Deduction", Delta: 1},
			{Layer: LayerSkill, Target: "Composure", Delta: 1},
			{Layer: LayerSkill, Target: "Focus", Delta: 1},
		}}},
		{CardTitle: "III-3", Act: ActIII, Path: HookPath{Name: "C", Alignment: AlignChaos, Modifiers: []Modifier{
			{Layer: LayerStatusPool, Target: "Emotion", Delta: 1},
			{Layer: LayerAttribute, Target: "Dexterity", Delta: 1},
			{Layer: LayerSkill, Target: "Acrobatics", Delta: 2},
			{Layer: LayerSkill, Target: "Streetwise", Delta: 1},
		}}},
	}

	char, issues := CheckBuild(picks)
	if len(issues) != 0 {
		t.Fatalf("expected valid 9-card build with 0 issues, got: %v", issues)
	}
	if char.Attributes["Strength"] != 14 {
		t.Errorf("expected Strength 14, got %d", char.Attributes["Strength"])
	}
	if char.SkillRanks["Melee"] != 3 {
		t.Errorf("expected Melee rank 3, got %d", char.SkillRanks["Melee"])
	}
}

func TestCheckBuild_CatchesGlobalCapExploit(t *testing.T) {
	makePick := func(act Act, title string) SelectedPick {
		switch act {
		case ActI:
			return SelectedPick{CardTitle: title, Act: act, Path: HookPath{Name: "Stack", Alignment: AlignChaos, Modifiers: []Modifier{
				{Layer: LayerAttribute, Target: "Dexterity", Delta: 2},
				{Layer: LayerSkill, Target: "Melee", Delta: 1},
			}}}
		case ActII:
			return SelectedPick{CardTitle: title, Act: act, Path: HookPath{Name: "Stack", Alignment: AlignChaos, Modifiers: []Modifier{
				{Layer: LayerAttribute, Target: "Dexterity", Delta: 2},
				{Layer: LayerSkill, Target: "Melee", Delta: 2},
			}}}
		default:
			return SelectedPick{CardTitle: title, Act: act, Path: HookPath{Name: "Stack", Alignment: AlignChaos, Modifiers: []Modifier{
				{Layer: LayerStatusPool, Target: "Body", Delta: 1},
				{Layer: LayerAttribute, Target: "Dexterity", Delta: 1},
				{Layer: LayerSkill, Target: "Melee", Delta: 2},
				{Layer: LayerSkill, Target: "Aim", Delta: 1},
			}}}
		}
	}

	picks := []SelectedPick{
		makePick(ActI, "I-1"), makePick(ActI, "I-2"), makePick(ActI, "I-3"),
		makePick(ActII, "II-1"), makePick(ActII, "II-2"), makePick(ActII, "II-3"),
		makePick(ActIII, "III-1"), makePick(ActIII, "III-2"), makePick(ActIII, "III-3"),
	}

	char, issues := CheckBuild(picks)
	if char.Attributes["Dexterity"] != 25 {
		t.Fatalf("expected raw Dexterity 25, got %d", char.Attributes["Dexterity"])
	}
	foundAttrCap := false
	foundSkillCap := false
	for _, iss := range issues {
		if iss.Field == "attribute_cap" && strings.Contains(iss.Message, "Dexterity") {
			foundAttrCap = true
		}
		if iss.Field == "skill_cap" && strings.Contains(iss.Message, "Melee") {
			foundSkillCap = true
		}
	}
	if !foundAttrCap || !foundSkillCap {
		t.Errorf("expected both attribute_cap and skill_cap violations, got: %v", issues)
	}
}

func TestCheckCard_RejectsIdenticalPaths(t *testing.T) {
	sameMods := []Modifier{
		{Layer: LayerAttribute, Target: "Strength", Delta: 1},
		{Layer: LayerAttribute, Target: "Endurance", Delta: 1},
		{Layer: LayerSkill, Target: "Melee", Delta: 1},
	}
	card := HookCard{
		Title: "Duplicate Mods Test",
		Act:   ActI,
		Paths: []HookPath{
			{Name: "Path A", Alignment: AlignLaw, Modifiers: sameMods},
			{Name: "Path B", Alignment: AlignGood, Modifiers: []Modifier{
				{Layer: LayerSkill, Target: "Melee", Delta: 1},
				{Layer: LayerAttribute, Target: "Endurance", Delta: 1},
				{Layer: LayerAttribute, Target: "Strength", Delta: 1},
			}},
		},
	}
	issues := CheckCard(card)
	found := false
	for _, iss := range issues {
		if iss.Field == "identical_paths" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected identical_paths error, got issues: %v", issues)
	}
}

func TestCheckCard_CheckAndDCRules(t *testing.T) {
	// Heritage Act I origin cards must NOT have check or DC.
	heritageBad := HookCard{
		Title:   "Heritage Test",
		Act:     ActI,
		Subtype: "ORIGIN",
		Paths: []HookPath{
			{Name: "Human", Alignment: AlignLaw, Check: "Strength", DC: 12, Modifiers: []Modifier{
				{Layer: LayerAttribute, Target: "Strength", Delta: 2},
				{Layer: LayerSkill, Target: "Melee", Delta: 1},
			}},
			{Name: "Wood Elf", Alignment: AlignGood, Modifiers: []Modifier{
				{Layer: LayerAttribute, Target: "Dexterity", Delta: 2},
				{Layer: LayerSkill, Target: "Aim", Delta: 1},
			}},
		},
	}
	issues := CheckCard(heritageBad)
	if len(issues) != 2 {
		t.Fatalf("expected 2 issues for check+dc on heritage origin card, got %d: %v", len(issues), issues)
	}

	// Act II card with out-of-range DC (12 instead of 14..15) must fail.
	act2Bad := HookCard{
		Title: "Act II DC Test",
		Act:   ActII,
		Paths: []HookPath{
			{Name: "A", Alignment: AlignLaw, Check: "Melee", DC: 12, Modifiers: []Modifier{
				{Layer: LayerAttribute, Target: "Strength", Delta: 2},
				{Layer: LayerSkill, Target: "Melee", Delta: 2},
			}},
			{Name: "B", Alignment: AlignGood, Check: "Aim", DC: 14, Modifiers: []Modifier{
				{Layer: LayerAttribute, Target: "Dexterity", Delta: 2},
				{Layer: LayerSkill, Target: "Aim", Delta: 2},
			}},
		},
	}
	issues = CheckCard(act2Bad)
	if len(issues) != 1 || issues[0].Field != "dc" {
		t.Fatalf("expected 1 dc issue for Act II DC 12, got: %v", issues)
	}

	// Act III card with valid check and DC 17 must pass.
	act3Good := HookCard{
		Title:       "Act III DC Test",
		Act:         ActIII,
		Requirement: "Law 2+",
		Paths: []HookPath{
			{Name: "A", Alignment: AlignLaw, Check: "Melee", DC: 17, Modifiers: []Modifier{
				{Layer: LayerStatusPool, Target: "Body", Delta: 1},
				{Layer: LayerAttribute, Target: "Strength", Delta: 1},
				{Layer: LayerSkill, Target: "Melee", Delta: 2},
				{Layer: LayerSkill, Target: "Fortitude", Delta: 1},
			}},
			{Name: "B", Alignment: AlignGood, Check: "Persuasion", DC: 18, Modifiers: []Modifier{
				{Layer: LayerStatusPool, Target: "Emotion", Delta: 1},
				{Layer: LayerAttribute, Target: "Charisma", Delta: 1},
				{Layer: LayerSkill, Target: "Persuasion", Delta: 2},
				{Layer: LayerSkill, Target: "Insight", Delta: 1},
			}},
		},
	}
	if issues := CheckCard(act3Good); len(issues) != 0 {
		t.Fatalf("expected 0 issues for valid Act III card, got: %v", issues)
	}
}
