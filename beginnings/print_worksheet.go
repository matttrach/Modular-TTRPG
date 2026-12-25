package beginnings

import (
	"fmt"
	"html/template"
	"io"
	"sort"
	"strings"
)

type worksheetPath struct {
	Name string
	Mods string
}

type worksheetCard struct {
	Paths []worksheetPath
}

type worksheetSection struct {
	Title    string
	Count    int
	LeftCol  []worksheetCard
	RightCol []worksheetCard
}

type worksheetPage struct {
	IsFirst   bool
	PageTitle string
	Sections  []worksheetSection
}

type worksheetData struct {
	Pages []worksheetPage
}

func formatWorksheetMods(p HookPath) string {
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

	parts := make([]string, 0, len(sortedMods)+1)
	for _, m := range sortedMods {
		sign := "+"
		if m.Delta < 0 {
			sign = ""
		}
		parts = append(parts, fmt.Sprintf("%s%d %s", sign, m.Delta, displayTarget(m.Target)))
	}
	if p.Alignment != "" {
		parts = append(parts, fmt.Sprintf("+1 %s", string(p.Alignment)))
	}
	return strings.Join(parts, " · ")
}

func buildWorksheetSection(title string, cards []HookCard) worksheetSection {
	sorted := make([]HookCard, len(cards))
	copy(sorted, cards)
	sort.SliceStable(sorted, func(i, j int) bool {
		if sorted[i].ID != sorted[j].ID {
			return sorted[i].ID < sorted[j].ID
		}
		return sorted[i].Title < sorted[j].Title
	})

	wcards := make([]worksheetCard, 0, len(sorted))
	pathCount := 0
	for _, c := range sorted {
		paths := make([]worksheetPath, 0, len(c.Paths))
		for _, p := range c.Paths {
			paths = append(paths, worksheetPath{
				Name: p.Name,
				Mods: formatWorksheetMods(p),
			})
			pathCount++
		}
		wcards = append(wcards, worksheetCard{Paths: paths})
	}

	mid := (len(wcards) + 1) / 2
	return worksheetSection{
		Title:    title,
		Count:    pathCount,
		LeftCol:  wcards[:mid],
		RightCol: wcards[mid:],
	}
}

// RenderWorksheetHTML renders an ink-saving, 3-page US Letter checklist worksheet
// containing every path across all HookCards (name + exact modifiers only).
func RenderWorksheetHTML(w io.Writer, cards []HookCard) error {
	var act1Origin, act1Events, act2, act3 []HookCard
	for _, c := range cards {
		switch c.Act {
		case ActI:
			if isHeritageOriginCard(c) {
				act1Origin = append(act1Origin, c)
			} else {
				act1Events = append(act1Events, c)
			}
		case ActII:
			act2 = append(act2, c)
		case ActIII:
			act3 = append(act3, c)
		}
	}

	data := worksheetData{
		Pages: []worksheetPage{
			{
				IsFirst: true,
				Sections: []worksheetSection{
					buildWorksheetSection("ACT I — ORIGIN", act1Origin),
					buildWorksheetSection("ACT I — EVENTS", act1Events),
				},
			},
			{
				IsFirst:   false,
				PageTitle: "ACT II",
				Sections: []worksheetSection{
					buildWorksheetSection("ACT II", act2),
				},
			},
			{
				IsFirst:   false,
				PageTitle: "ACT III",
				Sections: []worksheetSection{
					buildWorksheetSection("ACT III", act3),
				},
			},
		},
	}

	tmpl, err := template.New("worksheet").Parse(worksheetTemplateHTML)
	if err != nil {
		return err
	}
	return tmpl.Execute(w, data)
}

