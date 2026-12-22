package beginnings

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadCardFile_And_Errors(t *testing.T) {
	card, err := LoadCardFile(filepath.Join("cards", "act1-born-orc.json"))
	if err != nil {
		t.Fatalf("LoadCardFile failed: %v", err)
	}
	if card.Title != "Born an Orc" || card.Act != ActI || len(card.Paths) != 2 {
		t.Fatalf("unexpected card loaded: %+v", card)
	}

	// Reject array JSON passed to LoadCardFile.
	if _, err := LoadCardFile(filepath.Join("data", "sample_hooks_draft.json")); err == nil {
		t.Fatal("expected error when loading JSON array via LoadCardFile, got nil")
	}

	// Reject empty file.
	tmp := t.TempDir()
	bad := filepath.Join(tmp, "bad.json")
	if err := os.WriteFile(bad, []byte(""), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadCardFile(bad); err == nil {
		t.Fatal("expected error on empty file, got nil")
	}
}

func TestLoadCardsFromDir_MixedSingleAndArray(t *testing.T) {
	tmp := t.TempDir()
	single := `{"title":"Single","act":1,"paths":[{"name":"A","alignment":"Law","modifiers":[{"layer":"attribute","target":"Strength","delta":2},{"layer":"skill","target":"Melee","delta":1}]},{"name":"B","alignment":"Chaos","modifiers":[{"layer":"attribute","target":"Dexterity","delta":2},{"layer":"skill","target":"Aim","delta":1}]}]}`
	arr := `[{"title":"ArrayCard","act":2,"paths":[{"name":"C","alignment":"Good","modifiers":[{"layer":"attribute","target":"Endurance","delta":2},{"layer":"skill","target":"Fortitude","delta":2}]},{"name":"D","alignment":"Evil","modifiers":[{"layer":"attribute","target":"Presence","delta":2},{"layer":"skill","target":"Intimidation","delta":2}]}]}]`

	if err := os.WriteFile(filepath.Join(tmp, "01_single.json"), []byte(single), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmp, "02_array.json"), []byte(arr), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmp, "ignore.txt"), []byte("not json"), 0o644); err != nil {
		t.Fatal(err)
	}

	cards, err := LoadCardsFromDir(tmp)
	if err != nil {
		t.Fatalf("LoadCardsFromDir failed: %v", err)
	}
	if len(cards) != 2 {
		t.Fatalf("expected 2 cards, got %d", len(cards))
	}
	if cards[0].Title != "Single" || cards[1].Title != "ArrayCard" {
		t.Errorf("unexpected card order/titles: %q, %q", cards[0].Title, cards[1].Title)
	}
}

func TestAnalyzeDeck_StarterCardsDirectoryValid(t *testing.T) {
	cards, err := LoadCardsFromDir("cards")
	if err != nil {
		t.Fatalf("LoadCardsFromDir(cards) failed: %v", err)
	}
	if len(cards) != 4 {
		t.Fatalf("expected 4 starter cards in beginnings/cards, got %d", len(cards))
	}

	report := AnalyzeDeck(cards)
	if report.ActCounts[ActI] != 2 || report.ActCounts[ActII] != 1 || report.ActCounts[ActIII] != 1 {
		t.Errorf("unexpected Act counts: %+v", report.ActCounts)
	}
	if report.AlignmentCounts[AlignLaw] != 2 ||
		report.AlignmentCounts[AlignChaos] != 4 ||
		report.AlignmentCounts[AlignGood] != 1 ||
		report.AlignmentCounts[AlignEvil] != 1 {
		t.Errorf("unexpected Alignment counts: %+v", report.AlignmentCounts)
	}
	if len(report.Issues) != 0 {
		t.Fatalf("expected 0 validation issues across rebalanced starter cards, got %d: %v", len(report.Issues), report.Issues)
	}

	// Status Pools now have coverage from Act II (Body +1 / Emotion -1) and Act III (Body +1 / Mind +1).
	if report.StatusReach["Body"].MaxPossible != 12 || report.StatusReach["Body"].Uncovered {
		t.Errorf("expected Body max 12 and covered, got %+v", report.StatusReach["Body"])
	}
	if report.StatusReach["Mind"].MaxPossible != 11 || report.StatusReach["Mind"].Uncovered {
		t.Errorf("expected Mind max 11 and covered, got %+v", report.StatusReach["Mind"])
	}
	if report.StatusReach["Emotion"].MinPossible != 9 || report.StatusReach["Emotion"].Uncovered {
		t.Errorf("expected Emotion min 9 and covered, got %+v", report.StatusReach["Emotion"])
	}

	// Partial-act warnings are still emitted since deck has 2/1/1 cards (< 3 per Act).
	if len(report.Warnings) < 3 {
		t.Errorf("expected at least 3 partial-act warnings, got %v", report.Warnings)
	}

	out := report.FormatText()
	if !strings.Contains(out, "Validation: OK (0 rule issues across 4 card(s))") {
		t.Errorf("FormatText missing OK validation summary:\n%s", out)
	}
}

