package beginnings

import (
	"fmt"
	"html/template"
	"io"
	"sort"
)

func layerRank(layer Layer) int {
	switch layer {
	case LayerStatusPool:
		return 0
	case LayerAttribute:
		return 1
	case LayerSkill:
		return 2
	default:
		return 3
	}
}

// displayTarget maps the 9 core Attributes to their canonical 3-letter
// Character Sheet abbreviations (docs/character-sheet.png) so pills stay
// compact and readable at 8pt+. Status Pools and Skills remain verbatim.
func displayTarget(target string) string {
	switch target {
	case "Strength":
		return "STR"
	case "Dexterity":
		return "DEX"
	case "Endurance":
		return "END"
	case "Intellect":
		return "INT"
	case "Wits":
		return "WIT"
	case "Resolve":
		return "RES"
	case "Charisma":
		return "CHA"
	case "Empathy":
		return "EMP"
	case "Presence":
		return "PRE"
	default:
		return target
	}
}

// targetCategory returns the Character Sheet color/theme category for a target name:
// "phys" (Crimson Red), "ment" (Slate Blue), or "emot" (Gold/Amber Yellow).
func targetCategory(target string) string {
	switch target {
	case "Body",
		"Strength", "Dexterity", "Endurance",
		"Melee", "Athletics", "Aim", "Acrobatics", "Fortitude", "Exertion":
		return "phys"
	case "Mind",
		"Intellect", "Wits", "Resolve",
		"Arcana", "Tinkering", "Perception", "Deduction", "Focus", "Composure":
		return "ment"
	case "Emotion",
		"Charisma", "Empathy", "Presence",
		"Persuasion", "Leadership", "Insight", "Streetwise", "Intimidation", "Deception":
		return "emot"
	default:
		return "neut"
	}
}

type printMod struct {
	Label    string
	Category string // phys | ment | emot | neut
	IsNeg    bool
}

type printPath struct {
	Name          string
	CheckLine     string
	CharacterHook string
	Modifiers     []printMod
}

type printCard struct {
	ID          string
	Title       string
	ActBadge    string
	Subtype     string
	Requirement string
	Paths       []printPath
}

type printPage struct {
	Number int
	Total  int
	ActTag string
	Rows   [][]printCard // 3 rows x 3 cols
}

type printData struct {
	CardCount int
	PageCount int
	Pages     []printPage
}

