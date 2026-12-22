package beginnings

import (
	"strings"
	"testing"
)

func TestExpectedNineCardTotals(t *testing.T) {
	status, attr, skill := ExpectedNineCardTotals()
	// Act I (0, +2, +1) × 3 + Act II (0, +2, +2) × 3 + Act III (+1, +1, +3) × 3
	if status != 3 {
		t.Errorf("expected StatusMax net +3 (note source summary typo wrote +1), got %+d", status)
	}
	if attr != 15 {
		t.Errorf("expected Attribute net +15, got %+d", attr)
	}
	if skill != 18 {
		t.Errorf("expected SkillRank net +18, got %+d", skill)
	}
}

func TestCheckCard_BornAnOrcParity(t *testing.T) {
	// Notebook draft card: Warlike Clan fits Act I budget; Peaceful Clan has -3 vs +4 (Net +1).
	orc := HookCard{
		Title:   "Born an Orc",
		Act:     ActI,
		Subtype: "ORIGIN",
		Paths: []HookPath{
			{
				Name:      "Warlike Clan",
				Alignment: AlignChaos,
				Modifiers: []Modifier{
					{Layer: LayerAttribute, Target: "Strength", Delta: 2, Reason: "Always training"},
					{Layer: LayerAttribute, Target: "Endurance", Delta: 2, Reason: "Larger body"},
					{Layer: LayerAttribute, Target: "Empathy", Delta: -2, Reason: "Xenophobic"},
					{Layer: LayerSkill, Target: "Melee", Delta: 1, Reason: "Always ready to fight"},
				},
				CharacterHook: "Grew up in a harsh society, maybe ashamed of upbringing.",
			},
			{
				Name:      "Peaceful Clan",
				Alignment: AlignGood,
				Modifiers: []Modifier{
					{Layer: LayerAttribute, Target: "Endurance", Delta: 2, Reason: "Larger body"},
					{Layer: LayerAttribute, Target: "Empathy", Delta: 2, Reason: "Community focus"},
					{Layer: LayerAttribute, Target: "Intellect", Delta: -2, Reason: "Poor education"},
					{Layer: LayerAttribute, Target: "Wits", Delta: -1, Reason: "Slow deliberate lifestyle"},
					{Layer: LayerSkill, Target: "Athletics", Delta: 1, Reason: "Hard work is venerated"},
				},
				CharacterHook: "Fast-paced city life feels overwhelming.",
			},
		},
	}

	issues := CheckCard(orc)
	if len(issues) != 1 {
		t.Fatalf("expected exactly 1 issue (Peaceful Clan net +1), got %d: %v", len(issues), issues)
	}
	if issues[0].PathName != "Peaceful Clan" || issues[0].Field != "attribute" {
		t.Errorf("unexpected issue: %v", issues[0])
	}

	// Dropping -1 Wits (moving it to GM Hook notes as discussed in the notebook) fixes parity.
	orcFixed := orc
	orcFixed.Paths = []HookPath{
		orc.Paths[0],
		{
			Name:      "Peaceful Clan",
			Alignment: AlignGood,
			Modifiers: []Modifier{
				{Layer: LayerAttribute, Target: "Endurance", Delta: 2, Reason: "Larger body"},
				{Layer: LayerAttribute, Target: "Empathy", Delta: 2, Reason: "Community focus"},
				{Layer: LayerAttribute, Target: "Intellect", Delta: -2, Reason: "Poor education"},
				{Layer: LayerSkill, Target: "Athletics", Delta: 1, Reason: "Hard work is venerated"},
			},
		},
	}

	if fixedIssues := CheckCard(orcFixed); len(fixedIssues) != 0 {
		t.Errorf("expected 0 issues after dropping -1 Wits, got: %v", fixedIssues)
	}
}

