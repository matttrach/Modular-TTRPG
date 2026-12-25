package beginnings

import (
	"html/template"
	"io"
)

type sheetSkill struct {
	Label    string
	Category string // "phys", "ment", "emot"
}

type sheetData struct {
	LeftSkills  []sheetSkill
	RightSkills []sheetSkill
}

// RenderCharacterSheetHTML renders a crisp, vector-sharp, ink-saving 1-page
// US Letter Core Modular Character Sheet faithfully matching
// docs/character-sheet.png and docs/character-sheet.md.
// Uses WeasyPrint 61-safe HTML tables only.
func RenderCharacterSheetHTML(w io.Writer) error {
	data := sheetData{
		LeftSkills: []sheetSkill{
			{"MELEE (STR)", "phys"},
			{"ATHLETICS (STR)", "phys"},
			{"AIM (DEX)", "phys"},
			{"ACROBATICS (DEX)", "phys"},
			{"FORTITUDE (END)", "phys"},
			{"EXERTION (END)", "phys"},
			{"ARCANA (INT)", "ment"},
			{"TINKERING (INT)", "ment"},
			{"PERCEPTION (WIT)", "ment"},
		},
		RightSkills: []sheetSkill{
			{"DEDUCTION (WIT)", "ment"},
			{"FOCUS (RES)", "ment"},
			{"COMPOSURE (RES)", "ment"},
			{"PERSUASION (CHA)", "emot"},
			{"LEADERSHIP (CHA)", "emot"},
			{"INSIGHT (EMP)", "emot"},
			{"STREETWISE (EMP)", "emot"},
			{"INTIMIDATION (PRE)", "emot"},
			{"DECEPTION (PRE)", "emot"},
		},
	}
	return sheetTmpl.Execute(w, data)
}

