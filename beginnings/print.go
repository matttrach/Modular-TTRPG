package beginnings

import (
	"fmt"
	"html/template"
	"io"
	"sort"
	"strings"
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
	Alignment     string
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
			checkLine := ""
			if p.Check != "" && p.DC > 0 {
				checkLine = fmt.Sprintf("%s vs. DC %d", p.Check, p.DC)
			} else if p.Check != "" {
				checkLine = p.Check
			}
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
					Label:    fmt.Sprintf("%s%d %s", sign, m.Delta, m.Target),
					Category: targetCategory(m.Target),
					IsNeg:    m.Delta < 0,
				})
			}
			paths = append(paths, printPath{
				Name:          p.Name,
				Alignment:     strings.ToUpper(string(p.Alignment)),
				CheckLine:     checkLine,
				CharacterHook: p.CharacterHook,
				Modifiers:     mods,
			})
		}
		pcs = append(pcs, printCard{
			ID:          c.ID,
			Title:       c.Title,
			ActBadge:    actLabel,
			Subtype:     strings.ToUpper(c.Subtype),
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
<title>Beginnings — Printable Story Hook Cards ({{.CardCount}} Cards)</title>
<style>
  * {
    box-sizing: border-box;
    margin: 0;
    padding: 0;
  }

  body {
    font-family: "Trebuchet MS", "Liberation Sans", "DejaVu Sans", sans-serif;
    background: #f4f3ef;
    color: #222222;
  }

  .toolbar {
    width: 8.5in;
    margin: 14px auto 10px;
    padding: 10px 14px;
    background: #ffffff;
    border: 1px solid #d4d1c9;
    font-size: 12px;
  }

  .toolbar table {
    width: 100%;
    border-collapse: collapse;
  }

  .toolbar td {
    vertical-align: middle;
  }

  .toolbar strong {
    font-size: 13px;
  }

  .toolbar .legend {
    text-align: center;
    font-size: 10px;
    color: #666666;
  }

  .toolbar .legend .mod {
    margin-right: 4px;
  }

  .toolbar .btn-cell {
    text-align: right;
    width: 110px;
  }

  .toolbar button {
    background: #2b2b2b;
    color: #ffffff;
    border: none;
    padding: 6px 14px;
    font-size: 11px;
    font-weight: 700;
    cursor: pointer;
    letter-spacing: 0.03em;
  }

  .sheet {
    width: 8.5in;
    height: 11in;
    margin: 0 auto 18px;
    padding: 0.25in 0.30in 0.20in;
    background: #ffffff;
    page-break-after: always;
    break-after: page;
  }

  .sheet.last {
    page-break-after: auto;
    break-after: auto;
  }

  .sheet-head {
    width: 100%;
    border-collapse: collapse;
    border-bottom: 0.75pt solid #d8d6d0;
    margin-bottom: 4pt;
    font-size: 7pt;
    color: #666666;
    text-transform: uppercase;
    letter-spacing: 0.05em;
  }

  .sheet-head td {
    padding-bottom: 2.5pt;
  }

  .sheet-head .mid {
    text-align: center;
  }

  .sheet-head .right {
    text-align: right;
  }

  table.card-grid {
    width: 100%;
    border-collapse: collapse;
    table-layout: fixed;
  }

  td.cut-cell {
    width: 33.333%;
    height: 3.36in;
    border: 0.5pt dashed #bbbbbb;
    padding: 4pt;
    vertical-align: top;
  }

  /* Double-line charcoal frame echoing Core Modular Character Sheet */
  article.card {
    height: 3.24in;
    border: 1.1pt solid #585858;
    padding: 2pt;
    background: #ffffff;
  }

  .card-inner {
    height: 100%;
    border: 0.45pt solid #999999;
    padding: 4.5pt 5.5pt 3.5pt;
    position: relative;
    background: #ffffff;
  }

  table.card-top {
    width: 100%;
    border-collapse: collapse;
    margin-bottom: 2.5pt;
  }

  table.card-top td.subtype-cell {
    text-align: right;
    font-size: 5.8pt;
    font-weight: 700;
    color: #666666;
    letter-spacing: 0.06em;
    text-transform: uppercase;
  }

  .meta-pill {
    display: inline-block;
    font-size: 5.8pt;
    font-weight: 700;
    letter-spacing: 0.06em;
    text-transform: uppercase;
    background: #eceae4;
    color: #222222;
    border: 0.6pt solid #585858;
    padding: 0.8pt 3.5pt;
  }

  .card-title {
    font-size: 9pt;
    font-weight: 800;
    line-height: 1.15;
    color: #222222;
    text-align: center;
    background: #eceae4;
    border-top: 0.75pt solid #585858;
    border-bottom: 0.75pt solid #585858;
    padding: 2.5pt 3pt;
    margin-bottom: 3pt;
  }

  .req-line {
    font-size: 5.6pt;
    font-style: italic;
    color: #666666;
    text-align: center;
    margin-bottom: 2pt;
  }

  .path {
    border: 0.6pt solid #cccccc;
    padding: 3.2pt 4pt;
    margin-bottom: 3.5pt;
    background: #ffffff;
    min-height: 1.12in;
  }

  table.path-head {
    width: 100%;
    border-collapse: collapse;
    margin-bottom: 1.8pt;
  }

  table.path-head td {
    vertical-align: top;
  }

  table.path-head td.align-cell {
    text-align: right;
    width: 42pt;
  }

  .path-name {
    font-size: 7.4pt;
    font-weight: 800;
    line-height: 1.15;
    color: #222222;
  }

  .align-tag {
    display: inline-block;
    font-size: 5.4pt;
    font-weight: 800;
    letter-spacing: 0.06em;
    text-transform: uppercase;
    padding: 0.8pt 3pt;
    border: 0.7pt solid #585858;
    background: #ffffff;
    color: #222222;
  }

  .check-line {
    font-size: 5.6pt;
    font-weight: 700;
    color: #666666;
    margin-bottom: 1.5pt;
  }

  .hook-text {
    font-size: 6.2pt;
    line-height: 1.24;
    color: #2f2f2f;
    margin-bottom: 3pt;
  }

  .mods {
    line-height: 1.45;
  }

  .mod {
    display: inline-block;
    font-size: 5.6pt;
    font-weight: 700;
    line-height: 1.15;
    padding: 0.8pt 2.8pt;
    margin: 0 2pt 2pt 0;
    border: 0.65pt solid #585858;
    background: #f5f5f5;
    color: #222222;
  }

  .mod.phys {
    border-color: #9e3c3a;
    background: #fdf5f5;
    color: #6b2321;
  }

  .mod.ment {
    border-color: #4a6b8a;
    background: #f3f7fa;
    color: #274159;
  }

  .mod.emot {
    border-color: #c48a34;
    background: #fdf8ed;
    color: #7a5010;
  }

  .mod.neg {
    border-style: dashed;
  }

  .card-foot {
    position: absolute;
    right: 5pt;
    bottom: 2.5pt;
    font-size: 4.8pt;
    color: #888888;
    letter-spacing: 0.03em;
  }

  @page {
    size: letter portrait;
    margin: 0;
  }

  @media print {
    body {
      background: #ffffff;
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
          <strong>Beginnings — Printable Hook Cards</strong>
          <span style="color:#666666;margin-left:6px;">{{.CardCount}} cards · {{.PageCount}} US Letter pages (3×3)</span>
        </td>
        <td class="legend">
          <span class="mod phys">Physical</span>
          <span class="mod ment">Mental</span>
          <span class="mod emot">Emotional</span>
          <span class="mod neg">-1 Bane (dashed)</span>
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
        <td>Beginnings Story Hook Deck · {{.ActTag}}</td>
        <td class="mid">Cut on dashed lines · Ink-saving prototype</td>
        <td class="right">Page {{.Number}} / {{.Total}}</td>
      </tr>
    </table>
    <table class="card-grid">
      {{range .Rows}}
      <tr>
        {{range .}}
        <td class="cut-cell">
          <article class="card">
            <div class="card-inner">
              <table class="card-top">
                <tr>
                  <td><span class="meta-pill">{{.ActBadge}}</span></td>
                  <td class="subtype-cell">{{if .Subtype}}{{.Subtype}}{{end}}</td>
                </tr>
              </table>
              <h2 class="card-title">{{.Title}}</h2>
              {{if .Requirement}}<div class="req-line">Requires: {{.Requirement}}</div>{{end}}
              {{range .Paths}}
              <div class="path">
                <table class="path-head">
                  <tr>
                    <td><span class="path-name">{{.Name}}</span></td>
                    <td class="align-cell"><span class="align-tag">{{.Alignment}}</span></td>
                  </tr>
                </table>
                {{if .CheckLine}}<div class="check-line">Check: {{.CheckLine}}</div>{{end}}
                {{if .CharacterHook}}<p class="hook-text">{{.CharacterHook}}</p>{{end}}
                <div class="mods">
                  {{range .Modifiers}}<span class="mod {{.Category}}{{if .IsNeg}} neg{{end}}">{{.Label}}</span>{{end}}
                </div>
              </div>
              {{end}}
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
