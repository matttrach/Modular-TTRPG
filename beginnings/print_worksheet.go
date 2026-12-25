package beginnings

import (
	"html/template"
	"io"
	"sort"
)

type wsCard struct {
	PathA string
	PathB string
}

type wsSection struct {
	Title string
	Count int
	Cols  [][]wsCard
}

type wsPageData struct {
	Sections []wsSection
}

func buildWSSection(title string, cards []HookCard, numCols int) wsSection {
	sorted := make([]HookCard, len(cards))
	copy(sorted, cards)
	sort.SliceStable(sorted, func(i, j int) bool {
		if sorted[i].ID != sorted[j].ID {
			return sorted[i].ID < sorted[j].ID
		}
		return sorted[i].Title < sorted[j].Title
	})

	pairs := make([]wsCard, 0, len(sorted))
	pathCount := 0
	for _, c := range sorted {
		var a, b string
		if len(c.Paths) > 0 {
			a = c.Paths[0].Name
			pathCount++
		}
		if len(c.Paths) > 1 {
			b = c.Paths[1].Name
			pathCount++
		}
		pairs = append(pairs, wsCard{PathA: a, PathB: b})
	}

	cols := make([][]wsCard, numCols)
	perCol := (len(pairs) + numCols - 1) / numCols
	for col := 0; col < numCols; col++ {
		start := col * perCol
		if start >= len(pairs) {
			break
		}
		end := start + perCol
		if end > len(pairs) {
			end = len(pairs)
		}
		cols[col] = pairs[start:end]
	}

	return wsSection{
		Title: title,
		Count: pathCount,
		Cols:  cols,
	}
}

// RenderWorksheetHTML renders a 1-page US Letter printable checklist worksheet
// with all 216 path names (grouped by Act, 4 columns) and color-coded tally boxes
// for Status Pools, Attributes, Skills, and Alignment.
func buildWorksheetSections(cards []HookCard) []wsSection {
	var act1, act2, act3 []HookCard
	for _, c := range cards {
		switch c.Act {
		case ActI:
			act1 = append(act1, c)
		case ActII:
			act2 = append(act2, c)
		case ActIII:
			act3 = append(act3, c)
		}
	}

	const numCols = 4
	return []wsSection{
		buildWSSection("ACT I", act1, numCols),
		buildWSSection("ACT II", act2, numCols),
		buildWSSection("ACT III", act3, numCols),
	}
}