var sheetTmpl = template.Must(template.New("character_sheet").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>Core Modular Character Sheet</title>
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
    color: #1f1f1f;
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
    width: 110px;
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
    padding: 7.5mm 9mm;
    position: relative;
    background: #ffffff;
    overflow: hidden;
  }

  .frame {
    width: 100%;
    height: 264.4mm;
    border: 1.3pt solid #585858;
    padding: 2.2pt;
    background: #ffffff;
  }

  .frame-inner {
    height: 100%;
    border: 0.5pt solid #888888;
    padding: 7pt 10pt 8pt;
    background: #ffffff;
  }

  /* Ribbon-style Title Banner */
  .banner {
    text-align: center;
    background: #f3f2ee;
    border-top: 1.4pt solid #3e3e3e;
    border-bottom: 1.4pt solid #3e3e3e;
    border-left: 1pt solid #585858;
    border-right: 1pt solid #585858;
    padding: 7pt 12pt;
    margin: 0 18pt 6.5pt;
  }

  .banner h1 {
    font-size: 18pt;
    font-weight: 800;
    letter-spacing: 0.06em;
    color: #161616;
    text-transform: uppercase;
    margin: 0;
  }

  /* Top Metadata Block */
  table.meta-top {
    width: 100%;
    border-collapse: collapse;
    margin-bottom: 5.5pt;
    table-layout: fixed;
  }

  table.meta-top td {
    vertical-align: top;
    padding: 0;
  }

  .meta-line-row {
    width: 100%;
    border-collapse: collapse;
    margin-bottom: 9pt;
  }

  .meta-line-row td.lbl {
    white-space: nowrap;
    width: 1%;
    padding-right: 5pt;
    font-size: 9pt;
    font-weight: 800;
    letter-spacing: 0.03em;
    color: #1f1f1f;
    vertical-align: bottom;
    padding-bottom: 1pt;
  }

  .meta-line-row td.line {
    border-bottom: 1pt solid #444444;
    height: 16pt;
  }

  table.level-tbl {
    border-collapse: collapse;
    margin: 0 auto;
  }

  table.level-tbl td.lbl {
    font-size: 9pt;
    font-weight: 800;
    padding-right: 5pt;
    vertical-align: middle;
  }

  .level-box {
    width: 30pt;
    height: 22pt;
    border: 1pt solid #585858;
    background: #ffffff;
  }

  .align-heading {
    font-size: 9pt;
    font-weight: 800;
    letter-spacing: 0.03em;
    margin-bottom: 2pt;
    color: #1f1f1f;
  }

  table.align-tbl {
    width: 100%;
    border-collapse: separate;
    border-spacing: 0 3pt;
  }

  table.align-tbl td {
    border: 0.9pt solid #585858;
    background: #ffffff;
    height: 16pt;
    padding: 1pt 4pt;
    vertical-align: top;
  }

  table.align-tbl td.gap-col {
    border: none;
    background: transparent;
    width: 4pt;
    padding: 0;
  }

  table.align-tbl td.score-col {
    width: 34pt;
  }

  .tiny-lbl {
    font-size: 5.8pt;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    color: #555555;
    display: block;
  }

  /* Section Divider Banner */
  .sec-banner {
    width: 100%;
    border-collapse: collapse;
    margin: 4pt 0 4.5pt;
  }

  .sec-banner td.rule-cell {
    vertical-align: middle;
    padding: 0;
  }

  .sec-rule {
    border-top: 0.9pt solid #777777;
    border-bottom: 0.9pt solid #777777;
    height: 2.5pt;
  }

  .sec-banner td.pill-cell {
    width: 1%;
    white-space: nowrap;
    padding: 0 6pt;
    vertical-align: middle;
  }

  .sec-pill {
    display: inline-block;
    text-align: center;
    background: #ecebe7;
    border: 1pt solid #585858;
    padding: 2.5pt 14pt 2pt;
  }

  .sec-pill-title {
    font-size: 10.5pt;
    font-weight: 800;
    letter-spacing: 0.06em;
    text-transform: uppercase;
    color: #1a1a1a;
    line-height: 1.08;
  }

  .sec-pill-sub {
    font-size: 6.8pt;
    font-weight: 700;
    letter-spacing: 0.04em;
    color: #444444;
    margin-top: 1pt;
  }

  /* 3-Column Pools & Attributes */
  table.three-col {
    width: 100%;
    border-collapse: collapse;
    table-layout: fixed;
    margin-bottom: 6pt;
  }

  table.three-col td.col-cell {
    vertical-align: top;
    padding: 0 2.67pt;
  }

  table.three-col td.col-cell:first-child {
    padding: 0 5.33pt 0 0;
  }

  table.three-col td.col-cell:last-child {
    padding: 0 0 0 5.33pt;
  }

  .cat-card {
    border: 1.2pt solid #585858;
    border-radius: 5pt;
    overflow: hidden;
    background: #ffffff;
  }

  .cat-card.phys { border-color: #9e3c3a; }
  .cat-card.ment { border-color: #4a6b8a; }
  .cat-card.emot { border-color: #c48a34; }

  .cat-head {
    text-align: center;
    font-size: 9.8pt;
    font-weight: 800;
    letter-spacing: 0.06em;
    text-transform: uppercase;
    padding: 3.5pt 4pt;
    border-bottom: 1pt solid #585858;
  }

  .cat-card.phys .cat-head {
    background: #edd0cf;
    border-bottom-color: #9e3c3a;
    color: #4d1917;
  }

  .cat-card.ment .cat-head {
    background: #cfdee9;
    border-bottom-color: #4a6b8a;
    color: #1e354a;
  }

  .cat-card.emot .cat-head {
    background: #f5e2bc;
    border-bottom-color: #c48a34;
    color: #5d3b0b;
  }

  .cat-body {
    padding: 6pt 7pt 6pt;
  }

  .attr-block {
    margin-bottom: 7pt;
  }

  .attr-block.last {
    margin-bottom: 0;
  }

  .attr-label {
    font-size: 7.8pt;
    font-weight: 800;
    letter-spacing: 0.03em;
    color: #1f1f1f;
    margin-bottom: 1.5pt;
  }

  table.formula-row {
    width: 100%;
    border-collapse: collapse;
    table-layout: fixed;
  }

  table.formula-row td {
    vertical-align: bottom;
    padding: 0;
    text-align: center;
  }

  table.formula-row td.lbl-row {
    font-size: 6pt;
    font-weight: 700;
    color: #333333;
    padding-bottom: 1.2pt;
    text-align: center;
  }

  table.formula-row td.lbl-row.total-lbl {
    font-size: 6.4pt;
    font-weight: 800;
    color: #111111;
  }

  table.formula-row td.base-num {
    width: 19pt;
    font-size: 11.5pt;
    font-weight: 800;
    color: #1f1f1f;
    text-align: left;
    vertical-align: middle;
  }

  table.formula-row td.op {
    width: 10pt;
    font-size: 10.5pt;
    font-weight: 800;
    color: #222222;
    vertical-align: middle;
  }

  .wbox {
    height: 19pt;
    border: 0.9pt solid #585858;
    background: #ffffff;
    border-radius: 1.5pt;
  }

  .wbox.total {
    height: 20pt;
    border-width: 1.2pt;
  }

  .phys .wbox { border-color: #9e3c3a; background: #fffafa; }
  .phys .wbox.total { background: #ffffff; }
  .ment .wbox { border-color: #4a6b8a; background: #f8fbfd; }
  .ment .wbox.total { background: #ffffff; }
  .emot .wbox { border-color: #c48a34; background: #fffdf7; }
  .emot .wbox.total { background: #ffffff; }

  /* Skills 2-Column Section */
  table.skills-wrap {
    width: 100%;
    border-collapse: collapse;
    table-layout: fixed;
    margin-top: 2pt;
  }

  table.skills-wrap td.sk-col {
    width: 50%;
    vertical-align: top;
    padding: 0;
  }

  table.skills-wrap td.sk-col.left {
    padding-right: 7pt;
    border-right: 0.75pt solid #888888;
  }

  table.skills-wrap td.sk-col.right {
    padding-left: 7pt;
  }

  table.sk-header {
    width: 100%;
    border-collapse: collapse;
    table-layout: fixed;
    margin-bottom: 3.5pt;
    border-bottom: 0.9pt solid #444444;
  }

  table.sk-header th {
    font-size: 6.2pt;
    font-weight: 800;
    letter-spacing: 0.02em;
    text-transform: uppercase;
    color: #1f1f1f;
    padding: 1pt 0 2.5pt;
    text-align: center;
  }

  table.sk-header th.name-col {
    width: 39%;
    text-align: left;
    padding-left: 4pt;
  }

  table.sk-header th.box-col {
    width: 10.6%;
  }

  table.sk-header th.op-col {
    width: 2.25%;
  }

  .skill-row {
    border: 0.9pt solid #585858;
    border-radius: 4.5pt;
    padding: 2.8pt 4.5pt;
    margin-bottom: 4.2pt;
    background: #ffffff;
  }

  .skill-row.last {
    margin-bottom: 0;
  }

  .skill-row.phys {
    border-color: #9e3c3a;
    background: #fdf6f6;
  }

  .skill-row.ment {
    border-color: #4a6b8a;
    background: #f4f8fb;
  }

  .skill-row.emot {
    border-color: #c48a34;
    background: #fdf8ee;
  }

  table.sk-tbl {
    width: 100%;
    border-collapse: collapse;
    table-layout: fixed;
  }

  table.sk-tbl td {
    vertical-align: middle;
    padding: 0;
    text-align: center;
  }

  table.sk-tbl td.name-col {
    width: 39%;
    text-align: left;
    font-size: 7.4pt;
    font-weight: 800;
    letter-spacing: 0.02em;
    color: #1f1f1f;
    padding-left: 1.5pt;
  }

  table.sk-tbl td.box-col {
    width: 10.6%;
  }

  table.sk-tbl td.op-col {
    width: 2.25%;
    font-size: 8.2pt;
    font-weight: 800;
    color: #2a2a2a;
  }

  .sbox {
    height: 15.5pt;
    border: 0.85pt solid #585858;
    background: #ffffff;
    border-radius: 1.2pt;
  }

  .sbox.total {
    border-width: 1.15pt;
  }

  .skill-row.phys .sbox { border-color: #9e3c3a; }
  .skill-row.ment .sbox { border-color: #4a6b8a; }
  .skill-row.emot .sbox { border-color: #c48a34; }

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
        <td><strong>Core Modular Character Sheet</strong> <span style="color:#666666;margin-left:6px;">1 US Letter page &middot; Ink-saving vector edition</span></td>
        <td class="btn-cell"><button type="button" onclick="window.print()">Print Sheet</button></td>
      </tr>
    </table>
  </div>

  <section class="sheet">
    <div class="frame">
      <div class="frame-inner">
        <div class="banner">
          <h1>Core Modular Character Sheet</h1>
        </div>

        <!-- Metadata Block -->
        <table class="meta-top">
          <tr>
            <td style="width:49%; padding-right:10pt;">
              <table class="meta-line-row">
                <tr>
                  <td class="lbl">CHARACTER NAME:</td>
                  <td class="line"></td>
                </tr>
              </table>
              <table class="meta-line-row" style="margin-bottom:0;">
                <tr>
                  <td class="lbl">ARCHETYPE:</td>
                  <td class="line"></td>
                </tr>
              </table>
            </td>
            <td style="width:16%; padding-top:2pt;">
              <table class="level-tbl">
                <tr>
                  <td class="lbl">LEVEL:</td>
                  <td><div class="level-box"></div></td>
                </tr>
              </table>
            </td>
            <td style="width:35%; padding-left:6pt;">
              <div class="align-heading">ALIGNMENT:</div>
              <table class="align-tbl">
                <tr>
                  <td><span class="tiny-lbl">Alignment</span></td>
                  <td class="gap-col"></td>
                  <td class="score-col"><span class="tiny-lbl">Score</span></td>
                </tr>
                <tr>
                  <td><span class="tiny-lbl">Alignment</span></td>
                  <td class="gap-col"></td>
                  <td class="score-col"><span class="tiny-lbl">Score</span></td>
                </tr>
              </table>
            </td>
          </tr>
        </table>

        <!-- STATUS POOLS -->
        <table class="sec-banner">
          <tr>
            <td class="rule-cell"><div class="sec-rule"></div></td>
            <td class="pill-cell">
              <div class="sec-pill">
                <div class="sec-pill-title">Status Pools</div>
                <div class="sec-pill-sub">10 + BOONS &minus; BANES = TOTAL</div>
              </div>
            </td>
            <td class="rule-cell"><div class="sec-rule"></div></td>
          </tr>
        </table>

        <table class="three-col">
          <tr>
            <td class="col-cell">
              <div class="cat-card phys">
                <div class="cat-head">Body</div>
                <div class="cat-body">
                  <table class="formula-row">
                    <tr>
                      <td style="width:19pt;"></td>
                      <td style="width:10pt;"></td>
                      <td class="lbl-row">Boons:</td>
                      <td style="width:10pt;"></td>
                      <td class="lbl-row">Banes:</td>
                      <td style="width:10pt;"></td>
                      <td class="lbl-row total-lbl">TOTAL:</td>
                    </tr>
                    <tr>
                      <td class="base-num">10</td>
                      <td class="op">+</td>
                      <td><div class="wbox"></div></td>
                      <td class="op">&minus;</td>
                      <td><div class="wbox"></div></td>
                      <td class="op">=</td>
                      <td><div class="wbox total"></div></td>
                    </tr>
                  </table>
                </div>
              </div>
            </td>
            <td class="col-cell">
              <div class="cat-card ment">
                <div class="cat-head">Mind</div>
                <div class="cat-body">
                  <table class="formula-row">
                    <tr>
                      <td style="width:19pt;"></td>
                      <td style="width:10pt;"></td>
                      <td class="lbl-row">Boons:</td>
                      <td style="width:10pt;"></td>
                      <td class="lbl-row">Banes:</td>
                      <td style="width:10pt;"></td>
                      <td class="lbl-row total-lbl">TOTAL:</td>
                    </tr>
                    <tr>
                      <td class="base-num">10</td>
                      <td class="op">+</td>
                      <td><div class="wbox"></div></td>
                      <td class="op">&minus;</td>
                      <td><div class="wbox"></div></td>
                      <td class="op">=</td>
                      <td><div class="wbox total"></div></td>
                    </tr>
                  </table>
                </div>
              </div>
            </td>
            <td class="col-cell">
              <div class="cat-card emot">
                <div class="cat-head">Emotion</div>
                <div class="cat-body">
                  <table class="formula-row">
                    <tr>
                      <td style="width:19pt;"></td>
                      <td style="width:10pt;"></td>
                      <td class="lbl-row">Boons:</td>
                      <td style="width:10pt;"></td>
                      <td class="lbl-row">Banes:</td>
                      <td style="width:10pt;"></td>
                      <td class="lbl-row total-lbl">TOTAL:</td>
                    </tr>
                    <tr>
                      <td class="base-num">10</td>
                      <td class="op">+</td>
                      <td><div class="wbox"></div></td>
                      <td class="op">&minus;</td>
                      <td><div class="wbox"></div></td>
                      <td class="op">=</td>
                      <td><div class="wbox total"></div></td>
                    </tr>
                  </table>
                </div>
              </div>
            </td>
          </tr>
        </table>

        <!-- CORE ATTRIBUTES -->
        <table class="sec-banner" style="margin-top:5pt;">
          <tr>
            <td class="rule-cell"><div class="sec-rule"></div></td>
            <td class="pill-cell">
              <div class="sec-pill">
                <div class="sec-pill-title">Core Attributes</div>
                <div class="sec-pill-sub">10 + BOONS &minus; BANES = TOTAL</div>
              </div>
            </td>
            <td class="rule-cell"><div class="sec-rule"></div></td>
          </tr>
        </table>

        <table class="three-col">
          <tr>
            <td class="col-cell">
              <div class="cat-card phys">
                <div class="cat-head">Physical</div>
                <div class="cat-body">
                  {{template "attrRow" "STRENGTH (STR)"}}
                  {{template "attrRow" "DEXTERITY (DEX)"}}
                  {{template "attrRowLast" "ENDURANCE (END)"}}
                </div>
              </div>
            </td>
            <td class="col-cell">
              <div class="cat-card ment">
                <div class="cat-head">Mental</div>
                <div class="cat-body">
                  {{template "attrRow" "INTELLECT (INT)"}}
                  {{template "attrRow" "WITS (WIT)"}}
                  {{template "attrRowLast" "RESOLVE (RES)"}}
                </div>
              </div>
            </td>
            <td class="col-cell">
              <div class="cat-card emot">
                <div class="cat-head">Emotional</div>
                <div class="cat-body">
                  {{template "attrRow" "CHARISMA (CHA)"}}
                  {{template "attrRow" "EMPATHY (EMP)"}}
                  {{template "attrRowLast" "PRESENCE (PRE)"}}
                </div>
              </div>
            </td>
          </tr>
        </table>

        <!-- SKILLS -->
        <table class="sec-banner" style="margin-top:5pt;">
          <tr>
            <td class="rule-cell"><div class="sec-rule"></div></td>
            <td class="pill-cell">
              <div class="sec-pill">
                <div class="sec-pill-title">Skills</div>
                <div class="sec-pill-sub">TOTAL = BASE + RANK + BOONS &minus; BANES</div>
              </div>
            </td>
            <td class="rule-cell"><div class="sec-rule"></div></td>
          </tr>
        </table>

        <table class="skills-wrap">
          <tr>
            <td class="sk-col left">
              <table class="sk-header">
                <tr>
                  <th class="name-col">Skill (Key Ability)</th>
                  <th class="box-col">Total</th>
                  <th class="op-col"></th>
                  <th class="box-col">Base</th>
                  <th class="op-col"></th>
                  <th class="box-col">Rank</th>
                  <th class="op-col"></th>
                  <th class="box-col">Boons</th>
                  <th class="op-col"></th>
                  <th class="box-col">Banes</th>
                </tr>
              </table>
              {{range $i, $sk := .LeftSkills}}
              <div class="skill-row {{$sk.Category}}{{if eq $i 8}} last{{end}}">
                <table class="sk-tbl">
                  <tr>
                    <td class="name-col">{{$sk.Label}}</td>
                    <td class="box-col"><div class="sbox total"></div></td>
                    <td class="op-col">=</td>
                    <td class="box-col"><div class="sbox"></div></td>
                    <td class="op-col">+</td>
                    <td class="box-col"><div class="sbox"></div></td>
                    <td class="op-col">+</td>
                    <td class="box-col"><div class="sbox"></div></td>
                    <td class="op-col">&minus;</td>
                    <td class="box-col"><div class="sbox"></div></td>
                  </tr>
                </table>
              </div>
              {{end}}
            </td>
            <td class="sk-col right">
              <table class="sk-header">
                <tr>
                  <th class="name-col">Skill (Key Ability)</th>
                  <th class="box-col">Total</th>
                  <th class="op-col"></th>
                  <th class="box-col">Base</th>
                  <th class="op-col"></th>
                  <th class="box-col">Rank</th>
                  <th class="op-col"></th>
                  <th class="box-col">Boons</th>
                  <th class="op-col"></th>
                  <th class="box-col">Banes</th>
                </tr>
              </table>
              {{range $i, $sk := .RightSkills}}
              <div class="skill-row {{$sk.Category}}{{if eq $i 8}} last{{end}}">
                <table class="sk-tbl">
                  <tr>
                    <td class="name-col">{{$sk.Label}}</td>
                    <td class="box-col"><div class="sbox total"></div></td>
                    <td class="op-col">=</td>
                    <td class="box-col"><div class="sbox"></div></td>
                    <td class="op-col">+</td>
                    <td class="box-col"><div class="sbox"></div></td>
                    <td class="op-col">+</td>
                    <td class="box-col"><div class="sbox"></div></td>
                    <td class="op-col">&minus;</td>
                    <td class="box-col"><div class="sbox"></div></td>
                  </tr>
                </table>
              </div>
              {{end}}
            </td>
          </tr>
        </table>
      </div>
    </div>
  </section>
</body>
</html>

{{define "attrRow"}}
<div class="attr-block">
  <div class="attr-label">{{.}}</div>
  <table class="formula-row">
    <tr>
      <td style="width:19pt;"></td>
      <td style="width:10pt;"></td>
      <td class="lbl-row">Boons:</td>
      <td style="width:10pt;"></td>
      <td class="lbl-row">Banes:</td>
      <td style="width:10pt;"></td>
      <td class="lbl-row total-lbl">TOTAL:</td>
    </tr>
    <tr>
      <td class="base-num">10</td>
      <td class="op">+</td>
      <td><div class="wbox"></div></td>
      <td class="op">&minus;</td>
      <td><div class="wbox"></div></td>
      <td class="op">=</td>
      <td><div class="wbox total"></div></td>
    </tr>
  </table>
</div>
{{end}}

{{define "attrRowLast"}}
<div class="attr-block last">
  <div class="attr-label">{{.}}</div>
  <table class="formula-row">
    <tr>
      <td style="width:19pt;"></td>
      <td style="width:10pt;"></td>
      <td class="lbl-row">Boons:</td>
      <td style="width:10pt;"></td>
      <td class="lbl-row">Banes:</td>
      <td style="width:10pt;"></td>
      <td class="lbl-row total-lbl">TOTAL:</td>
    </tr>
    <tr>
      <td class="base-num">10</td>
      <td class="op">+</td>
      <td><div class="wbox"></div></td>
      <td class="op">&minus;</td>
      <td><div class="wbox"></div></td>
      <td class="op">=</td>
      <td><div class="wbox total"></div></td>
    </tr>
  </table>
</div>
{{end}}
`))
