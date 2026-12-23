package beginnings

import (
	"html/template"
	"io"
)

type rulesPreGenPage struct {
	Number int
	Total  int
	Top    PreGenCharacter
	Bottom *PreGenCharacter
}

type rulesPacketData struct {
	PreGenPages []rulesPreGenPage
}

// RenderRulesHTML renders the 5-page Beginnings player packet (Page 1: clean
// rules, Page 2: Path Log Sheet, Pages 3-5: 6 example builds) with no pre-gens
// if called directly without card data. Prefer RenderRulesPacketHTML.
func RenderRulesHTML(w io.Writer) error {
	return RenderRulesPacketHTML(w, nil)
}

// RenderRulesPacketHTML renders a crisp, ink-saving, 5-page US Letter printable
// Beginnings packet:
//   - Page 1: BEGINNINGS rules (no jargon, no color legend, no sheet explainer)
//   - Page 2: Path Log Sheet (9 spacious write-in rows: 3 per Act)
//   - Pages 3-5: 6 verified example builds (2 per page with dashed cut lines)
//
// Uses WeasyPrint 61-safe HTML tables only.
func RenderRulesPacketHTML(w io.Writer, pregens []PreGenCharacter) error {
	var pages []rulesPreGenPage
	for i := 0; i < len(pregens); i += 2 {
		p := rulesPreGenPage{
			Number: i/2 + 1,
			Total:  (len(pregens) + 1) / 2,
			Top:    pregens[i],
		}
		if i+1 < len(pregens) {
			hasBot := pregens[i+1]
			p.Bottom = &hasBot
		}
		pages = append(pages, p)
	}
	return rulesTmpl.Execute(w, rulesPacketData{PreGenPages: pages})
}