func TestAnalyzeDeck_RejectsBrokenInlineDeck(t *testing.T) {
	broken := []HookCard{
		{
			Title: "Broken Act I",
			Act:   ActI,
			Paths: []HookPath{
				{Name: "Bad Attr", Alignment: AlignLaw, Modifiers: []Modifier{
					{Layer: LayerAttribute, Target: "Strength", Delta: 1}, // Net +1, want +2
					{Layer: LayerSkill, Target: "Melee", Delta: 1},
				}},
				{Name: "Bad Skill", Alignment: AlignChaos, Modifiers: []Modifier{
					{Layer: LayerAttribute, Target: "Dexterity", Delta: 2},
					{Layer: LayerSkill, Target: "Archery", Delta: 1}, // Legacy name
				}},
			},
		},
	}

	report := AnalyzeDeck(broken)
	if len(report.Issues) != 3 {
		t.Fatalf("expected 3 issues (attr net +1, unknown Archery, skill net 0), got %d: %v", len(report.Issues), report.Issues)
	}
}

func TestAnalyzeDeck_NineCardCapAndFloorDetection(t *testing.T) {
	var cards []HookCard
	for i := 0; i < 3; i++ {
		cards = append(cards, HookCard{
			Title: "ActI Card",
			Act:   ActI,
			Paths: []HookPath{
				{Name: "Strong", Alignment: AlignLaw, Modifiers: []Modifier{
					{Layer: LayerStatusPool, Target: "Body", Delta: 2},
					{Layer: LayerStatusPool, Target: "Mind", Delta: -2},
					{Layer: LayerAttribute, Target: "Strength", Delta: 2},
					{Layer: LayerAttribute, Target: "Dexterity", Delta: 2},
					{Layer: LayerAttribute, Target: "Empathy", Delta: -2},
					{Layer: LayerSkill, Target: "Melee", Delta: 1},
				}},
				{Name: "Safe", Alignment: AlignGood, Modifiers: []Modifier{
					{Layer: LayerAttribute, Target: "Charisma", Delta: 2},
					{Layer: LayerSkill, Target: "Persuasion", Delta: 1},
				}},
			},
		})
		cards = append(cards, HookCard{
			Title: "ActII Card",
			Act:   ActII,
			Paths: []HookPath{
				{Name: "Strong", Alignment: AlignChaos, Modifiers: []Modifier{
					{Layer: LayerStatusPool, Target: "Body", Delta: 2},
					{Layer: LayerStatusPool, Target: "Mind", Delta: -2},
					{Layer: LayerAttribute, Target: "Strength", Delta: 2},
					{Layer: LayerAttribute, Target: "Dexterity", Delta: 2},
					{Layer: LayerAttribute, Target: "Empathy", Delta: -2},
					{Layer: LayerSkill, Target: "Melee", Delta: 2},
				}},
				{Name: "Safe", Alignment: AlignGood, Modifiers: []Modifier{
					{Layer: LayerAttribute, Target: "Charisma", Delta: 2},
					{Layer: LayerSkill, Target: "Persuasion", Delta: 2},
				}},
			},
		})
		cards = append(cards, HookCard{
			Title: "ActIII Card",
			Act:   ActIII,
			Paths: []HookPath{
				{Name: "Strong", Alignment: AlignEvil, Modifiers: []Modifier{
					{Layer: LayerStatusPool, Target: "Body", Delta: 2},
					{Layer: LayerStatusPool, Target: "Mind", Delta: -1},
					{Layer: LayerAttribute, Target: "Strength", Delta: 2},
					{Layer: LayerAttribute, Target: "Dexterity", Delta: 1},
					{Layer: LayerAttribute, Target: "Empathy", Delta: -2},
					{Layer: LayerSkill, Target: "Melee", Delta: 2},
					{Layer: LayerSkill, Target: "Athletics", Delta: 1},
				}},
				{Name: "Safe", Alignment: AlignLaw, Modifiers: []Modifier{
					{Layer: LayerStatusPool, Target: "Emotion", Delta: 1},
					{Layer: LayerAttribute, Target: "Charisma", Delta: 1},
					{Layer: LayerSkill, Target: "Persuasion", Delta: 2},
					{Layer: LayerSkill, Target: "Leadership", Delta: 1},
				}},
			},
		})
	}

	report := AnalyzeDeck(cards)
	if len(report.Issues) != 0 {
		t.Fatalf("expected 0 per-card rule issues, got %v", report.Issues)
	}

	if got := report.AttributeReach["Strength"]; got.MaxPossible != 28 || !got.ExceedsCeil {
		t.Errorf("expected Strength max 28 ExceedsCeil=true, got %+v", got)
	}
	if got := report.AttributeReach["Empathy"]; got.MinPossible != -8 || !got.ExceedsFloor {
		t.Errorf("expected Empathy min -8 ExceedsFloor=true, got %+v", got)
	}
	if got := report.SkillReach["Melee"]; got.MaxPossible != 15 || !got.ExceedsCeil {
		t.Errorf("expected Melee max 15 ExceedsCeil=true, got %+v", got)
	}
	if got := report.StatusReach["Body"]; got.MaxPossible != 28 || !got.ExceedsCeil {
		t.Errorf("expected Body max 28 ExceedsCeil=true, got %+v", got)
	}
	if got := report.StatusReach["Mind"]; got.MinPossible != -5 || !got.ExceedsFloor {
		t.Errorf("expected Mind min -5 ExceedsFloor=true, got %+v", got)
	}
}

