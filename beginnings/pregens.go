package beginnings

import (
	"fmt"
	"html/template"
	"io"
	"sort"
	"strings"
)

// PreGenPick identifies one card and path index chosen during a 9-card
// Beginnings run.
type PreGenPick struct {
	CardID    string
	PathIndex int
}

// PreGenSpec defines a ready-to-play example character derived strictly from a
// real 9-card Beginnings run in beginnings/cards/.
type PreGenSpec struct {
	Archetype string
	Name      string
	Concept   string
	Picks     []PreGenPick
}

// PreGenHookRecord records one chosen card & path for display on the pre-gen sheet.
type PreGenHookRecord struct {
	ActLabel  string
	CardTitle string
	PathName  string
	Alignment string
}

// PreGenStat represents a single named stat and its computed final value.
type PreGenStat struct {
	Label string
	Value int
}

// PreGenCharacter is a mathematically verified example character computed from
// real HookCard JSON data.
type PreGenCharacter struct {
	Archetype      string
	Name           string
	Heritage       string
	Concept        string
	AlignTallyLine string
	AlignSummary   string
	Pools          []PreGenStat
	PhysAttrs      []PreGenStat
	MentAttrs      []PreGenStat
	EmotAttrs      []PreGenStat
	Skills         []PreGenStat
	Hooks          []PreGenHookRecord

	// Raw maps for programmatic validation in tests.
	PoolMap  map[string]int
	AttrMap  map[string]int
	SkillMap map[string]int
	AlignMap map[Alignment]int
}

// BuiltInPreGens returns the 6 classic, tropey example characters backed by
// real 9-card runs in beginnings/cards/.
func BuiltInPreGens() []PreGenSpec {
	return []PreGenSpec{
		{
			Archetype: "The Sworn Knight",
			Name:      "Sir Aldric Vance",
			Concept:   "A river-town youth who forged strict discipline to hold the pass and shield the helpless.",
			Picks: []PreGenPick{
				{"act1-child-of-a-river-town", 0},
				{"act1-following-the-caravan-track", 0},
				{"act1-growing-up-unwatched", 0},
				{"act2-a-halt-at-the-narrow-pass", 0},
				{"act2-a-challenge-too-big", 0},
				{"act2-a-trial-with-a-tough-crew", 1},
				{"act3-a-vigil-before-dawn", 0},
				{"act3-at-the-final-bell", 0},
				{"act3-when-the-ward-faltered", 1},
			},
		},
		{
			Archetype: "The Street-Smart Rogue",
			Name:      "Pip Nimblefoot",
			Concept:   "A quick-fingered scoundrel who laughs off curfews, runs the rooftops, and never folds a wager.",
			Picks: []PreGenPick{
				{"act1-child-of-a-tinkers-burrow", 1},
				{"act1-taken-in-by-strangers", 0},
				{"act1-summoned-to-the-parlor", 0},
				{"act2-a-reckless-wager", 0},
				{"act2-trading-without-a-stamp", 0},
				{"act2-caught-after-curfew", 0},
				{"act3-one-last-contest", 0},
				{"act3-a-name-in-the-crowd", 0},
				{"act3-before-the-last-light", 0},
			},
		},
		{
			Archetype: "The Bookish Arcanist",
			Name:      "Lyra Starwell",
			Concept:   "A meticulous scholar who copies every seal, records every detail, and never trusts an untested rune.",
			Picks: []PreGenPick{
				{"act1-child-of-the-quiet-canopy", 0},
				{"act1-under-an-elders-roof", 0},
				{"act1-counting-coins-at-dusk", 0},
				{"act2-a-door-marked-off-limits", 0},
				{"act2-a-place-by-the-master", 0},
				{"act2-left-unattended-in-the-dust", 0},
				{"act3-access-to-the-reading-room", 0},
				{"act3-an-old-memory-returns", 0},
				{"act3-a-finding-nobody-expected", 0},
			},
		},
		{
			Archetype: "The Woods-Wise Ranger",
			Name:      "Sylva Greenbough",
			Concept:   "An eclipse-born trailblazer who watches over lost travelers and slips away before anyone says thanks.",
			Picks: []PreGenPick{
				{"act1-born-under-the-harvest-eclipse", 0},
				{"act1-a-full-table-every-evening", 1},
				{"act1-a-quiet-childhood-corner", 1},
				{"act2-left-unattended-in-the-dust", 1},
				{"act2-caught-after-curfew", 1},
				{"act2-a-simple-delivery", 0},
				{"act3-when-the-ward-faltered", 0},
				{"act3-a-vote-in-the-hall", 0},
				{"act3-a-name-in-the-crowd", 0},
			},
		},
		{
			Archetype: "The Charming Troubadour",
			Name:      "Julian Fairweather",
			Concept:   "A warm-voiced wanderer who turns rivals into allies and champions whoever got left behind.",
			Picks: []PreGenPick{
				{"act1-born-on-the-border-road", 1},
				{"act1-sleeping-under-canvas", 1},
				{"act1-taught-at-the-hearthside", 1},
				{"act2-before-the-market-clerk", 1},
				{"act2-an-unclaimed-bundle", 0},
				{"act2-beyond-the-locked-gate", 0},
				{"act3-the-night-before-the-truce", 0},
				{"act3-a-petition-ignored", 0},
				{"act3-entrusted-with-a-ledger", 1},
			},
		},
		{
			Archetype: "The Hard-Bitten Sellsword",
			Name:      "Korgath Ironscar",
			Concept:   "A winter-born mercenary who trusts only steel, endurance, and the weight of a sworn contract.",
			Picks: []PreGenPick{
				{"act1-born-on-the-darkest-day", 1},
				{"act1-following-the-caravan-track", 1},
				{"act1-hauling-at-the-docks", 1},
				{"act2-a-challenge-too-big", 1},
				{"act2-tested-by-the-veterans", 1},
				{"act2-footsteps-beyond-the-bell", 1},
				{"act3-a-presence-in-the-hollow", 1},
				{"act3-the-closed-gatehouse", 1},
				{"act3-a-vigil-before-dawn", 0},
			},
		},
	}
}