func RenderWorksheetHTML(w io.Writer, cards []HookCard) error {
	data := wsPageData{
		Sections: buildWorksheetSections(cards),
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
    margin: 0.22in 0.26in 0.20in 0.26in;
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
    font-size: 6.2pt;
    line-height: 1.05;
  }

  /* Header */
  table.ws-header {
    width: 100%;
    border-collapse: collapse;
    border-bottom: 1.4pt solid #2a2a2a;
    margin-bottom: 3.5pt;
  }

  table.ws-header td {
    vertical-align: bottom;
    padding: 0 0 3pt 0;
  }

  .ws-title {
    font-size: 13pt;
    font-weight: 800;
    letter-spacing: 0.08em;
    color: #1a1a1a;
    line-height: 1.02;
  }

  .ws-sub {
    font-size: 6.8pt;
    color: #4a4a4a;
    margin-top: 1.5pt;
  }

  .ws-player-cell {
    text-align: right;
    width: 215pt;
    font-size: 7.4pt;
    font-weight: 700;
    color: #2a2a2a;
  }

  .ws-line {
    display: inline-block;
    width: 126pt;
    border-bottom: 0.85pt solid #444444;
    margin-left: 3pt;
    height: 8pt;
  }

  /* Act Sections */
  .ws-section {
    margin-bottom: 2.8pt;
  }

  table.sec-bar {
    width: 100%;
    border-collapse: collapse;
    margin-bottom: 1.2pt;
  }

  table.sec-bar td {
    background: #f2f2f2;
    border-top: 0.85pt solid #333333;
    border-bottom: 0.85pt solid #333333;
    padding: 1.1pt 4pt;
    vertical-align: middle;
  }

  .sec-title {
    font-size: 7.2pt;
    font-weight: 800;
    letter-spacing: 0.07em;
    color: #1a1a1a;
  }

  .sec-meta {
    text-align: right;
    font-size: 6.2pt;
    font-weight: 600;
    color: #555555;
  }

  /* 4-Column Path Checklist */
  table.four-col {
    width: 100%;
    border-collapse: collapse;
    table-layout: fixed;
  }

  table.four-col > tbody > tr > td.ws-col {
    width: 25%;
    vertical-align: top;
    padding: 0 3pt;
  }

  table.four-col > tbody > tr > td.ws-col:first-child {
    padding: 0 4.5pt 0 0;
  }

  table.four-col > tbody > tr > td.ws-col:last-child {
    padding: 0 0 0 4.5pt;
  }

  table.card-pair {
    width: 100%;
    border-collapse: collapse;
    border-bottom: 0.65pt solid #c0c0c0;
    margin-bottom: 0;
  }

  table.card-pair tr.second td {
    border-top: 0.45pt dotted #e2e2e2;
  }

  table.card-pair td.cb-cell {
    width: 10.2pt;
    vertical-align: middle;
    padding: 0.5pt 0 0.5pt 0.2pt;
  }

  .checkbox {
    display: inline-block;
    width: 6.7pt;
    height: 6.7pt;
    border: 0.85pt solid #2f2f2f;
    border-radius: 0.8pt;
    background: #ffffff;
    vertical-align: middle;
  }

  table.card-pair td.name-cell {
    vertical-align: middle;
    padding: 0.55pt 0.5pt 0.55pt 0.3pt;
    font-size: 6.7pt;
    font-weight: 600;
    color: #1c1c1c;
    line-height: 1.0;
    white-space: nowrap;
  }

  /* Tally Section */
  .tally-header {
    margin-top: 3pt;
    margin-bottom: 2.5pt;
    border-top: 1.4pt solid #2a2a2a;
    border-bottom: 0.75pt solid #555555;
    background: #f2f2f2;
    padding: 2pt 5pt;
  }

  table.tally-head-tbl {
    width: 100%;
    border-collapse: collapse;
  }

  .tally-title {
    font-size: 7.8pt;
    font-weight: 800;
    letter-spacing: 0.07em;
    color: #1a1a1a;
  }

  .tally-hint {
    text-align: right;
    font-size: 6.3pt;
    color: #4a4a4a;
  }

  table.tally-cols {
    width: 100%;
    border-collapse: collapse;
    table-layout: fixed;
    margin-bottom: 3pt;
  }

  table.tally-cols > tbody > tr > td.t-col {
    width: 33.33%;
    vertical-align: top;
    padding: 0 2.5pt;
  }

  table.tally-cols > tbody > tr > td.t-col:first-child {
    padding: 0 4pt 0 0;
  }

  table.tally-cols > tbody > tr > td.t-col:last-child {
    padding: 0 0 0 4pt;
  }

  .t-group {
    border: 1pt solid #555555;
    border-radius: 3pt;
    
  }

  .t-group.phys { border-color: #9e3c3a; }
  .t-group.ment { border-color: #4a6b8a; }
  .t-group.emot { border-color: #c48a34; }

  .t-group-head {
    font-size: 7.2pt;
    font-weight: 800;
    letter-spacing: 0.07em;
    text-align: center;
    padding: 2pt 3pt;
    border-bottom: 0.8pt solid #888888;
  }

  .phys .t-group-head { background: #f5e6e5; color: #7e2826; border-bottom-color: #c89a99; }
  .ment .t-group-head { background: #e8f0f6; color: #314d68; border-bottom-color: #9fb5ca; }
  .emot .t-group-head { background: #faf1df; color: #8c5f18; border-bottom-color: #d9bd8a; }

  table.t-grid {
    width: 100%;
    border-collapse: collapse;
    table-layout: fixed;
  }

  table.t-grid td {
    border-right: 0.6pt solid #cccccc;
    border-bottom: 0.6pt solid #cccccc;
    padding: 2pt 3pt 1.5pt 3pt;
    vertical-align: top;
    background: #ffffff;
  }

  table.t-grid td:last-child {
    border-right: none;
  }

  table.t-grid tr.last-row td {
    border-bottom: none;
  }

  .t-subhead td {
    background: #fafafa;
    font-size: 5.7pt;
    font-weight: 700;
    letter-spacing: 0.05em;
    color: #555555;
    padding: 1.2pt 3pt;
    border-bottom: 0.6pt solid #d0d0d0;
  }

  .t-label {
    font-size: 6.4pt;
    font-weight: 800;
    color: #222222;
    line-height: 1.05;
  }

  .phys .t-label { color: #7e2826; }
  .ment .t-label { color: #314d68; }
  .emot .t-label { color: #8c5f18; }

  .t-base {
    font-size: 5.4pt;
    font-weight: 400;
    color: #666666;
    float: right;
  }

  .t-box-pool {
    height: 26pt;
  }

  .t-box-attr {
    height: 28pt;
  }

  .t-box-skill {
    height: 25pt;
  }

  .t-sign {
    font-size: 5.5pt;
    color: #999999;
    margin-top: 1pt;
  }

  /* Alignment Strip */
  .align-group {
    border: 1pt solid #444444;
    border-radius: 3pt;
    
  }

  table.align-tbl {
    width: 100%;
    border-collapse: collapse;
    table-layout: fixed;
  }

  table.align-tbl td {
    width: 25%;
    border-right: 0.6pt solid #cccccc;
    padding: 2pt 4pt 2pt 4pt;
    vertical-align: top;
    height: 31pt;
  }

  table.align-tbl td:last-child {
    border-right: none;
  }

  .align-head {
    background: #ededed;
    font-size: 6.6pt;
    font-weight: 800;
    letter-spacing: 0.06em;
    color: #2a2a2a;
    padding: 1.6pt 5pt;
    border-bottom: 0.7pt solid #b8b8b8;
  }

  .align-lbl {
    font-size: 6.8pt;
    font-weight: 800;
    color: #222222;
  }
</style>
</head>
<body>
  <table class="ws-header">
    <tr>
      <td>
        <div class="ws-title">BEGINNINGS WORKSHEET</div>
        <div class="ws-sub">Check each path taken; tally bonuses below. Hand a copy to your GM to look up hooks.</div>
      </td>
      <td class="ws-player-cell">Player / Character:<span class="ws-line"></span></td>
    </tr>
  </table>

  {{range .Sections}}
  <div class="ws-section">
    <table class="sec-bar">
      <tr>
        <td class="sec-title">{{.Title}}</td>
        <td class="sec-meta">{{.Count}} paths</td>
      </tr>
    </table>
    <table class="four-col">
      <tr>
        {{range .Cols}}
        <td class="ws-col">
          {{range .}}
          <table class="card-pair">
            <tr>
              <td class="cb-cell"><span class="checkbox"></span></td>
              <td class="name-cell">{{.PathA}}</td>
            </tr>
            <tr class="second">
              <td class="cb-cell"><span class="checkbox"></span></td>
              <td class="name-cell">{{.PathB}}</td>
            </tr>
          </table>
          {{end}}
        </td>
        {{end}}
      </tr>
    </table>
  </div>
  {{end}}

  <div class="tally-header">
    <table class="tally-head-tbl">
      <tr>
        <td class="tally-title">TALLY TRACKER</td>
        <td class="tally-hint">Mark tally lines (+ / &minus;) from each path you checked above</td>
      </tr>
    </table>
  </div>

  <table class="tally-cols">
    <tr>
      <!-- PHYSICAL -->
      <td class="t-col">
        <div class="t-group phys">
          <div class="t-group-head">PHYSICAL</div>
          <table class="t-grid">
            <tr class="t-subhead"><td colspan="3">STATUS POOL (BASE 10)</td></tr>
            <tr>
              <td colspan="3" class="t-box-pool">
                <div class="t-label">Body <span class="t-base">base 10</span></div>
                <div class="t-sign">+ / &minus;</div>
              </td>
            </tr>
            <tr class="t-subhead"><td colspan="3">ATTRIBUTES (BASE 10)</td></tr>
            <tr>
              <td class="t-box-attr"><div class="t-label">STR</div><div class="t-sign">+ / &minus;</div></td>
              <td class="t-box-attr"><div class="t-label">DEX</div><div class="t-sign">+ / &minus;</div></td>
              <td class="t-box-attr"><div class="t-label">END</div><div class="t-sign">+ / &minus;</div></td>
            </tr>
            <tr class="t-subhead"><td colspan="3">SKILLS (BASE 0)</td></tr>
            <tr>
              <td class="t-box-skill"><div class="t-label">Melee</div></td>
              <td class="t-box-skill"><div class="t-label">Athletics</div></td>
              <td class="t-box-skill"><div class="t-label">Aim</div></td>
            </tr>
            <tr class="last-row">
              <td class="t-box-skill"><div class="t-label">Acrobatics</div></td>
              <td class="t-box-skill"><div class="t-label">Fortitude</div></td>
              <td class="t-box-skill"><div class="t-label">Exertion</div></td>
            </tr>
          </table>
        </div>
      </td>

      <!-- MENTAL -->
      <td class="t-col">
        <div class="t-group ment">
          <div class="t-group-head">MENTAL</div>
          <table class="t-grid">
            <tr class="t-subhead"><td colspan="3">STATUS POOL (BASE 10)</td></tr>
            <tr>
              <td colspan="3" class="t-box-pool">
                <div class="t-label">Mind <span class="t-base">base 10</span></div>
                <div class="t-sign">+ / &minus;</div>
              </td>
            </tr>
            <tr class="t-subhead"><td colspan="3">ATTRIBUTES (BASE 10)</td></tr>
            <tr>
              <td class="t-box-attr"><div class="t-label">INT</div><div class="t-sign">+ / &minus;</div></td>
              <td class="t-box-attr"><div class="t-label">WIT</div><div class="t-sign">+ / &minus;</div></td>
              <td class="t-box-attr"><div class="t-label">RES</div><div class="t-sign">+ / &minus;</div></td>
            </tr>
            <tr class="t-subhead"><td colspan="3">SKILLS (BASE 0)</td></tr>
            <tr>
              <td class="t-box-skill"><div class="t-label">Arcana</div></td>
              <td class="t-box-skill"><div class="t-label">Tinkering</div></td>
              <td class="t-box-skill"><div class="t-label">Perception</div></td>
            </tr>
            <tr class="last-row">
              <td class="t-box-skill"><div class="t-label">Deduction</div></td>
              <td class="t-box-skill"><div class="t-label">Focus</div></td>
              <td class="t-box-skill"><div class="t-label">Composure</div></td>
            </tr>
          </table>
        </div>
      </td>

      <!-- EMOTIONAL -->
      <td class="t-col">
        <div class="t-group emot">
          <div class="t-group-head">EMOTIONAL</div>
          <table class="t-grid">
            <tr class="t-subhead"><td colspan="3">STATUS POOL (BASE 10)</td></tr>
            <tr>
              <td colspan="3" class="t-box-pool">
                <div class="t-label">Emotion <span class="t-base">base 10</span></div>
                <div class="t-sign">+ / &minus;</div>
              </td>
            </tr>
            <tr class="t-subhead"><td colspan="3">ATTRIBUTES (BASE 10)</td></tr>
            <tr>
              <td class="t-box-attr"><div class="t-label">CHA</div><div class="t-sign">+ / &minus;</div></td>
              <td class="t-box-attr"><div class="t-label">EMP</div><div class="t-sign">+ / &minus;</div></td>
              <td class="t-box-attr"><div class="t-label">PRE</div><div class="t-sign">+ / &minus;</div></td>
            </tr>
            <tr class="t-subhead"><td colspan="3">SKILLS (BASE 0)</td></tr>
            <tr>
              <td class="t-box-skill"><div class="t-label">Persuasion</div></td>
              <td class="t-box-skill"><div class="t-label">Leadership</div></td>
              <td class="t-box-skill"><div class="t-label">Insight</div></td>
            </tr>
            <tr class="last-row">
              <td class="t-box-skill"><div class="t-label">Streetwise</div></td>
              <td class="t-box-skill"><div class="t-label">Intimidation</div></td>
              <td class="t-box-skill"><div class="t-label">Deception</div></td>
            </tr>
          </table>
        </div>
      </td>
    </tr>
  </table>

  <div class="align-group">
    <div class="align-head">ALIGNMENT <span style="font-weight:400; color:#555555; letter-spacing:0.02em;">(base 0 &mdash; tally marks)</span></div>
    <table class="align-tbl">
      <tr>
        <td><div class="align-lbl">Law</div></td>
        <td><div class="align-lbl">Chaos</div></td>
        <td><div class="align-lbl">Good</div></td>
        <td><div class="align-lbl">Evil</div></td>
      </tr>
    </table>
  </div>
</body>
</html>
`
