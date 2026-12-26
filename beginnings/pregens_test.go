package beginnings

import (
	"bytes"
	"strings"
	"testing"
)

func TestBuiltInPreGens_ValidAndWithinCaps(t *testing.T) {
	cards, err := LoadCardsFromDir("cards")
	if err != nil {
		t.Fatalf("LoadCardsFromDir(cards) failed: %v", err)
	}
	pregens, err := BuildAllPreGens(cards)
	if err != nil {
		t.Fatalf("BuildAllPreGens failed: %v", err)
	}
	if len(pregens) != 6 {
		t.Fatalf("expected 6 pre-gen characters, got %d", len(pregens))
	}

	for _, pg := range pregens {
		if len(pg.Hooks) != 9 {
			t.Errorf("%s: expected 9 hooks, got %d", pg.Name, len(pg.Hooks))
		}
		for _, pool := range ValidStatusPools {
			v := pg.PoolMap[pool]
			if v < MinStatusPool || v > MaxStatusPool {
				t.Errorf("%s: status pool %s=%d outside %d..%d", pg.Name, pool, v, MinStatusPool, MaxStatusPool)
			}
		}
		for _, attr := range ValidAttributes {
			v := pg.AttrMap[attr]
			if v < MinAttribute || v > MaxAttribute {
				t.Errorf("%s: attribute %s=%d outside %d..%d", pg.Name, attr, v, MinAttribute, MaxAttribute)
			}
		}
		for _, sk := range ValidSkills {
			v := pg.SkillMap[sk]
			if v < MinSkillRank || v > MaxSkillRank {
				t.Errorf("%s: skill %s=%d outside %d..%d", pg.Name, sk, v, MinSkillRank, MaxSkillRank)
			}
		}
		alignSum := 0
		for _, c := range pg.AlignMap {
			alignSum += c
		}
		if alignSum != 9 {
			t.Errorf("%s: alignment tally sum=%d, want 9", pg.Name, alignSum)
		}
	}
}

func TestRenderPreGensHTML_DeterministicAndThreePages(t *testing.T) {
	cards, err := LoadCardsFromDir("cards")
	if err != nil {
		t.Fatalf("LoadCardsFromDir(cards) failed: %v", err)
	}
	pregens, err := BuildAllPreGens(cards)
	if err != nil {
		t.Fatalf("BuildAllPreGens failed: %v", err)
	}
	var b1, b2 bytes.Buffer
	if err := RenderPreGensHTML(&b1, pregens); err != nil {
		t.Fatalf("RenderPreGensHTML run1 failed: %v", err)
	}
	if err := RenderPreGensHTML(&b2, pregens); err != nil {
		t.Fatalf("RenderPreGensHTML run2 failed: %v", err)
	}
	if !bytes.Equal(b1.Bytes(), b2.Bytes()) {
		t.Fatalf("RenderPreGensHTML is not byte-for-byte deterministic")
	}
	out := b1.String()
	if got := strings.Count(out, `<section class="sheet`); got != 3 {
		t.Errorf("expected 3 US Letter pages, got %d", got)
	}
	for _, needle := range []string{
		"The Sworn Knight",
		"The Street-Smart Rogue",
		"The Bookish Arcanist",
		"The Woods-Wise Ranger",
		"The Charming Troubadour",
		"The Hard-Bitten Sellsword",
	} {
		if !strings.Contains(out, needle) {
			t.Errorf("pregens HTML missing %q", needle)
		}
	}
}

func TestBookletPreGens_TwelveNonEvilWithinCaps(t *testing.T) {
	cards, err := LoadCardsFromDir("cards")
	if err != nil {
		t.Fatalf("LoadCardsFromDir(cards) failed: %v", err)
	}
	pregens, err := BuildBookletPreGens(cards)
	if err != nil {
		t.Fatalf("BuildBookletPreGens failed: %v", err)
	}
	if len(pregens) != 12 {
		t.Fatalf("expected 12 booklet pre-gen characters, got %d", len(pregens))
	}

	seenArch := make(map[string]bool)
	for _, pg := range pregens {
		seenArch[pg.Archetype] = true
		if len(pg.Hooks) != 9 {
			t.Errorf("%s: expected 9 hooks, got %d", pg.Name, len(pg.Hooks))
		}
		if strings.Contains(pg.AlignSummary, "Evil") {
			t.Errorf("%s: booklet build must not be Evil-aligned, got %q", pg.Name, pg.AlignSummary)
		}
		for _, pool := range ValidStatusPools {
			v := pg.PoolMap[pool]
			if v < MinStatusPool || v > MaxStatusPool {
				t.Errorf("%s: status pool %s=%d outside %d..%d", pg.Name, pool, v, MinStatusPool, MaxStatusPool)
			}
		}
		for _, attr := range ValidAttributes {
			v := pg.AttrMap[attr]
			if v < MinAttribute || v > MaxAttribute {
				t.Errorf("%s: attribute %s=%d outside %d..%d", pg.Name, attr, v, MinAttribute, MaxAttribute)
			}
		}
		for _, sk := range ValidSkills {
			v := pg.SkillMap[sk]
			if v < MinSkillRank || v > MaxSkillRank {
				t.Errorf("%s: skill %s=%d outside %d..%d", pg.Name, sk, v, MinSkillRank, MaxSkillRank)
			}
		}
		alignSum := 0
		for _, c := range pg.AlignMap {
			alignSum += c
		}
		if alignSum != 9 {
			t.Errorf("%s: alignment tally sum=%d, want 9", pg.Name, alignSum)
		}
	}

	for _, want := range []string{
		"The Sworn Knight",
		"The Bookish Arcanist",
		"The Woods-Wise Ranger",
		"The Charming Troubadour",
		"The Iron Bulwark",
		"The Oathbound Paladin",
		"The Storm-Born Sorcerer",
		"The Wildwarden Druid",
		"The Wayfarer Monk",
		"The Silver-Tongued Duelist",
		"The Hearthside Cleric",
		"The Clockwork Artificer",
	} {
		if !seenArch[want] {
			t.Errorf("booklet pre-gens missing archetype %q", want)
		}
	}
}