func summarizeAlignment(counts map[Alignment]int) (tallyLine, summary string) {
	var parts []string
	for _, a := range []Alignment{AlignLaw, AlignChaos, AlignGood, AlignEvil} {
		if counts[a] > 0 {
			parts = append(parts, fmt.Sprintf("%s %d", a, counts[a]))
		}
	}
	tallyLine = strings.Join(parts, " · ")

	lc := "Neutral"
	if counts[AlignLaw] > counts[AlignChaos] {
		lc = "Lawful"
	} else if counts[AlignChaos] > counts[AlignLaw] {
		lc = "Chaotic"
	}
	ge := "Neutral"
	if counts[AlignGood] > counts[AlignEvil] {
		ge = "Good"
	} else if counts[AlignEvil] > counts[AlignGood] {
		ge = "Evil"
	}

	switch {
	case lc == "Neutral" && ge == "Neutral":
		summary = "True Neutral"
	case lc == "Neutral":
		summary = ge
	case ge == "Neutral":
		summary = lc
	default:
		summary = lc + " " + ge
	}
	return tallyLine, summary
}

// BuildPreGen computes final stats, alignment tally, and hook trail from real cards.
func BuildPreGen(spec PreGenSpec, byID map[string]HookCard) (PreGenCharacter, error) {
	if len(spec.Picks) != 9 {
		return PreGenCharacter{}, fmt.Errorf("%s: expected 9 picks, got %d", spec.Name, len(spec.Picks))
	}

	pools := map[string]int{"Body": 10, "Mind": 10, "Emotion": 10}
	attrs := map[string]int{
		"Strength": 10, "Dexterity": 10, "Endurance": 10,
		"Intellect": 10, "Wits": 10, "Resolve": 10,
		"Charisma": 10, "Empathy": 10, "Presence": 10,
	}
	skills := make(map[string]int)
	aligns := map[Alignment]int{}

	seen := make(map[string]bool)
	actCounts := map[Act]int{}
	var hooks []PreGenHookRecord
	heritage := ""

	for i, pick := range spec.Picks {
		card, ok := byID[pick.CardID]
		if !ok {
			return PreGenCharacter{}, fmt.Errorf("%s: card %q not found", spec.Name, pick.CardID)
		}
		if seen[card.ID] {
			return PreGenCharacter{}, fmt.Errorf("%s: duplicate card %q", spec.Name, card.ID)
		}
		seen[card.ID] = true
		if pick.PathIndex < 0 || pick.PathIndex >= len(card.Paths) {
			return PreGenCharacter{}, fmt.Errorf("%s: invalid path index %d for %q", spec.Name, pick.PathIndex, card.ID)
		}
		actCounts[card.Act]++
		p := card.Paths[pick.PathIndex]
		if i == 0 {
			heritage = p.Name
		}
		aligns[p.Alignment]++
		for _, m := range p.Modifiers {
			switch m.Layer {
			case LayerStatusPool:
				pools[m.Target] += m.Delta
			case LayerAttribute:
				attrs[m.Target] += m.Delta
			case LayerSkill:
				skills[m.Target] += m.Delta
			}
		}
		actLbl := "I"
		if card.Act == ActII {
			actLbl = "II"
		} else if card.Act == ActIII {
			actLbl = "III"
		}
		hooks = append(hooks, PreGenHookRecord{
			ActLabel:  actLbl,
			CardTitle: card.Title,
			PathName:  p.Name,
			Alignment: string(p.Alignment),
		})
	}

	if actCounts[ActI] != 3 || actCounts[ActII] != 3 || actCounts[ActIII] != 3 {
		return PreGenCharacter{}, fmt.Errorf("%s: must pick 3 cards per Act, got %v", spec.Name, actCounts)
	}

	var skillStats []PreGenStat
	for k, v := range skills {
		if v > 0 {
			skillStats = append(skillStats, PreGenStat{Label: k, Value: v})
		}
	}
	sort.Slice(skillStats, func(i, j int) bool {
		if skillStats[i].Value != skillStats[j].Value {
			return skillStats[i].Value > skillStats[j].Value
		}
		return skillStats[i].Label < skillStats[j].Label
	})

	tallyLine, summary := summarizeAlignment(aligns)

	return PreGenCharacter{
		Archetype:      spec.Archetype,
		Name:           spec.Name,
		Heritage:       heritage,
		Concept:        spec.Concept,
		AlignTallyLine: tallyLine,
		AlignSummary:   summary,
		Pools: []PreGenStat{
			{Label: "Body", Value: pools["Body"]},
			{Label: "Mind", Value: pools["Mind"]},
			{Label: "Emotion", Value: pools["Emotion"]},
		},
		PhysAttrs: []PreGenStat{
			{Label: "STR", Value: attrs["Strength"]},
			{Label: "DEX", Value: attrs["Dexterity"]},
			{Label: "END", Value: attrs["Endurance"]},
		},
		MentAttrs: []PreGenStat{
			{Label: "INT", Value: attrs["Intellect"]},
			{Label: "WIT", Value: attrs["Wits"]},
			{Label: "RES", Value: attrs["Resolve"]},
		},
		EmotAttrs: []PreGenStat{
			{Label: "CHA", Value: attrs["Charisma"]},
			{Label: "EMP", Value: attrs["Empathy"]},
			{Label: "PRE", Value: attrs["Presence"]},
		},
		Skills:   skillStats,
		Hooks:    hooks,
		PoolMap:  pools,
		AttrMap:  attrs,
		SkillMap: skills,
		AlignMap: aligns,
	}, nil
}

