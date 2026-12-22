package beginnings

import (
	"fmt"
	"html/template"
	"io"
	"sort"
	"strings"
)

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
	Cards  []printCard
}

type printData struct {
	CardCount int
	PageCount int
	Pages     []printPage
}

// RenderPrintableHTML renders a clean, ink-saving, US Letter 3x3 printable HTML
// sheet for all supplied HookCards, matching docs/character-sheet.png's visual style.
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

	const perPage = 9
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
			var mods []printMod
			for _, m := range p.Modifiers {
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
		pages = append(pages, printPage{
			Number: len(pages) + 1,
			Total:  totalPages,
			ActTag: actTag,
			Cards:  slice,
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
  :root {
    --ink: #222222;
    --charcoal: #585858;
    --muted: #666666;
    --banner-bg: #eceae4;
    --cut-line: #bbbbbb;
    /* Character sheet palette: Crimson (Physical), Slate Blue (Mental), Gold (Emotional) */
    --phys-border: #9e3c3a;
    --phys-bg: #fdf5f5;
    --phys-text: #6b2321;
    --ment-border: #4a6b8a;
    --ment-bg: #f3f7fa;
    --ment-text: #274159;
    --emot-border: #c48a34;
    --emot-bg: #fdf8ed;
    --emot-text: #7a5010;
  }

  * {
    box-sizing: border-box;
    margin: 0;
    padding: 0;
  }

  body {
    font-family: "Trebuchet MS", "Segoe UI", system-ui, -apple-system, sans-serif;
    background: #f4f3ef;
    color: var(--ink);
    -webkit-print-color-adjust: exact;
    print-color-adjust: exact;
  }

  .toolbar {
    max-width: 8.5in;
    margin: 16px auto 12px;
    padding: 10px 14px;
    background: #ffffff;
    border: 1px solid #d4d1c9;
    border-radius: 6px;
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    font-size: 13px;
  }

  .toolbar strong {
    font-size: 14px;
  }

  .toolbar .legend {
    display: flex;
    gap: 8px;
    align-items: center;
    font-size: 11px;
    color: var(--muted);
  }

  .toolbar button {
    background: #2b2b2b;
    color: #fff;
    border: none;
    border-radius: 4px;
    padding: 6px 14px;
    font-size: 12px;
    font-weight: 700;
    cursor: pointer;
    letter-spacing: 0.03em;
  }

  .toolbar button:hover {
    background: #444;
  }

  .sheet {
    width: 8.5in;
    height: 11in;
    margin: 0 auto 20px;
    padding: 0.28in 0.35in 0.25in;
    background: #ffffff;
    box-shadow: 0 2px 8px rgba(0, 0, 0, 0.12);
    display: flex;
    flex-direction: column;
    page-break-after: always;
    break-after: page;
  }

  .sheet:last-of-type {
    page-break-after: auto;
    break-after: auto;
  }

  .sheet-head {
    display: flex;
    justify-content: space-between;
    align-items: center;
    font-size: 7.5pt;
    color: var(--muted);
    letter-spacing: 0.06em;
    text-transform: uppercase;
    border-bottom: 0.75pt solid #d8d6d0;
    padding-bottom: 3pt;
    margin-bottom: 5pt;
  }

  .grid {
    flex: 1;
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    grid-template-rows: repeat(3, 1fr);
    gap: 0;
  }

  .cut-cell {
    border: 0.5pt dashed var(--cut-line);
    padding: 4pt;
    display: flex;
  }

  /* Notched double-line charcoal frame echoing Core Modular Character Sheet */
  .card {
    position: relative;
    flex: 1;
    background: #ffffff;
    border: 1.1pt solid var(--charcoal);
    outline: 0.45pt solid #999999;
    outline-offset: -2.5pt;
    padding: 5.5pt 6.5pt 4.5pt;
    display: flex;
    flex-direction: column;
    overflow: hidden;
    clip-path: polygon(
      6pt 0, calc(100% - 6pt) 0, 100% 6pt,
      100% calc(100% - 6pt), calc(100% - 6pt) 100%,
      6pt 100%, 0 calc(100% - 6pt), 0 6pt
    );
  }

  .card-top {
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 3pt;
    margin-bottom: 2.5pt;
  }

  .meta-pill {
    font-size: 6pt;
    font-weight: 700;
    letter-spacing: 0.07em;
    text-transform: uppercase;
    background: var(--banner-bg);
    color: var(--ink);
    border: 0.6pt solid var(--charcoal);
    padding: 0.8pt 4pt;
    border-radius: 2pt;
    white-space: nowrap;
  }

  .subtype-text {
    font-size: 5.8pt;
    font-weight: 700;
    letter-spacing: 0.07em;
    color: var(--muted);
    text-transform: uppercase;
  }

  .card-title {
    font-size: 9.2pt;
    font-weight: 800;
    line-height: 1.12;
    color: var(--ink);
    text-align: center;
    background: var(--banner-bg);
    border-top: 0.75pt solid var(--charcoal);
    border-bottom: 0.75pt solid var(--charcoal);
    padding: 2.5pt 3pt;
    margin: 0 0 2.5pt;
  }

  .req-line {
    font-size: 5.8pt;
    font-style: italic;
    color: var(--muted);
    text-align: center;
    margin-bottom: 2pt;
  }

  .paths {
    flex: 1;
    display: flex;
    flex-direction: column;
    justify-content: space-between;
    gap: 3.5pt;
  }

  .path {
    flex: 1;
    display: flex;
    flex-direction: column;
    border: 0.6pt solid #cccccc;
    border-radius: 2.5pt;
    padding: 3.5pt 4.5pt;
    background: #ffffff;
  }

  .path-head {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    gap: 3pt;
    margin-bottom: 2pt;
  }

  .path-name {
    font-size: 7.4pt;
    font-weight: 800;
    line-height: 1.15;
    color: var(--ink);
  }

  .align-tag {
    font-size: 5.6pt;
    font-weight: 800;
    letter-spacing: 0.07em;
    text-transform: uppercase;
    padding: 0.8pt 3.5pt;
    border: 0.75pt solid var(--charcoal);
    border-radius: 2pt;
    background: #ffffff;
    color: var(--ink);
    white-space: nowrap;
    flex-shrink: 0;
  }

  .check-line {
    font-size: 5.8pt;
    font-weight: 700;
    color: var(--muted);
    margin-bottom: 1.5pt;
  }

  .hook-text {
    font-size: 6.35pt;
    line-height: 1.24;
    color: #2f2f2f;
    flex: 1;
    margin-bottom: 3pt;
  }

  .mods {
    display: flex;
    flex-wrap: wrap;
    gap: 2pt;
    margin-top: auto;
  }

  .mod {
    font-size: 5.85pt;
    font-weight: 700;
    line-height: 1.1;
    padding: 1pt 3.2pt;
    border-radius: 2pt;
    border: 0.65pt solid var(--charcoal);
    background: #f5f5f5;
    color: var(--ink);
    white-space: nowrap;
  }

  .mod.phys {
    border-color: var(--phys-border);
    background: var(--phys-bg);
    color: var(--phys-text);
  }

  .mod.ment {
    border-color: var(--ment-border);
    background: var(--ment-bg);
    color: var(--ment-text);
  }

  .mod.emot {
    border-color: var(--emot-border);
    background: var(--emot-bg);
    color: var(--emot-text);
  }

  .mod.neg {
    border-style: dashed;
  }

  .card-foot {
    margin-top: 2pt;
    text-align: right;
    font-size: 5pt;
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
      box-shadow: none;
    }
  }
</style>
</head>
<body>
  <div class="toolbar">
    <div>
      <strong>Beginnings — Printable Hook Cards</strong>
      <span style="color:#666;margin-left:6px;">{{.CardCount}} cards · {{.PageCount}} US Letter pages (3×3)</span>
    </div>
    <div class="legend">
      <span class="mod phys">Physical</span>
      <span class="mod ment">Mental</span>
      <span class="mod emot">Emotional</span>
      <span class="mod neg">-1 Bane (dashed)</span>
    </div>
    <button type="button" onclick="window.print()">Print Cards</button>
  </div>

  {{range .Pages}}
  <section class="sheet">
    <div class="sheet-head">
      <span>Beginnings Story Hook Deck · {{.ActTag}}</span>
      <span>Cut on dashed lines · Ink-saving prototype</span>
      <span>Page {{.Number}} / {{.Total}}</span>
    </div>
    <div class="grid">
      {{range .Cards}}
      <div class="cut-cell">
        <article class="card">
          <div class="card-top">
            <span class="meta-pill">{{.ActBadge}}</span>
            {{if .Subtype}}<span class="subtype-text">{{.Subtype}}</span>{{end}}
          </div>
          <h2 class="card-title">{{.Title}}</h2>
          {{if .Requirement}}<div class="req-line">Requires: {{.Requirement}}</div>{{end}}
          <div class="paths">
            {{range .Paths}}
            <div class="path">
              <div class="path-head">
                <span class="path-name">{{.Name}}</span>
                <span class="align-tag">{{.Alignment}}</span>
              </div>
              {{if .CheckLine}}<div class="check-line">Check: {{.CheckLine}}</div>{{end}}
              {{if .CharacterHook}}<p class="hook-text">{{.CharacterHook}}</p>{{end}}
              <div class="mods">
                {{range .Modifiers}}<span class="mod {{.Category}}{{if .IsNeg}} neg{{end}}">{{.Label}}</span>{{end}}
              </div>
            </div>
            {{end}}
          </div>
          {{if .ID}}<div class="card-foot">{{.ID}}</div>{{end}}
        </article>
      </div>
      {{end}}
    </div>
  </section>
  {{end}}
</body>
</html>
`))