func TestAnalyzeDeck_TopThreeDistinctCardsSelection(t *testing.T) {
	makeCard := func(title string, strDelta int) HookCard {
		mods := []Modifier{{Layer: LayerSkill, Target: "Melee", Delta: 1}}
		switch strDelta {
		case 2:
			mods = append(mods, Modifier{Layer: LayerAttribute, Target: "Strength", Delta: 2})
		case 1:
			mods = append(mods,
				Modifier{Layer: LayerAttribute, Target: "Strength", Delta: 1},
				Modifier{Layer: LayerAttribute, Target: "Endurance", Delta: 1},
			)
		default:
			mods = append(mods, Modifier{Layer: LayerAttribute, Target: "Endurance", Delta: 2})
		}
		return HookCard{
			Title: title,
			Act:   ActI,
			Paths: []HookPath{
				{Name: "A", Alignment: AlignLaw, Modifiers: mods},
				{Name: "B", Alignment: AlignChaos, Modifiers: []Modifier{
					{Layer: LayerAttribute, Target: "Dexterity", Delta: 2},
					{Layer: LayerSkill, Target: "Aim", Delta: 1},
				}},
			},
		}
	}

	cards := []HookCard{
		makeCard("C1", 2),
		makeCard("C2", 1),
		makeCard("C3", 2),
		makeCard("C4", 0),
	}

	report := AnalyzeDeck(cards)
	if len(report.Issues) != 0 {
		t.Fatalf("unexpected issues: %v", report.Issues)
	}
	if got := report.AttributeReach["Strength"].MaxPossible; got != 15 {
		t.Errorf("expected Strength top-3 max 15 (10 + 2 + 2 + 1), got %d", got)
	}
}