// RenderPrintableHTML renders a clean, ink-saving, US Letter 3x3 printable HTML
// sheet for all supplied HookCards using classic HTML tables so both browsers
// and WeasyPrint 61+ render it quickly and faithfully without CSS Grid warnings.
func RenderPrintableHTML(w io.Writer, cards []HookCard) error {
	sorted := make([]HookCard, len(cards))
	copy(sorted, cards)
	sort.SliceStable(sorted, func(i, j int) bool {
		if sorted[i].Act != sorted[j].Act {
			return sorted[i].Act < sorted[j].Act
		}
		if sorted[i].ID != sorted[j].ID {
			return sorted[i].ID < sorted[j].ID
		}
		return sorted[i].Title < sorted[j].Title
	})

	const perRow = 3
	const rowsPerPage = 3
	const perPage = perRow * rowsPerPage

	var pcs []printCard
	for _, c := range sorted {
		actLabel := "ACT I"
		switch c.Act {
		case ActII:
			actLabel = "ACT II"
		case ActIII:
			actLabel = "ACT III"
		}
		var paths []printPath
		for _, p := range c.Paths {

			sortedMods := make([]Modifier, len(p.Modifiers))
			copy(sortedMods, p.Modifiers)
			sort.SliceStable(sortedMods, func(i, j int) bool {
				li, lj := layerRank(sortedMods[i].Layer), layerRank(sortedMods[j].Layer)
				if li != lj {
					return li < lj
				}
				if sortedMods[i].Delta != sortedMods[j].Delta {
					return sortedMods[i].Delta > sortedMods[j].Delta
				}
				return sortedMods[i].Target < sortedMods[j].Target
			})
			var mods []printMod
			for _, m := range sortedMods {
				sign := "+"
				if m.Delta < 0 {
					sign = ""
				}
				mods = append(mods, printMod{
					Label:    fmt.Sprintf("%s%d %s", sign, m.Delta, displayTarget(m.Target)),
					Category: targetCategory(m.Target),
					IsNeg:    m.Delta < 0,
				})
			}
			if p.Alignment != "" {
				mods = append(mods, printMod{
					Label:    fmt.Sprintf("+1 %s", string(p.Alignment)),
					Category: "align",
					IsNeg:    false,
				})
			}
			if p.Check != "" && p.DC > 0 {
				mods = append(mods, printMod{
					Label:    fmt.Sprintf("DC %d · %s", p.DC, displayTarget(p.Check)),
					Category: "check",
					IsNeg:    false,
				})
			} else if p.Check != "" {
				mods = append(mods, printMod{
					Label:    displayTarget(p.Check),
					Category: "check",
					IsNeg:    false,
				})
			}
			paths = append(paths, printPath{
				Name:          p.Name,
				CheckLine:     "",
				CharacterHook: p.CharacterHook,
				Modifiers:     mods,
			})
		}
		pcs = append(pcs, printCard{
			ID:          c.ID,
			Title:       c.Title,
			ActBadge:    actLabel,
			Subtype:     "",
			Requirement: c.Requirement,
			Paths:       paths,
		})
	}

	totalPages := (len(pcs) + perPage - 1) / perPage
	if totalPages == 0 {
		totalPages = 1
	}
	var pages []printPage
	for i := 0; i < len(pcs); i += perPage {
		end := i + perPage
		if end > len(pcs) {
			end = len(pcs)
		}
		slice := pcs[i:end]
		firstAct := slice[0].ActBadge
		lastAct := slice[len(slice)-1].ActBadge
		actTag := firstAct
		if firstAct != lastAct {
			actTag = firstAct + " – " + lastAct
		}
		var rows [][]printCard
		for r := 0; r < rowsPerPage; r++ {
			start := r * perRow
			if start >= len(slice) {
				break
			}
			rEnd := start + perRow
			if rEnd > len(slice) {
				rEnd = len(slice)
			}
			rows = append(rows, slice[start:rEnd])
		}
		pages = append(pages, printPage{
			Number: len(pages) + 1,
			Total:  totalPages,
			ActTag: actTag,
			Rows:   rows,
		})
	}

	data := printData{
		CardCount: len(pcs),
		PageCount: len(pages),
		Pages:     pages,
	}
	return printableTmpl.Execute(w, data)
}