var rulesTmpl = template.Must(template.New("rules").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>Beginnings</title>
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
    padding: 11mm 13mm 11mm;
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

  .frame {
    width: 100%;
    height: 257.4mm;
    border: 1.2pt solid #585858;
    padding: 2.2pt;
    background: #ffffff;
    position: relative;
  }

  .frame-inner {
    height: 100%;
    border: 0.5pt solid #999999;
    padding: 13pt 18pt 20pt;
    position: relative;
  }

  .banner {
    text-align: center;
    background: #eceae4;
    border-top: 1.2pt solid #585858;
    border-bottom: 1.2pt solid #585858;
    padding: 10pt 12pt 9pt;
    margin-bottom: 13pt;
  }

  .banner h1 {
    font-size: 23pt;
    font-weight: 800;
    letter-spacing: 0.08em;
    color: #1f1f1f;
    text-transform: uppercase;
    margin: 0;
  }

  .banner.compact {
    padding: 6.5pt 12pt;
    margin-bottom: 10pt;
  }

  .banner.compact h1 {
    font-size: 16pt;
    letter-spacing: 0.06em;
  }

  .goal-box {
    border-left: 3pt solid #585858;
    background: #f8f7f3;
    padding: 7pt 11pt;
    margin-bottom: 14pt;
    font-size: 10.6pt;
    line-height: 1.4;
    color: #222222;
  }

  .step-table {
    width: 100%;
    border-collapse: collapse;
    margin-bottom: 12pt;
  }

  .step-badge-cell {
    width: 34pt;
    vertical-align: top;
    padding-top: 1pt;
  }

  .step-badge {
    display: inline-block;
    width: 24pt;
    height: 24pt;
    line-height: 24pt;
    text-align: center;
    background: #2b2b2b;
    color: #ffffff;
    font-size: 12.5pt;
    font-weight: 800;
  }

  .step-body-cell {
    vertical-align: top;
    padding-left: 7pt;
    border-bottom: 0.6pt solid #dcd9d0;
    padding-bottom: 10pt;
  }

  .step-table.no-rule .step-body-cell {
    border-bottom: none;
    padding-bottom: 2pt;
  }

  .step-title {
    font-size: 12pt;
    font-weight: 800;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    color: #1f1f1f;
    margin-bottom: 4pt;
  }

  p {
    font-size: 10pt;
    line-height: 1.42;
    color: #2a2a2a;
    margin-bottom: 3pt;
  }

  ul.clean-list {
    margin: 2pt 0 0 15pt;
    padding: 0;
  }

  ul.clean-list li {
    font-size: 10pt;
    line-height: 1.44;
    color: #2a2a2a;
    margin-bottom: 3.5pt;
  }

  ol.sub-steps {
    margin: 3pt 0 5pt 16pt;
    padding: 0;
    list-style-type: lower-alpha;
  }

  ol.sub-steps li {
    font-size: 10pt;
    line-height: 1.44;
    color: #2a2a2a;
    margin-bottom: 5pt;
  }

  .fate-strip {
    width: 100%;
    border-collapse: collapse;
    table-layout: fixed;
    margin: 4pt 0 4pt;
  }

  .fate-strip td {
    border: 0.65pt solid #b8b5ac;
    background: #faf9f6;
    padding: 5.5pt 7.5pt;
    vertical-align: top;
    font-size: 9.2pt;
    line-height: 1.32;
  }

  .fate-label {
    font-weight: 800;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    font-size: 8.8pt;
    color: #222222;
    display: block;
    margin-bottom: 2pt;
  }

  .round-note {
    font-size: 9.5pt;
    line-height: 1.38;
    color: #3d3d3d;
    background: #f5f4ef;
    border: 0.5pt solid #ccc8be;
    padding: 5pt 8.5pt;
    margin-top: 5pt;
  }

  /* Page 2: Path Log Sheet */
  table.log-meta {
    width: 100%;
    border-collapse: collapse;
    margin-bottom: 10pt;
    table-layout: fixed;
  }

  table.log-meta td {
    border: 0.75pt solid #585858;
    background: #faf9f6;
    padding: 5pt 8pt;
    height: 29pt;
    vertical-align: top;
  }

  .meta-label {
    font-size: 7.4pt;
    font-weight: 800;
    text-transform: uppercase;
    letter-spacing: 0.06em;
    color: #555555;
    display: block;
  }

  table.path-log {
    width: 100%;
    border-collapse: collapse;
    table-layout: fixed;
  }

  table.path-log th {
    font-size: 8.2pt;
    font-weight: 800;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    background: #eceae4;
    color: #1f1f1f;
    border: 0.75pt solid #585858;
    padding: 4.5pt 6pt;
    text-align: left;
  }

  table.path-log td {
    border: 0.65pt solid #666666;
    height: 57pt;
    padding: 4pt 6pt;
    vertical-align: top;
    font-size: 8.4pt;
    color: #333333;
  }

  table.path-log tr.act-band td {
    height: 15pt;
    background: #f3f1ec;
    border: 0.75pt solid #585858;
    padding: 2pt 6pt;
    font-size: 8pt;
    font-weight: 800;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    color: #2b2b2b;
    vertical-align: middle;
  }

  .slot-num {
    font-size: 7.4pt;
    font-weight: 700;
    color: #777777;
    text-transform: uppercase;
    letter-spacing: 0.04em;
  }

  /* Pages 3-5: 6 Example Builds (half-page cards with dashed cut line) */
  .pg-sheet {
    width: 215.9mm;
    height: 279.4mm;
    margin: 0 auto 14px;
    padding: 9mm 12mm;
    background: #ffffff;
    overflow: hidden;
    page-break-after: always;
    break-after: page;
  }

  .pg-sheet.last {
    page-break-after: auto;
    break-after: auto;
  }

  .pg-card-wrap {
    height: 124mm;
    border: 1.2pt solid #585858;
    padding: 2pt;
    background: #ffffff;
  }

  .pg-card-inner {
    height: 100%;
    border: 0.5pt solid #999999;
    padding: 7pt 10pt 6pt;
    position: relative;
  }

  .cut-line {
    height: 13mm;
    text-align: center;
    vertical-align: middle;
    position: relative;
  }

  .cut-rule {
    border-top: 0.8pt dashed #888888;
    margin-top: 6mm;
    width: 100%;
  }

  .cut-label {
    font-size: 7pt;
    color: #777777;
    text-transform: uppercase;
    letter-spacing: 0.08em;
    margin-top: 1.5mm;
  }

  table.pg-head {
    width: 100%;
    border-collapse: collapse;
    background: #eceae4;
    border-top: 1pt solid #585858;
    border-bottom: 1pt solid #585858;
    margin-bottom: 5pt;
  }

  table.pg-head td {
    padding: 3.5pt 7pt;
    vertical-align: middle;
  }

  .pg-arch {
    font-size: 13pt;
    font-weight: 800;
    color: #1f1f1f;
    line-height: 1.1;
  }

  .pg-name {
    font-size: 8.6pt;
    font-weight: 700;
    color: #444444;
    margin-top: 1pt;
  }

  .pg-align-cell {
    text-align: right;
    width: 34%;
  }

  .pg-align-badge {
    display: inline-block;
    font-size: 8pt;
    font-weight: 800;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    color: #1f1f1f;
    background: #ffffff;
    border: 0.8pt solid #3f3f3f;
    padding: 2pt 6pt;
  }

  .pg-align-tally {
    font-size: 7.4pt;
    color: #555555;
    margin-top: 1.5pt;
  }

  .pg-concept {
    font-size: 8.4pt;
    font-style: italic;
    color: #333333;
    line-height: 1.24;
    margin-bottom: 5pt;
  }

  table.stat-grid {
    width: 100%;
    border-collapse: collapse;
    table-layout: fixed;
    margin-bottom: 5pt;
  }

  table.stat-grid td {
    vertical-align: top;
    padding-right: 4pt;
  }

  table.stat-grid td:last-child {
    padding-right: 0;
  }

  .stat-box {
    border: 0.7pt solid #666666;
    padding: 2.8pt 4.5pt;
    background: #faf9f6;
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

  .stat-box-title {
    font-size: 7pt;
    font-weight: 800;
    text-transform: uppercase;
    letter-spacing: 0.06em;
    color: #333333;
    margin-bottom: 1.5pt;
    border-bottom: 0.45pt solid #bbbbbb;
    padding-bottom: 1pt;
  }

  .stat-box.phys .stat-box-title { color: #6b2321; border-bottom-color: #d6a2a1; }
  .stat-box.ment .stat-box-title { color: #274159; border-bottom-color: #a6bdd1; }
  .stat-box.emot .stat-box-title { color: #7a5010; border-bottom-color: #dfbe89; }

  table.kv {
    width: 100%;
    border-collapse: collapse;
  }

  table.kv td {
    font-size: 7.9pt;
    line-height: 1.24;
    padding: 0.3pt 0;
    color: #222222;
  }

  table.kv td.v {
    text-align: right;
    font-weight: 800;
  }

  .sub-head {
    font-size: 7.3pt;
    font-weight: 800;
    text-transform: uppercase;
    letter-spacing: 0.06em;
    color: #333333;
    margin-bottom: 2.5pt;
  }

  .skill-strip {
    margin-bottom: 5pt;
    line-height: 1.38;
  }

  .sk-chip {
    display: inline-block;
    font-size: 7.7pt;
    font-weight: 700;
    background: #f5f5f5;
    border: 0.6pt solid #666666;
    color: #1f1f1f;
    padding: 1pt 3.5pt;
    margin: 0 2pt 1.8pt 0;
  }

  table.hooks {
    width: 100%;
    border-collapse: collapse;
    table-layout: fixed;
  }

  table.hooks th {
    font-size: 6.9pt;
    font-weight: 800;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    background: #eceae4;
    border: 0.5pt solid #666666;
    padding: 1.5pt 3.5pt;
    text-align: left;
    color: #222222;
  }

  table.hooks td {
    font-size: 7.2pt;
    line-height: 1.16;
    border: 0.45pt solid #bbbbbb;
    padding: 1.5pt 3.5pt;
    color: #262626;
  }

  table.hooks tr.alt td {
    background: #faf9f6;
  }

  .card-foot {
    position: absolute;
    left: 10pt;
    right: 10pt;
    bottom: 4pt;
    font-size: 6.7pt;
    color: #666666;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    text-align: right;
  }

  .page-foot {
    position: absolute;
    left: 18pt;
    right: 18pt;
    bottom: 7pt;
    border-top: 0.5pt solid #cccccc;
    padding-top: 3pt;
  }

  .page-foot table {
    width: 100%;
    border-collapse: collapse;
  }

  .page-foot td {
    font-size: 7.6pt;
    color: #666666;
    text-transform: uppercase;
    letter-spacing: 0.05em;
  }

  .page-foot td.r {
    text-align: right;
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
    .sheet, .pg-sheet {
      margin: 0;
    }
  }
</style>
</head>
<body>
  <div class="toolbar">
    <table>
      <tr>
        <td><strong>Beginnings</strong> <span style="color:#666666;margin-left:6px;">5 US Letter pages &middot; Rules, Path Log &amp; 6 Example Builds</span></td>
        <td class="btn-cell"><button type="button" onclick="window.print()">Print Packet</button></td>
      </tr>
    </table>
  </div>

  <!-- PAGE 1: RULES -->
  <section class="sheet">
    <div class="frame">
      <div class="frame-inner">
        <div class="banner">
          <h1>Beginnings</h1>
        </div>

        <div class="goal-box">
          <strong>Goal:</strong> Build your character&rsquo;s backstory and starting stats by playing through <strong>3 Acts</strong> (3 cards per Act = <strong>9 cards total</strong>).
        </div>

        <table class="step-table">
          <tr>
            <td class="step-badge-cell"><span class="step-badge">1</span></td>
            <td class="step-body-cell">
              <div class="step-title">Set Up</div>
              <ul class="clean-list">
                <li>Take a blank Character Sheet and a copy of the <strong>Path Log Sheet</strong> (next page).</li>
                <li>Separate the cards into the <strong>Act I</strong>, <strong>Act II</strong>, and <strong>Act III</strong> decks and shuffle each pile.</li>
                <li>Flip a number of <strong>Act I</strong> cards face up <strong>equal to the number of players</strong> to form the board.</li>
                <li>Give each player <strong>3 Fate tokens</strong> (and keep a <strong>d10</strong> handy).</li>
              </ul>
            </td>
          </tr>
        </table>

        <table class="step-table">
          <tr>
            <td class="step-badge-cell"><span class="step-badge">2</span></td>
            <td class="step-body-cell">
              <div class="step-title">Take Your Turn</div>
              <ol class="sub-steps">
                <li><strong>Pick a card</strong> from the board (skip any card whose requirement you don&rsquo;t meet).</li>
                <li><strong>Optional &mdash; spend a Fate token</strong> (3 per Act) for one of three effects:
                  <table class="fate-strip">
                    <tr>
                      <td><span class="fate-label">Search</span>Search the current Act deck, pick a card you like, and add it to the board.</td>
                      <td><span class="fate-label">Hold</span>Pin a card on the board so it stays out instead of being shuffled back.</td>
                      <td><span class="fate-label">Push</span>Add <strong>+2</strong> to a check roll.</td>
                    </tr>
                  </table>
                </li>
                <li><strong>Choose one of the two paths</strong> after reading the circumstance. Multiple players may pick the same path to share a backstory tie. If the path lists a check, roll <strong>1d10 + Stat/Skill</strong> against its DC &mdash; when players share a path, the <strong>highest total check</strong> resolves it for everyone walking it.</li>
                <li><strong>Apply every stat change</strong> (bonuses and penalties) on your chosen path to your Character Sheet, and add <strong>+1</strong> to that path&rsquo;s Alignment tally.</li>
                <li><strong>Log your choice</strong> on your Path Log Sheet. That fills <strong>1 of your 3 slots</strong> for the Act.</li>
              </ol>
              <div class="round-note"><strong>End of Round:</strong> Shuffle passed cards and any unpinned cards back into the current Act&rsquo;s deck, then flip a fresh board equal to the number of players.</div>
            </td>
          </tr>
        </table>

        <table class="step-table">
          <tr>
            <td class="step-badge-cell"><span class="step-badge">3</span></td>
            <td class="step-body-cell">
              <div class="step-title">Finish an Act</div>
              <p>Once every player has completed <strong>3 cards</strong> for the current Act, clear the board, reset every player&rsquo;s Fate tokens back to <strong>3</strong>, and deal a fresh board equal to the number of players from the next deck:</p>
              <p style="text-align:center;margin:7pt 0 3pt;font-size:10.8pt;font-weight:800;letter-spacing:0.03em;color:#1f1f1f;">
                Act I (Child) &nbsp;&rarr;&nbsp; Act II (Adolescent) &nbsp;&rarr;&nbsp; Act III (Young Adult)
              </p>
            </td>
          </tr>
        </table>

        <table class="step-table no-rule">
          <tr>
            <td class="step-badge-cell"><span class="step-badge">4</span></td>
            <td class="step-body-cell">
              <div class="step-title">Finish Your Character</div>
              <p>After <strong>9 cards total</strong>, add up your final stats and compare your Alignment tallies across both axes (<strong>Law vs. Chaos</strong> and <strong>Good vs. Evil</strong>). Your highest tally sets your starting alignment &mdash; <strong>ties mean Neutral</strong>.</p>
              <p style="font-size:9.2pt;font-style:italic;color:#4d4d4d;margin-top:4pt;">Alignment is a running tally across all 9 cards, not a permanent label from any single choice.</p>
            </td>
          </tr>
        </table>

        <div class="page-foot">
          <table>
            <tr>
              <td>Beginnings</td>
              <td class="r">Page 1 / 5</td>
            </tr>
          </table>
        </div>
      </div>
    </div>
  </section>

  <!-- PAGE 2: PATH LOG SHEET -->
  <section class="sheet">
    <div class="frame">
      <div class="frame-inner">
        <div class="banner compact">
          <h1>Path Log Sheet</h1>
        </div>

        <table class="log-meta">
          <tr>
            <td style="width:52%;"><span class="meta-label">Character Name</span></td>
            <td style="width:24%;"><span class="meta-label">Heritage</span></td>
            <td style="width:24%;"><span class="meta-label">Final Alignment</span></td>
          </tr>
        </table>

        <table class="path-log">
          <thead>
            <tr>
              <th style="width:28%;">Card / Path Chosen</th>
              <th style="width:26%;">Stat &amp; Alignment Changes</th>
              <th style="width:46%;">How It Shaped Your Character</th>
            </tr>
          </thead>
          <tbody>
            <tr class="act-band"><td colspan="3">Act I &mdash; Child</td></tr>
            <tr><td><span class="slot-num">1</span></td><td>&nbsp;</td><td>&nbsp;</td></tr>
            <tr><td><span class="slot-num">2</span></td><td>&nbsp;</td><td>&nbsp;</td></tr>
            <tr><td><span class="slot-num">3</span></td><td>&nbsp;</td><td>&nbsp;</td></tr>
            <tr class="act-band"><td colspan="3">Act II &mdash; Adolescent</td></tr>
            <tr><td><span class="slot-num">4</span></td><td>&nbsp;</td><td>&nbsp;</td></tr>
            <tr><td><span class="slot-num">5</span></td><td>&nbsp;</td><td>&nbsp;</td></tr>
            <tr><td><span class="slot-num">6</span></td><td>&nbsp;</td><td>&nbsp;</td></tr>
            <tr class="act-band"><td colspan="3">Act III &mdash; Young Adult</td></tr>
            <tr><td><span class="slot-num">7</span></td><td>&nbsp;</td><td>&nbsp;</td></tr>
            <tr><td><span class="slot-num">8</span></td><td>&nbsp;</td><td>&nbsp;</td></tr>
            <tr><td><span class="slot-num">9</span></td><td>&nbsp;</td><td>&nbsp;</td></tr>
          </tbody>
        </table>

        <div class="page-foot">
          <table>
            <tr>
              <td>Beginnings &middot; Path Log</td>
              <td class="r">Page 2 / 5</td>
            </tr>
          </table>
        </div>
      </div>
    </div>
  </section>

  <!-- PAGES 3-5: 6 EXAMPLE BUILDS -->
  {{range .PreGenPages}}
  <section class="pg-sheet{{if eq .Number .Total}} last{{end}}">
    {{template "pgCardRules" .Top}}
    <div class="cut-line">
      <div class="cut-rule"></div>
      <div class="cut-label">&#9986; Cut along dashed line &middot; Example Builds &middot; Page {{.Number}} / {{.Total}} &#9986;</div>
    </div>
    {{if .Bottom}}
    {{template "pgCardRules" .Bottom}}
    {{end}}
  </section>
  {{end}}
</body>
</html>

{{define "pgCardRules"}}
<div class="pg-card-wrap">
  <div class="pg-card-inner">
    <table class="pg-head">
      <tr>
        <td>
          <div class="pg-arch">{{.Archetype}}</div>
          <div class="pg-name">{{.Name}} &middot; {{.Heritage}}</div>
        </td>
        <td class="pg-align-cell">
          <span class="pg-align-badge">{{.AlignSummary}}</span>
          <div class="pg-align-tally">{{.AlignTallyLine}}</div>
        </td>
      </tr>
    </table>

    <div class="pg-concept">{{.Concept}}</div>

    <table class="stat-grid">
      <tr>
        <td style="width:25%;">
          <div class="stat-box">
            <div class="stat-box-title">Status Pools</div>
            <table class="kv">
              {{range .Pools}}<tr><td>{{.Label}}</td><td class="v">{{.Value}}</td></tr>{{end}}
            </table>
          </div>
        </td>
        <td style="width:25%;">
          <div class="stat-box phys">
            <div class="stat-box-title">Physical</div>
            <table class="kv">
              {{range .PhysAttrs}}<tr><td>{{.Label}}</td><td class="v">{{.Value}}</td></tr>{{end}}
            </table>
          </div>
        </td>
        <td style="width:25%;">
          <div class="stat-box ment">
            <div class="stat-box-title">Mental</div>
            <table class="kv">
              {{range .MentAttrs}}<tr><td>{{.Label}}</td><td class="v">{{.Value}}</td></tr>{{end}}
            </table>
          </div>
        </td>
        <td style="width:25%;">
          <div class="stat-box emot">
            <div class="stat-box-title">Emotional</div>
            <table class="kv">
              {{range .EmotAttrs}}<tr><td>{{.Label}}</td><td class="v">{{.Value}}</td></tr>{{end}}
            </table>
          </div>
        </td>
      </tr>
    </table>

    <div class="sub-head">Trained Skills (Rank)</div>
    <div class="skill-strip">
      {{range .Skills}}<span class="sk-chip">{{.Label}} +{{.Value}}</span>{{end}}
    </div>

    <div class="sub-head">9-Card Beginnings Path Trail</div>
    <table class="hooks">
      <thead>
        <tr>
          <th style="width:8%;">Act</th>
          <th style="width:40%;">Card Title</th>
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

    <div class="card-foot">Derived from 9 validated Beginnings cards</div>
  </div>
</div>
{{end}}
`))