// BookletExtraPreGens returns 8 additional classic, non-Evil example characters
// included in the 8-page Beginnings booklet (alongside the 4 non-Evil originals
// from BuiltInPreGens for 12 total booklet examples).
func BookletExtraPreGens() []PreGenSpec {
	return []PreGenSpec{
		{
			Archetype: "The Iron Bulwark",
			Name:      "Bram Stonewall",
			Concept:   "A steadfast shieldbearer who plants his feet in the mud and takes every blow meant for his companions.",
			Picks: []PreGenPick{
				{"act1-born-on-the-darkest-day", 0},
				{"act1-dawn-in-the-fields", 0},
				{"act1-growing-up-unwatched", 0},
				{"act2-footsteps-beyond-the-bell", 0},
				{"act2-tested-by-the-veterans", 0},
				{"act2-when-the-river-spilled-over", 1},
				{"act3-a-vigil-before-dawn", 0},
				{"act3-voices-below-the-ridge", 0},
				{"act3-a-barred-crossing", 0},
			},
		},
		{
			Archetype: "The Oathbound Paladin",
			Name:      "Seraphina Dawnshield",
			Concept:   "A storm-born champion bound by solemn vow to hold the crossing and steady faltering hearts.",
			Picks: []PreGenPick{
				{"act1-stormborn", 1},
				{"act1-raised-in-easy-comfort", 0},
				{"act1-rules-written-on-the-door", 1},
				{"act2-a-halt-at-the-narrow-pass", 0},
				{"act2-a-trial-with-a-tough-crew", 0},
				{"act2-when-the-dice-stopped", 0},
				{"act3-a-barred-crossing", 0},
				{"act3-a-vigil-before-dawn", 0},
				{"act3-an-unsettled-score", 0},
			},
		},
		{
			Archetype: "The Storm-Born Sorcerer",
			Name:      "Vaelen Ashcroft",
			Concept:   "A sharp-tongued channeler who learned to command arcane currents long before anyone dared teach him.",
			Picks: []PreGenPick{
				{"act1-child-of-the-quiet-canopy", 0},
				{"act1-a-demanding-household", 0},
				{"act1-a-guest-who-stayed", 0},
				{"act2-a-place-by-the-master", 0},
				{"act2-an-empty-workshop", 0},
				{"act2-an-unclaimed-bundle", 0},
				{"act3-called-forward-at-the-feast", 0},
				{"act3-judged-before-your-peers", 0},
				{"act3-the-night-before-the-truce", 1},
			},
		},
		{
			Archetype: "The Wildwarden Druid",
			Name:      "Maren Mossvale",
			Concept:   "A quiet watcher of the treeline who reads smoke on the wind and guards the balance between ridge and town.",
			Picks: []PreGenPick{
				{"act1-born-under-the-pink-moon", 1},
				{"act1-growing-up-unwatched", 1},
				{"act1-a-quiet-childhood-corner", 0},
				{"act2-smoke-on-the-ridge", 0},
				{"act2-a-place-by-the-master", 0},
				{"act2-before-the-market-clerk", 1},
				{"act3-passing-the-inspection", 0},
				{"act3-presented-to-the-lecturers", 0},
				{"act3-a-sign-above-the-door", 1},
			},
		},
		{
			Archetype: "The Wayfarer Monk",
			Name:      "Tamsin Reed",
			Concept:   "A nimble traveler who turns hardship into poise, leaping past trouble to aid the vulnerable.",
			Picks: []PreGenPick{
				{"act1-child-of-a-river-town", 1},
				{"act1-behind-tall-estate-walls", 1},
				{"act1-side-by-side-with-a-rival", 1},
				{"act2-caught-after-curfew", 0},
				{"act2-a-cracked-keepsake", 0},
				{"act2-a-humble-first-job", 0},
				{"act3-an-unsettled-score", 1},
				{"act3-a-lingering-hex", 0},
				{"act3-admitted-to-a-guild", 1},
			},
		},
		{
			Archetype: "The Silver-Tongued Duelist",
			Name:      "Rafael Corvo",
			Concept:   "A bold blade who lives for the thrill of a fair wager, quick footwork, and the roar of the crowd.",
			Picks: []PreGenPick{
				{"act1-born-near-the-market-lane", 0},
				{"act1-a-guest-who-stayed", 0},
				{"act1-second-in-every-race", 0},
				{"act2-a-reckless-wager", 0},
				{"act2-shadows-on-the-road", 0},
				{"act2-a-simple-delivery", 0},
				{"act3-a-seat-at-the-table", 0},
				{"act3-a-name-in-the-crowd", 0},
				{"act3-one-last-contest", 0},
			},
		},
		{
			Archetype: "The Hearthside Cleric",
			Name:      "Sister Clara Bright",
			Concept:   "A calm, resolute caretaker whose quiet conviction mends spirits and keeps frightened crowds steady.",
			Picks: []PreGenPick{
				{"act1-born-under-the-harvest-eclipse", 1},
				{"act1-raised-in-easy-comfort", 0},
				{"act1-rules-written-on-the-door", 0},
				{"act2-an-empty-workshop", 0},
				{"act2-before-the-market-clerk", 0},
				{"act2-a-place-by-the-master", 1},
				{"act3-admitted-to-a-guild", 0},
				{"act3-a-petition-ignored", 0},
				{"act3-a-whisper-from-yesterday", 1},
			},
		},
		{
			Archetype: "The Clockwork Artificer",
			Name:      "Bim Cogwhistle",
			Concept:   "An insatiable tinkerer who spends late nights over brass gears, arcane diagrams, and loose floorboards.",
			Picks: []PreGenPick{
				{"act1-child-of-a-tinkers-burrow", 0},
				{"act1-under-an-elders-roof", 0},
				{"act1-a-quiet-childhood-corner", 0},
				{"act2-lantern-lit-after-hours", 0},
				{"act2-left-unattended-in-the-dust", 0},
				{"act2-a-place-by-the-master", 0},
				{"act3-access-to-the-reading-room", 0},
				{"act3-passing-the-inspection", 0},
				{"act3-beneath-a-false-floorboard", 0},
			},
		},
	}
}