var printableTmpl = template.Must(template.New("cards").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>Beginnings — Printable Story Hook Cards ({{.CardCount}} Cards, 59×84 mm)</title>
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

  .toolbar strong {
    font-size: 12.5px;
  }

  .toolbar .legend {
    text-align: center;
    font-size: 9.5px;
    color: #666666;
  }

  .toolbar .legend .mod {
    margin-right: 3px;
  }

  .toolbar .btn-cell {
    text-align: right;
    width: 100px;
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

  /* Exact US Letter (215.9mm x 279.4mm) centering the 177mm x 252mm (3x59 x 3x84) grid */
  .sheet {
    width: 215.9mm;
    height: 279.4mm;
    margin: 0 auto 14px;
    padding: 13.7mm 19.45mm;
    position: relative;
    background: #ffffff;
    overflow: hidden;
    page-break-after: always;
    break-after: page;
  }

  .sheet.last {
    page-break-after: auto;
    break-after: auto;
  }

  /* Placed inside the 13.7mm top margin, outside the 177x252mm cut grid */
  .sheet-head {
    position: absolute;
    top: 3.4mm;
    left: 19.45mm;
    width: 177mm;
    border-collapse: collapse;
    font-size: 6pt;
    color: #555555;
    text-transform: uppercase;
    letter-spacing: 0.04em;
  }

  .sheet-head td {
    vertical-align: middle;
    padding: 0;
  }

  .sheet-head .mid {
    text-align: center;
  }

  .sheet-head .right {
    text-align: right;
  }

  .cal-bar {
    display: inline-block;
    width: 50mm;
    height: 1.8mm;
    border-left: 0.6pt solid #222222;
    border-right: 0.6pt solid #222222;
    border-bottom: 0.9pt solid #222222;
    vertical-align: middle;
    margin-left: 3pt;
    background: #ffffff;
  }

  table.card-grid {
    width: 177mm;
    height: 252mm;
    border-collapse: collapse;
    table-layout: fixed;
    margin: 0;
  }

  /* Exact 59mm x 84mm sharp-cornered rectangular cut cell (2mm inset from 63x88mm MTG backing) */
  td.card-cell {
    width: 59mm;
    height: 84mm;
    box-sizing: border-box;
    border: 0.5pt dashed #888888;
    border-radius: 0;
    padding: 2mm;
    vertical-align: top;
    background: #ffffff;
  }

  /* Double-line charcoal frame inset inside 2mm safe border (55mm x 80mm card frame) */
  article.card {
    width: 55mm;
    height: 80mm;
    border: 0.8pt solid #585858;
    border-radius: 0;
    padding: 1.0pt;
    background: #ffffff;
    overflow: hidden;
  }

  .card-inner {
    height: 100%;
    border: 0.35pt solid #999999;
    border-radius: 0;
    padding: 1.1pt 1.6pt 0.8pt;
    position: relative;
    background: #ffffff;
  }

  .path-bot-wrap {
    position: absolute;
    left: 1.6pt;
    right: 1.6pt;
    bottom: 3.6pt;
  }

  .path-bot-wrap .path {
    margin-bottom: 0;
  }

  table.card-top {
    width: 100%;
    border-collapse: collapse;
    margin-bottom: 1.2pt;
  }

  table.card-top td.subtype-cell {
    text-align: right;
    font-size: 8pt;
    font-weight: 700;
    color: #666666;
    letter-spacing: 0.05em;
    text-transform: uppercase;
  }

  .meta-pill {
    display: inline-block;
    font-size: 8pt;
    font-weight: 700;
    letter-spacing: 0.05em;
    text-transform: uppercase;
    background: #eceae4;
    color: #222222;
    border: 0.5pt solid #585858;
    padding: 0.6pt 2.8pt;
  }

  .card-title {
    font-size: 9.2pt;
    font-weight: 800;
    line-height: 1.04;
    color: #222222;
    text-align: center;
    background: #eceae4;
    border-top: 0.6pt solid #585858;
    border-bottom: 0.6pt solid #585858;
    padding: 0.9pt 1.2pt;
    margin-bottom: 1.0pt;
  }

  .req-line {
    font-size: 8pt;
    font-style: italic;
    color: #666666;
    text-align: center;
    margin-bottom: 1.5pt;
  }

  .path {
    border: 0.45pt solid #cccccc;
    padding: 0.75pt 1.2pt 0.55pt;
    margin-bottom: 0.75pt;
    background: #ffffff;
  }

  .path-name {
    font-size: 8.2pt;
    font-weight: 800;
    line-height: 1.04;
    color: #222222;
    margin-bottom: 0.8pt;
  }

  .check-line {
    font-size: 8pt;
    font-weight: 700;
    color: #4a4a4a;
    background: #f0eee8;
    border: 0.45pt solid #888888;
    padding: 0 1.8pt;
    margin-left: 1.5pt;
    white-space: nowrap;
  }

  .req-tag {
    font-size: 8pt;
    font-weight: 700;
    color: #3f3f3f;
    letter-spacing: 0.01em;
    text-transform: none;
  }

  .hook-text {
    font-size: 8pt;
    line-height: 1.03;
    color: #2f2f2f;
    margin-bottom: 0.7pt;
  }

  .mods {
    font-size: 8pt;
    line-height: 1.14;
    padding-top: 0.25pt;
  }

  .mod {
    display: inline;
    font-size: 8pt;
    font-weight: 700;
    line-height: 1.14;
    color: #222222;
    white-space: nowrap;
  }

  .mod.phys {
    color: #8e2a28;
  }

  .mod.ment {
    color: #2d4f73;
  }

  .mod.emot {
    color: #8f5b0a;
  }

  .mod.align {
    color: #1f1f1f;
  }

  .mod.check {
    color: #1f1f1f;
  }

  .mod.neg {
    font-weight: 700;
  }

  .mod-sep {
    font-size: 8pt;
    font-weight: 400;
    color: #777777;
  }

  .mod-sep.mod-bar {
    color: #555555;
    font-weight: 700;
  }

  .card-foot {
    position: absolute;
    right: 2pt;
    bottom: 0.8pt;
    font-size: 4pt;
    color: #888888;
    letter-spacing: 0.02em;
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
        <td>
          <strong>Beginnings — Printable Hook Cards (59×84 mm)</strong>
          <span style="color:#666666;margin-left:6px;">{{.CardCount}} cards · {{.PageCount}} US Letter pages (3×3)</span>
        </td>
        <td class="legend">
          <span class="mod phys">Physical</span><span class="mod-sep"> &middot; </span><span class="mod ment">Mental</span><span class="mod-sep"> &middot; </span><span class="mod emot">Emotional</span><span class="mod-sep"> &middot; </span><span class="mod align">Alignment</span><span class="mod-sep"> &middot; </span><span class="mod check">DC Check</span>
        </td>
        <td class="btn-cell">
          <button type="button" onclick="window.print()">Print Cards</button>
        </td>
      </tr>
    </table>
  </div>

  {{range .Pages}}
  <section class="sheet{{if eq .Number .Total}} last{{end}}">
    <table class="sheet-head">
      <tr>
        <td>Beginnings · {{.ActTag}} · 59×84 mm cuts</td>
        <td class="mid">Print at 100% / Actual Size — 50 mm bar<span class="cal-bar"></span></td>
        <td class="right">Page {{.Number}} / {{.Total}}</td>
      </tr>
    </table>
    <table class="card-grid">
      {{range .Rows}}
      <tr>
        {{range .}}
        <td class="card-cell">
          <article class="card">
            <div class="card-inner">
              <table class="card-top">
                <tr>
                  <td><span class="meta-pill">{{.ActBadge}}</span></td>
                  <td class="subtype-cell">{{if .Requirement}}<span class="req-tag">Req: {{.Requirement}}</span>{{else if .Subtype}}{{.Subtype}}{{end}}</td>
                </tr>
              </table>
              <h2 class="card-title">{{.Title}}</h2>
              {{range $i, $p := .Paths}}{{if eq $i 0}}
              <div class="path">
                <div class="path-name">{{$p.Name}}</div>
                {{if $p.CharacterHook}}<p class="hook-text">{{$p.CharacterHook}}</p>{{end}}
                <div class="mods">{{range $j, $m := $p.Modifiers}}{{if $j}}{{if eq $m.Category "check"}}<span class="mod-sep mod-bar"> | </span>{{else}}<span class="mod-sep"> &middot; </span>{{end}}{{end}}<span class="mod {{$m.Category}}{{if $m.IsNeg}} neg{{end}}">{{$m.Label}}</span>{{end}}</div>
              </div>
              {{end}}{{end}}
              {{range $i, $p := .Paths}}{{if eq $i 1}}
              <div class="path-bot-wrap">
                <div class="path">
                  <div class="path-name">{{$p.Name}}</div>
                  {{if $p.CharacterHook}}<p class="hook-text">{{$p.CharacterHook}}</p>{{end}}
                  <div class="mods">{{range $j, $m := $p.Modifiers}}{{if $j}}{{if eq $m.Category "check"}}<span class="mod-sep mod-bar"> | </span>{{else}}<span class="mod-sep"> &middot; </span>{{end}}{{end}}<span class="mod {{$m.Category}}{{if $m.IsNeg}} neg{{end}}">{{$m.Label}}</span>{{end}}</div>
                </div>
              </div>
              {{end}}{{end}}
              {{if .ID}}<div class="card-foot">{{.ID}}</div>{{end}}
            </div>
          </article>
        </td>
        {{end}}
      </tr>
      {{end}}
    </table>
  </section>
  {{end}}
</body>
</html>
`))