const worksheetTemplateHTML = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>Beginnings Worksheet</title>
<style>
  @page {
    size: letter portrait;
    margin: 0.28in 0.34in 0.26in 0.34in;
  }

  * {
    box-sizing: border-box;
    margin: 0;
    padding: 0;
  }

  body {
    font-family: "Liberation Sans", "DejaVu Sans", Arial, Helvetica, sans-serif;
    color: #1c1c1c;
    background: #ffffff;
    font-size: 7.8pt;
    line-height: 1.18;
  }

  .sheet-page {
    page-break-after: always;
    break-after: page;
  }

  .sheet-page:last-child {
    page-break-after: auto;
    break-after: auto;
  }

  /* Page 1 Header */
  table.ws-header {
    width: 100%;
    border-collapse: collapse;
    border-bottom: 1.6pt solid #2a2a2a;
    padding-bottom: 4pt;
    margin-bottom: 5pt;
  }

  table.ws-header td {
    vertical-align: bottom;
    padding: 0 0 5pt 0;
  }

  .ws-title {
    font-size: 14.5pt;
    font-weight: 800;
    letter-spacing: 0.08em;
    color: #1a1a1a;
    line-height: 1.05;
  }

  .ws-sub {
    font-size: 7.6pt;
    color: #4a4a4a;
    margin-top: 2pt;
  }

  .ws-player-cell {
    text-align: right;
    width: 220pt;
    font-size: 8.2pt;
    font-weight: 700;
    color: #2a2a2a;
  }

  .ws-line {
    display: inline-block;
    width: 128pt;
    border-bottom: 0.9pt solid #444444;
    margin-left: 4pt;
    height: 10pt;
  }

  /* Continuation Page Header */
  table.ws-cont-header {
    width: 100%;
    border-collapse: collapse;
    border-bottom: 1.2pt solid #2a2a2a;
    margin-bottom: 5pt;
  }

  table.ws-cont-header td {
    padding: 0 0 4pt 0;
    vertical-align: bottom;
  }

  .ws-cont-title {
    font-size: 11pt;
    font-weight: 800;
    letter-spacing: 0.08em;
    color: #1a1a1a;
  }

  .ws-cont-player {
    text-align: right;
    font-size: 7.6pt;
    color: #555555;
  }

  .ws-cont-line {
    display: inline-block;
    width: 110pt;
    border-bottom: 0.75pt solid #666666;
    margin-left: 4pt;
  }

  /* Section Banner */
  .ws-section {
    margin-bottom: 6pt;
  }

  table.sec-bar {
    width: 100%;
    border-collapse: collapse;
    margin-bottom: 4pt;
  }

  table.sec-bar td {
    background: #f2f2f2;
    border-top: 1pt solid #333333;
    border-bottom: 1pt solid #333333;
    padding: 2.2pt 5pt;
    vertical-align: middle;
  }

  .sec-title {
    font-size: 9pt;
    font-weight: 800;
    letter-spacing: 0.07em;
    color: #1a1a1a;
  }

  .sec-meta {
    text-align: right;
    font-size: 7.4pt;
    font-weight: 600;
    color: #555555;
  }

  /* Two-Column Checklist Layout */
  table.two-col {
    width: 100%;
    border-collapse: collapse;
    table-layout: fixed;
  }

  table.two-col > tbody > tr > td.col-left {
    width: 50%;
    vertical-align: top;
    padding: 0 6pt 0 0;
  }

  table.two-col > tbody > tr > td.col-right {
    width: 50%;
    vertical-align: top;
    padding: 0 0 0 6pt;
  }

  /* Card Pair Table */
  table.card-pair {
    width: 100%;
    border-collapse: collapse;
    border-bottom: 0.8pt solid #b8b8b8;
    margin-bottom: 0.4pt;
    page-break-inside: avoid;
    break-inside: avoid;
  }

  table.card-pair tr.path-row + tr.path-row td {
    border-top: 0.5pt dotted #dcdcdc;
  }

  table.card-pair td.cb-cell {
    width: 14.5pt;
    vertical-align: top;
    padding: 1.7pt 0 1.4pt 0.5pt;
  }

  .checkbox {
    display: inline-block;
    width: 9pt;
    height: 9pt;
    border: 1pt solid #2f2f2f;
    border-radius: 1pt;
    background: #ffffff;
    margin-top: 1pt;
  }

  table.card-pair td.text-cell {
    vertical-align: top;
    padding: 1.3pt 1.5pt 1.3pt 0.5pt;
  }

  .path-name {
    font-size: 7.4pt;
    font-weight: 700;
    color: #181818;
    line-height: 1.06;
  }

  .path-mods {
    font-size: 6.2pt;
    font-weight: 400;
    color: #444444;
    line-height: 1.06;
    margin-top: 0.4pt;
  }
</style>
</head>
<body>
{{range .Pages}}
<div class="sheet-page">
  {{if .IsFirst}}
  <table class="ws-header">
    <tr>
      <td>
        <div class="ws-title">BEGINNINGS WORKSHEET</div>
        <div class="ws-sub">Check each path taken &mdash; no writing required. Hand a copy to your GM to look up matching hooks.</div>
      </td>
      <td class="ws-player-cell">Player / Character:<span class="ws-line"></span></td>
    </tr>
  </table>
  {{else}}
  <table class="ws-cont-header">
    <tr>
      <td><span class="ws-cont-title">BEGINNINGS WORKSHEET &mdash; {{.PageTitle}}</span></td>
      <td class="ws-cont-player">Player / Character:<span class="ws-cont-line"></span></td>
    </tr>
  </table>
  {{end}}

  {{range .Sections}}
  <div class="ws-section">
    <table class="sec-bar">
      <tr>
        <td class="sec-title">{{.Title}}</td>
        <td class="sec-meta">{{.Count}} paths</td>
      </tr>
    </table>
    <table class="two-col">
      <tr>
        <td class="col-left">
          {{range .LeftCol}}
          <table class="card-pair">
            {{range .Paths}}
            <tr class="path-row">
              <td class="cb-cell"><span class="checkbox"></span></td>
              <td class="text-cell">
                <div class="path-name">{{.Name}}</div>
                <div class="path-mods">{{.Mods}}</div>
              </td>
            </tr>
            {{end}}
          </table>
          {{end}}
        </td>
        <td class="col-right">
          {{range .RightCol}}
          <table class="card-pair">
            {{range .Paths}}
            <tr class="path-row">
              <td class="cb-cell"><span class="checkbox"></span></td>
              <td class="text-cell">
                <div class="path-name">{{.Name}}</div>
                <div class="path-mods">{{.Mods}}</div>
              </td>
            </tr>
            {{end}}
          </table>
          {{end}}
        </td>
      </tr>
    </table>
  </div>
  {{end}}
</div>
{{end}}
</body>
</html>
`