// BuildBookletPreGens returns the 12 verified non-Evil example characters for
// the 8-page Beginnings booklet (4 non-Evil originals + 8 new archetypes).
func BuildBookletPreGens(cards []HookCard) ([]PreGenCharacter, error) {
	byID := make(map[string]HookCard, len(cards))
	for _, c := range cards {
		byID[c.ID] = c
	}
	var out []PreGenCharacter
	for _, s := range BuiltInPreGens() {
		ch, err := BuildPreGen(s, byID)
		if err != nil {
			return nil, err
		}
		if strings.Contains(ch.AlignSummary, "Evil") {
			continue
		}
		out = append(out, ch)
	}
	for _, s := range BookletExtraPreGens() {
		ch, err := BuildPreGen(s, byID)
		if err != nil {
			return nil, err
		}
		if strings.Contains(ch.AlignSummary, "Evil") {
			return nil, fmt.Errorf("booklet build %s unexpectedly aligned %s", ch.Name, ch.AlignSummary)
		}
		out = append(out, ch)
	}
	return out, nil
}

// BuildAllPreGens builds and returns all 6 built-in example characters from the deck.
func BuildAllPreGens(cards []HookCard) ([]PreGenCharacter, error) {
	byID := make(map[string]HookCard, len(cards))
	for _, c := range cards {
		byID[c.ID] = c
	}
	specs := BuiltInPreGens()
	out := make([]PreGenCharacter, 0, len(specs))
	for _, s := range specs {
		ch, err := BuildPreGen(s, byID)
		if err != nil {
			return nil, err
		}
		out = append(out, ch)
	}
	return out, nil
}

