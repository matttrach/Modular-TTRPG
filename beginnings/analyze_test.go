package beginnings

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadCardFile_And_Errors(t *testing.T) {
	card, err := LoadCardFile(filepath.Join("cards", "act1-child-of-a-river-town.json"))
	if err != nil {
		t.Fatalf("LoadCardFile failed: %v", err)
	}
	if card.Title != "Child of a River Town" || card.Act != ActI || len(card.Paths) != 2 {
		t.Fatalf("unexpected card loaded: %+v", card)
	}

	tmp := t.TempDir()
	// Reject array JSON passed to LoadCardFile.
	arrFile := filepath.Join(tmp, "array.json")
	if err := os.WriteFile(arrFile, []byte(`[]`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadCardFile(arrFile); err == nil {
		t.Fatal("expected error when loading JSON array via LoadCardFile, got nil")
	}

	// Reject empty file.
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
	single := `{"title":"Single","act":1,"paths":[{"name":"A","alignment":"Law","modifiers":[{"layer":"attribute","target":"Strength","delta":2},{"layer":"skill","target":"Melee","delta":1}]},{"name":"B","alignment":"Good","modifiers":[{"layer":"attribute","target":"Dexterity","delta":2},{"layer":"skill","target":"Aim","delta":1}]}]}`
	arr := `[{"title":"ArrayCard","act":2,"paths":[{"name":"C","alignment":"Chaos","modifiers":[{"layer":"attribute","target":"Endurance","delta":2},{"layer":"skill","target":"Fortitude","delta":2}]},{"name":"D","alignment":"Evil","modifiers":[{"layer":"attribute","target":"Presence","delta":2},{"layer":"skill","target":"Intimidation","delta":2}]}]}]`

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

func TestAnalyzeDeck_CardsValidAndBalanced(t *testing.T) {
	cards, err := LoadCardsFromDir("cards")
	if err != nil {
		t.Fatalf("LoadCardsFromDir(cards) failed: %v", err)
	}
	if len(cards) != 108 {
		t.Fatalf("expected 108 cards in beginnings/cards (36 Act I + 36 Act II + 36 Act III), got %d", len(cards))
	}

	report := AnalyzeDeck(cards)
	if report.ActCounts[ActI] != 36 || report.ActCounts[ActII] != 36 || report.ActCounts[ActIII] != 36 {
		t.Errorf("unexpected Act counts: %+v", report.ActCounts)
	}
	// Exact 54/54/54/54 balance across Law, Chaos, Good, Evil.
	for _, align := range []Alignment{AlignLaw, AlignChaos, AlignGood, AlignEvil} {
		if report.AlignmentCounts[align] != 54 {
			t.Errorf("expected %s count 54, got %d", align, report.AlignmentCounts[align])
		}
	}
	if len(report.Issues) != 0 {
		t.Fatalf("expected 0 validation issues across 108 cards, got %d: %v", len(report.Issues), report.Issues)
	}

	// All 3 Status Pools, all 9 Attributes, and all 18 Skills should be covered.
	for _, pool := range ValidStatusPools {
		if report.StatusReach[pool].Uncovered {
			t.Errorf("expected Status Pool %s to be covered", pool)
		}
	}
	for _, attr := range ValidAttributes {
		if report.AttributeReach[attr].Uncovered {
			t.Errorf("expected Attribute %s to be covered", attr)
		}
	}
	for _, skill := range ValidSkills {
		if report.SkillReach[skill].Uncovered {
			t.Errorf("expected Skill %s to be covered", skill)
		}
	}

	out := report.FormatText()
	if !strings.Contains(out, "Validation: OK (0 errors across 108 card(s))") {
		t.Errorf("FormatText missing OK validation summary:\n%s", out)
	}
}

func TestAnalyzeDeck_RejectsBrokenInlineDeck(t *testing.T) {
	broken := []HookCard{
		{
			Title: "Broken Act I",
			Act:   ActI,
			Paths: []HookPath{
				{Name: "Bad Attr", Alignment: AlignLaw, Check: "Strength", DC: 12, Modifiers: []Modifier{
					{Layer: LayerAttribute, Target: "Strength", Delta: 1}, // Net +1, want +2
					{Layer: LayerSkill, Target: "Melee", Delta: 1},
				}},
				{Name: "Bad Skill & Opposite", Alignment: AlignChaos, Check: "Dexterity", DC: 12, Modifiers: []Modifier{
					{Layer: LayerAttribute, Target: "Dexterity", Delta: 2},
					{Layer: LayerSkill, Target: "Archery", Delta: 1}, // Legacy name
				}},
			},
		},
	}

	report := AnalyzeDeck(broken)
	// Expected: opposite alignment pair, attr net +1, unknown Archery, skill net 0,
	// plus 3 strict act_count errors (Act I has 1 < 3, Act II has 0 < 3, Act III has 0 < 3).
	if len(report.Issues) != 7 {
		t.Fatalf("expected 7 strict errors, got %d: %v", len(report.Issues), report.Issues)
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
	if len(report.Issues) == 0 {
		t.Fatal("expected strict deck-wide cap/floor errors in report.Issues, got none")
	}
	if out := report.FormatText(); !strings.Contains(out, "Validation: FAILED (") {
		t.Errorf("expected FormatText to report FAILED, got:\n%s", out)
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
				{Name: "A", Alignment: AlignLaw, Check: "Melee", DC: 12, Modifiers: mods},
				{Name: "B", Alignment: AlignGood, Check: "Aim", DC: 12, Modifiers: []Modifier{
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
	for _, iss := range report.Issues {
		if iss.Field != "act_count" {
			t.Fatalf("unexpected non-act_count issue: %v", iss)
		}
	}
	if got := report.AttributeReach["Strength"].MaxPossible; got != 15 {
		t.Errorf("expected Strength top-3 max 15 (10 + 2 + 2 + 1), got %d", got)
	}
}

func TestAnalyzeDeck_RejectsDuplicateTitles(t *testing.T) {
	makeCard := func(title string) HookCard {
		return HookCard{
			Title: title,
			Act:   ActI,
			Paths: []HookPath{
				{Name: "A", Alignment: AlignLaw, Modifiers: []Modifier{
					{Layer: LayerAttribute, Target: "Strength", Delta: 2},
					{Layer: LayerSkill, Target: "Melee", Delta: 1},
				}},
				{Name: "B", Alignment: AlignGood, Check: "Aim", DC: 12, Modifiers: []Modifier{
					{Layer: LayerAttribute, Target: "Dexterity", Delta: 2},
					{Layer: LayerSkill, Target: "Aim", Delta: 1},
				}},
			},
		}
	}

	report := AnalyzeDeck([]HookCard{
		makeCard("Twin Title"),
		makeCard("twin title"),
		makeCard("Unique Title"),
	})
	found := false
	for _, iss := range report.Issues {
		if iss.Field == "duplicate_title" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected duplicate_title hard error, got: %v", report.Issues)
	}
}