func TestCheckCard_RejectsSingleStatSpike(t *testing.T) {
	// Early draft allowed +4/-2 in Act II; finalized rules cap any single stat at ±2.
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
				Alignment: AlignLaw,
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
				Alignment: AlignChaos,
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
			{Layer: LayerAttribute, Target: "Deception" /* intentionally attr below */, Delta: 0},
		}}},
	}
	// Replace I-3 cleanly with valid Attributes.
	picks[2] = SelectedPick{CardTitle: "I-3", Act: ActI, Path: HookPath{Name: "A", Alignment: AlignLaw, Modifiers: []Modifier{
		{Layer: LayerAttribute, Target: "Dexterity", Delta: 2},
		{Layer: LayerAttribute, Target: "Wits", Delta: 1},
		{Layer: LayerAttribute, Target: "Empathy", Delta: -1},
		{Layer: LayerSkill, Target: "Aim", Delta: 1},
	}}}

	// Act II (3 cards: Status 0, Attr +2, Skill +2)
	picks = append(picks,
		SelectedPick{CardTitle: "II-1", Act: ActII, Path: HookPath{Name: "B", Alignment: AlignLaw, Modifiers: []Modifier{
			{Layer: LayerStatusPool, Target: "Body", Delta: 1},
			{Layer: LayerStatusPool, Target: "Emotion", Delta: -1},
			{Layer: LayerAttribute, Target: "Strength", Delta: 2},
			{Layer: LayerSkill, Target: "Athletics", Delta: 1},
			{Layer: LayerSkill, Target: "Exertion", Delta: 1},
		}}},
		SelectedPick{CardTitle: "II-2", Act: ActII, Path: HookPath{Name: "B", Alignment: AlignGood, Modifiers: []Modifier{
			{Layer: LayerAttribute, Target: "Intellect", Delta: 1},
			{Layer: LayerAttribute, Target: "Charisma", Delta: 1},
			{Layer: LayerSkill, Target: "Perception", Delta: 1},
			{Layer: LayerSkill, Target: "Insight", Delta: 1},
		}}},
		SelectedPick{CardTitle: "II-3", Act: ActII, Path: HookPath{Name: "B", Alignment: AlignChaos, Modifiers: []Modifier{
			{Layer: LayerAttribute, Target: "Presence", Delta: 2},
			{Layer: LayerAttribute, Target: "Empathy", Delta: 1},
			{Layer: LayerAttribute, Target: "Intellect", Delta: -1},
			{Layer: LayerSkill, Target: "Intimidation", Delta: 2},
		}}},
	)

	// Act III (3 cards: Status +1, Attr +1, Skill +3)
	picks = append(picks,
		SelectedPick{CardTitle: "III-1", Act: ActIII, Path: HookPath{Name: "C", Alignment: AlignGood, Modifiers: []Modifier{
			{Layer: LayerStatusPool, Target: "Body", Delta: 1},
			{Layer: LayerAttribute, Target: "Resolve", Delta: 1},
			{Layer: LayerSkill, Target: "Melee", Delta: 2},
			{Layer: LayerSkill, Target: "Leadership", Delta: 1},
		}}},
		SelectedPick{CardTitle: "III-2", Act: ActIII, Path: HookPath{Name: "C", Alignment: AlignLaw, Modifiers: []Modifier{
			{Layer: LayerStatusPool, Target: "Mind", Delta: 1},
			{Layer: LayerAttribute, Target: "Wits", Delta: 1},
			{Layer: LayerSkill, Target: "Deduction", Delta: 1},
			{Layer: LayerSkill, Target: "Composure", Delta: 1},
			{Layer: LayerSkill, Target: "Focus", Delta: 1},
		}}},
		SelectedPick{CardTitle: "III-3", Act: ActIII, Path: HookPath{Name: "C", Alignment: AlignChaos, Modifiers: []Modifier{
			{Layer: LayerStatusPool, Target: "Emotion", Delta: 1},
			{Layer: LayerAttribute, Target: "Dexterity", Delta: 1},
			{Layer: LayerSkill, Target: "Acrobatics", Delta: 2},
			{Layer: LayerSkill, Target: "Streetwise", Delta: 1},
		}}},
	)

	char, issues := CheckBuild(picks)
	if len(issues) != 0 {
		t.Fatalf("expected valid 9-card build with 0 issues, got: %v", issues)
	}
	if char.Attributes["Strength"] != 14 {
		t.Errorf("expected Strength 14, got %d", char.Attributes["Strength"])
	}
	if char.SkillRanks["Melee"] != 3 {
		t.Errorf("expected Melee rank 3 (at cap), got %d", char.SkillRanks["Melee"])
	}
}

func TestCheckBuild_CatchesGlobalCapExploit(t *testing.T) {
	// Deliberately stack +Dexterity on every card (10 + 15 = 25 > 18 cap) and +Melee (> 3 cap).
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