type pregenPage struct {
	Number int
	Total  int
	Top    PreGenCharacter
	Bottom *PreGenCharacter
}

type pregenViewData struct {
	Count int
	Pages []pregenPage
}

// RenderPreGensHTML renders 3 ink-saving US Letter pages (2 half-page pre-gen
// character sheets per page with a dashed cut line across the middle).
func RenderPreGensHTML(w io.Writer, chars []PreGenCharacter) error {
	var pages []pregenPage
	total := (len(chars) + 1) / 2
	for i := 0; i < len(chars); i += 2 {
		p := pregenPage{
			Number: len(pages) + 1,
			Total:  total,
			Top:    chars[i],
		}
		if i+1 < len(chars) {
			b := chars[i+1]
			p.Bottom = &b
		}
		pages = append(pages, p)
	}
	return pregensTmpl.Execute(w, pregenViewData{Count: len(chars), Pages: pages})
}

var pregensTmpl = template.Must(template.New("pregens").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>Beginnings — Ready-to-Play Example Characters ({{.Count}})</title>
<style>
  * {
    box-sizing: border-box;
    margin: 0;
    padding: 0;
  }

  html, body {
    margin: 0;
    padding: 0;
    font-family: "Trebuchet MS", "Liberation Sans", "DejaVu Sans", sans-serif;
    background: #f4f3ef;
    color: #222222;
  }

  .toolbar {
    width: 215.9mm;
    margin: 12px auto 10px;
    padding: 9px 14px;
    background: #ffffff;
    border: 1px solid #d4d1c9;
    font-size: 11px;
  }

  .toolbar table {
    width: 100%;
    border-collapse: collapse;
  }

  .toolbar td {
    vertical-align: middle;
  }

  .toolbar .btn-cell {
    text-align: right;
    width: 120px;
  }

  .toolbar button {
    background: #2b2b2b;
    color: #ffffff;
    border: none;
    padding: 5px 12px;
    font-size: 10.5px;
    font-weight: 700;
    cursor: pointer;
    letter-spacing: 0.03em;
  }

  .sheet {
    width: 215.9mm;
    height: 279.4mm;
    margin: 0 auto 14px;
    padding: 8mm 12mm;
    background: #ffffff;
    position: relative;
    overflow: hidden;
    page-break-after: always;
    break-after: page;
  }

  .sheet.last {
    page-break-after: auto;
    break-after: auto;
  }

  .half-slot {
    height: 127.5mm;
    padding: 2mm 0;
  }

  .cut-line {
    border-top: 0.7pt dashed #888888;
    text-align: center;
    height: 8mm;
    line-height: 8mm;
    font-size: 6.4pt;
    color: #777777;
    text-transform: uppercase;
    letter-spacing: 0.08em;
  }

  .card {
    height: 100%;
    border: 1.1pt solid #585858;
    padding: 2pt;
    background: #ffffff;
  }

  .card-inner {
    height: 100%;
    border: 0.45pt solid #999999;
    padding: 6.5pt 9pt 5pt;
    position: relative;
  }

  .head-banner {
    background: #eceae4;
    border-top: 0.9pt solid #585858;
    border-bottom: 0.9pt solid #585858;
    padding: 4pt 7pt;
    margin-bottom: 4.5pt;
  }

  .head-banner table {
    width: 100%;
    border-collapse: collapse;
  }

  .head-banner td {
    vertical-align: middle;
  }

  .arch-name {
    font-size: 13pt;
    font-weight: 800;
    color: #1f1f1f;
    line-height: 1.08;
  }

  .char-sub {
    font-size: 8.2pt;
    color: #444444;
    margin-top: 1pt;
  }

  .align-box {
    text-align: right;
    width: 165pt;
  }

  .align-pill {
    display: inline-block;
    border: 0.75pt solid #3f3f3f;
    background: #efefef;
    color: #1f1f1f;
    font-size: 8pt;
    font-weight: 800;
    padding: 1.5pt 5pt;
    text-transform: uppercase;
    letter-spacing: 0.04em;
  }

  .align-tally {
    font-size: 7.2pt;
    color: #555555;
    margin-top: 1.5pt;
  }

  .concept {
    font-size: 8.1pt;
    font-style: italic;
    color: #333333;
    margin-bottom: 5pt;
    line-height: 1.24;
  }

  table.stats-row {
    width: 100%;
    border-collapse: collapse;
    table-layout: fixed;
    margin-bottom: 4.5pt;
  }

  table.stats-row td {
    vertical-align: top;
    width: 25%;
    padding-right: 4pt;
  }

  table.stats-row td.last {
    padding-right: 0;
  }

  .stat-box {
    border: 0.65pt solid #585858;
    padding: 3pt 4.5pt;
    background: #ffffff;
  }

  .stat-box.phys {
    border-color: #9e3c3a;
    background: #fdf5f5;
  }

  .stat-box.ment {
    border-color: #4a6b8a;
    background: #f3f7fa;
  }

  .stat-box.emot {
    border-color: #c48a34;
    background: #fdf8ed;
  }

  .stat-box.pool {
    border-color: #444444;
    background: #f8f7f4;
  }

  .stat-head {
    font-size: 6.8pt;
    font-weight: 800;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    border-bottom: 0.45pt solid #bbbbbb;
    padding-bottom: 1.2pt;
    margin-bottom: 2pt;
    color: #222222;
  }

  .stat-box.phys .stat-head { color: #6b2321; border-color: #d6a4a3; }
  .stat-box.ment .stat-head { color: #274159; border-color: #a9bed1; }
  .stat-box.emot .stat-head { color: #7a5010; border-color: #e2c593; }

  .stat-line {
    width: 100%;
    border-collapse: collapse;
  }

  .stat-line td {
    font-size: 8.1pt;
    padding: 0.6pt 0;
    color: #222222;
    width: auto;
  }

  .stat-line td.val {
    text-align: right;
    font-weight: 800;
  }

  .sec-label {
    font-size: 7.2pt;
    font-weight: 800;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    color: #444444;
    margin-bottom: 2pt;
    margin-top: 2pt;
  }

  .skills-wrap {
    margin-bottom: 4.5pt;
    line-height: 1.35;
  }

  .skill-pill {
    display: inline-block;
    font-size: 7.8pt;
    font-weight: 700;
    border: 0.6pt solid #585858;
    background: #f6f6f6;
    color: #222222;
    padding: 1pt 3.5pt;
    margin: 0 2.5pt 2pt 0;
  }

  table.hooks-tbl {
    width: 100%;
    border-collapse: collapse;
    table-layout: fixed;
  }

  table.hooks-tbl th {
    font-size: 6.5pt;
    font-weight: 800;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    background: #eceae4;
    border: 0.5pt solid #777777;
    padding: 1.8pt 3.5pt;
    text-align: left;
  }

  table.hooks-tbl td {
    font-size: 7.2pt;
    line-height: 1.18;
    border: 0.45pt solid #cccccc;
    padding: 1.6pt 3.5pt;
    color: #2a2a2a;
    vertical-align: top;
  }

  table.hooks-tbl tr.alt td {
    background: #faf9f6;
  }

  .page-tag {
    position: absolute;
    right: 9pt;
    bottom: 2.5pt;
    font-size: 6pt;
    color: #777777;
    text-transform: uppercase;
    letter-spacing: 0.04em;
  }

  @page {
    size: 215.9mm 279.4mm;
    margin: 0;
  }

  @media print {
    html, body {
      background: #ffffff;
      margin: 0;
      padding: 0;
    }
    .toolbar {
      display: none !important;
    }
    .sheet {
      margin: 0;
    }
  }
</style>
</head>
<body>
  <div class="toolbar">
    <table>
      <tr>
        <td><strong>Beginnings — Example Characters</strong> <span style="color:#666666;margin-left:6px;">{{.Count}} ready-to-play pre-gens · Cut on dashed line</span></td>
        <td class="btn-cell"><button type="button" onclick="window.print()">Print Pre-Gens</button></td>
      </tr>
    </table>
  </div>

  {{range .Pages}}
  <section class="sheet{{if eq .Number .Total}} last{{end}}">
    <div class="half-slot">
      {{template "pregenCard" .Top}}
    </div>
    <div class="cut-line">&#9986; Cut along dashed line &middot; Pre-Gen Characters &middot; Page {{.Number}} / {{.Total}} &#9986;</div>
    <div class="half-slot">
      {{if .Bottom}}{{template "pregenCard" .Bottom}}{{end}}
    </div>
  </section>
  {{end}}
</body>
</html>
{{define "pregenCard"}}
<div class="card">
  <div class="card-inner">
    <div class="head-banner">
      <table>
        <tr>
          <td>
            <div class="arch-name">{{.Archetype}}</div>
            <div class="char-sub"><strong>{{.Name}}</strong> &middot; {{.Heritage}}</div>
          </td>
          <td class="align-box">
            <span class="align-pill">{{.AlignSummary}}</span>
            <div class="align-tally">{{.AlignTallyLine}}</div>
          </td>
        </tr>
      </table>
    </div>
    <div class="concept">{{.Concept}}</div>

    <table class="stats-row">
      <tr>
        <td>
          <div class="stat-box pool">
            <div class="stat-head">Status Pools</div>
            <table class="stat-line">
              {{range .Pools}}<tr><td>{{.Label}}</td><td class="val">{{.Value}}</td></tr>{{end}}
            </table>
          </div>
        </td>
        <td>
          <div class="stat-box phys">
            <div class="stat-head">Physical</div>
            <table class="stat-line">
              {{range .PhysAttrs}}<tr><td>{{.Label}}</td><td class="val">{{.Value}}</td></tr>{{end}}
            </table>
          </div>
        </td>
        <td>
          <div class="stat-box ment">
            <div class="stat-head">Mental</div>
            <table class="stat-line">
              {{range .MentAttrs}}<tr><td>{{.Label}}</td><td class="val">{{.Value}}</td></tr>{{end}}
            </table>
          </div>
        </td>
        <td class="last">
          <div class="stat-box emot">
            <div class="stat-head">Emotional</div>
            <table class="stat-line">
              {{range .EmotAttrs}}<tr><td>{{.Label}}</td><td class="val">{{.Value}}</td></tr>{{end}}
            </table>
          </div>
        </td>
      </tr>
    </table>

    <div class="sec-label">Trained Skills (Rank)</div>
    <div class="skills-wrap">
      {{range .Skills}}<span class="skill-pill">{{.Label}} +{{.Value}}</span>{{end}}
    </div>

    <div class="sec-label">9-Card Beginnings Hook Trail</div>
    <table class="hooks-tbl">
      <thead>
        <tr>
          <th style="width:9%;">Act</th>
          <th style="width:39%;">Story Hook Card</th>
          <th style="width:40%;">Path Chosen</th>
          <th style="width:12%;">Align</th>
        </tr>
      </thead>
      <tbody>
        {{range $i, $h := .Hooks}}
        <tr{{if eq $i 1 3 5 7}} class="alt"{{end}}>
          <td><strong>{{$h.ActLabel}}</strong></td>
          <td>{{$h.CardTitle}}</td>
          <td>{{$h.PathName}}</td>
          <td>{{$h.Alignment}}</td>
        </tr>
        {{end}}
      </tbody>
    </table>
    <div class="page-tag">Derived from 9 validated Beginnings cards</div>
  </div>
</div>
{{end}}
`))
