package beginnings

import (
	"html/template"
	"io"
	"strings"
)

type rulesPreGenPage struct {
	Number int
	Total  int
	Top    PreGenCharacter
	Bottom *PreGenCharacter
}

type rulesPacketData struct {
	WorksheetSections []wsSection
	PreGenPages       []rulesPreGenPage
	TotalPages        int
	ExampleCount      int
}

// RenderRulesHTML renders the Beginnings player packet with no card/pre-gen
// data. Prefer RenderRulesPacketWithCardsHTML.
func RenderRulesHTML(w io.Writer) error {
	return RenderRulesPacketWithCardsHTML(w, nil, nil)
}

// RenderRulesPacketHTML renders the Beginnings packet without embedded card
// worksheet data. Prefer RenderRulesPacketWithCardsHTML.
func RenderRulesPacketHTML(w io.Writer, pregens []PreGenCharacter) error {
	return RenderRulesPacketWithCardsHTML(w, nil, pregens)
}

// RenderRulesPacketWithCardsHTML renders a crisp, ink-saving, 4-page US Letter
// printable Beginnings booklet:
//   - Page 1: BEGINNINGS rules (no jargon, no color legend, no sheet explainer)
//   - Page 2: 1-page Beginnings Worksheet (216 path checkboxes + tally tracker)
//   - Pages 3-4: 4 non-Evil verified example builds (2 per page with cut lines)
//
// Uses WeasyPrint 61-safe HTML tables only.
func RenderRulesPacketWithCardsHTML(w io.Writer, cards []HookCard, pregens []PreGenCharacter) error {
	var filtered []PreGenCharacter
	for _, pg := range pregens {
		if strings.Contains(pg.AlignSummary, "Evil") {
			continue
		}
		filtered = append(filtered, pg)
	}

	var pages []rulesPreGenPage
	for i := 0; i < len(filtered); i += 2 {
		p := rulesPreGenPage{
			Number: i/2 + 1,
			Total:  (len(filtered) + 1) / 2,
			Top:    filtered[i],
		}
		if i+1 < len(filtered) {
			hasBot := filtered[i+1]
			p.Bottom = &hasBot
		}
		pages = append(pages, p)
	}

	return rulesTmpl.Execute(w, rulesPacketData{
		WorksheetSections: buildWorksheetSections(cards),
		PreGenPages:       pages,
		TotalPages:        2 + len(pages),
		ExampleCount:      len(filtered),
	})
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


  /* === Embedded Page 2: Beginnings Worksheet (scoped under .ws-sheet) === */
  .ws-sheet {
    width: 215.9mm;
    height: 279.4mm;
    margin: 0 auto 14px;
    padding: 0.22in 0.26in 0.20in 0.26in;
    position: relative;
    background: #ffffff;
    font-family: "Liberation Sans", "DejaVu Sans", Arial, Helvetica, sans-serif;
    color: #1c1c1c;
    font-size: 6.2pt;
    line-height: 1.05;
    page-break-after: always;
    break-after: page;
  }

  .ws-sheet table.ws-header {
    width: 100%;
    border-collapse: collapse;
    border-bottom: 1.4pt solid #2a2a2a;
    margin-bottom: 3.5pt;
  }
  .ws-sheet table.ws-header td { vertical-align: bottom; padding: 0 0 3pt 0; }
  .ws-sheet .ws-title { font-size: 13pt; font-weight: 800; letter-spacing: 0.08em; color: #1a1a1a; line-height: 1.02; }
  .ws-sheet .ws-sub { font-size: 6.8pt; color: #4a4a4a; margin-top: 1.5pt; }
  .ws-sheet .ws-player-cell { text-align: right; width: 215pt; font-size: 7.4pt; font-weight: 700; color: #2a2a2a; }
  .ws-sheet .ws-line { display: inline-block; width: 126pt; border-bottom: 0.85pt solid #444444; margin-left: 3pt; height: 8pt; }

  .ws-sheet .ws-section { margin-bottom: 2.8pt; }
  .ws-sheet table.sec-bar { width: 100%; border-collapse: collapse; margin-bottom: 1.2pt; }
  .ws-sheet table.sec-bar td { background: #f2f2f2; border-top: 0.85pt solid #333333; border-bottom: 0.85pt solid #333333; padding: 1.1pt 4pt; vertical-align: middle; }
  .ws-sheet .sec-title { font-size: 7.2pt; font-weight: 800; letter-spacing: 0.07em; color: #1a1a1a; }
  .ws-sheet .sec-meta { text-align: right; font-size: 6.2pt; font-weight: 600; color: #555555; }

  .ws-sheet table.four-col { width: 100%; border-collapse: collapse; table-layout: fixed; }
  .ws-sheet table.four-col > tbody > tr > td.ws-col { width: 25%; vertical-align: top; padding: 0 3pt; }
  .ws-sheet table.four-col > tbody > tr > td.ws-col:first-child { padding: 0 4.5pt 0 0; }
  .ws-sheet table.four-col > tbody > tr > td.ws-col:last-child { padding: 0 0 0 4.5pt; }

  .ws-sheet table.card-pair { width: 100%; border-collapse: collapse; border-bottom: 0.65pt solid #c0c0c0; margin-bottom: 0; }
  .ws-sheet table.card-pair tr.second td { border-top: 0.45pt dotted #e2e2e2; }
  .ws-sheet table.card-pair td.cb-cell { width: 10.2pt; vertical-align: middle; padding: 0.5pt 0 0.5pt 0.2pt; }
  .ws-sheet .checkbox { display: inline-block; width: 6.7pt; height: 6.7pt; border: 0.85pt solid #2f2f2f; border-radius: 0.8pt; background: #ffffff; vertical-align: middle; }
  .ws-sheet table.card-pair td.name-cell { vertical-align: middle; padding: 0.55pt 0.5pt 0.55pt 0.3pt; font-size: 6.7pt; font-weight: 600; color: #1c1c1c; line-height: 1.0; white-space: nowrap; }

  .ws-sheet .tally-header { margin-top: 3pt; margin-bottom: 2.5pt; border-top: 1.4pt solid #2a2a2a; border-bottom: 0.75pt solid #555555; background: #f2f2f2; padding: 2pt 5pt; }
  .ws-sheet table.tally-head-tbl { width: 100%; border-collapse: collapse; }
  .ws-sheet .tally-title { font-size: 7.8pt; font-weight: 800; letter-spacing: 0.07em; color: #1a1a1a; }
  .ws-sheet .tally-hint { text-align: right; font-size: 6.3pt; color: #4a4a4a; }

  .ws-sheet table.tally-cols { width: 100%; border-collapse: collapse; table-layout: fixed; margin-bottom: 3pt; }
  .ws-sheet table.tally-cols > tbody > tr > td.t-col { width: 33.33%; vertical-align: top; padding: 0 2.5pt; }
  .ws-sheet table.tally-cols > tbody > tr > td.t-col:first-child { padding: 0 4pt 0 0; }
  .ws-sheet table.tally-cols > tbody > tr > td.t-col:last-child { padding: 0 0 0 4pt; }

  .ws-sheet .t-group { border: 1pt solid #555555; border-radius: 3pt; }
  .ws-sheet .t-group.phys { border-color: #9e3c3a; }
  .ws-sheet .t-group.ment { border-color: #4a6b8a; }
  .ws-sheet .t-group.emot { border-color: #c48a34; }

  .ws-sheet .t-group-head { font-size: 7.2pt; font-weight: 800; letter-spacing: 0.07em; text-align: center; padding: 2pt 3pt; border-bottom: 0.8pt solid #888888; }
  .ws-sheet .phys .t-group-head { background: #f5e6e5; color: #7e2826; border-bottom-color: #c89a99; }
  .ws-sheet .ment .t-group-head { background: #e8f0f6; color: #314d68; border-bottom-color: #9fb5ca; }
  .ws-sheet .emot .t-group-head { background: #faf1df; color: #8c5f18; border-bottom-color: #d9bd8a; }

  .ws-sheet table.t-grid { width: 100%; border-collapse: collapse; table-layout: fixed; }
  .ws-sheet table.t-grid td { border-right: 0.6pt solid #cccccc; border-bottom: 0.6pt solid #cccccc; padding: 2pt 3pt 1.5pt 3pt; vertical-align: top; background: #ffffff; }
  .ws-sheet table.t-grid td:last-child { border-right: none; }
  .ws-sheet table.t-grid tr.last-row td { border-bottom: none; }

  .ws-sheet .t-subhead td { background: #fafafa; font-size: 5.7pt; font-weight: 700; letter-spacing: 0.05em; color: #555555; padding: 1.2pt 3pt; border-bottom: 0.6pt solid #d0d0d0; }
  .ws-sheet .t-label { font-size: 6.4pt; font-weight: 800; color: #222222; line-height: 1.05; }
  .ws-sheet .phys .t-label { color: #7e2826; }
  .ws-sheet .ment .t-label { color: #314d68; }
  .ws-sheet .emot .t-label { color: #8c5f18; }
  .ws-sheet .t-base { font-size: 5.4pt; font-weight: 400; color: #666666; float: right; }
  .ws-sheet .t-box-pool { height: 26pt; }
  .ws-sheet .t-box-attr { height: 28pt; }
  .ws-sheet .t-box-skill { height: 25pt; }
  .ws-sheet .t-sign { font-size: 5.5pt; color: #999999; margin-top: 1pt; }

  .ws-sheet .align-group { border: 1pt solid #444444; border-radius: 3pt; }
  .ws-sheet table.align-tbl { width: 100%; border-collapse: collapse; table-layout: fixed; }
  .ws-sheet table.align-tbl td { width: 25%; border-right: 0.6pt solid #cccccc; padding: 2pt 4pt 2pt 4pt; vertical-align: top; height: 31pt; }
  .ws-sheet table.align-tbl td:last-child { border-right: none; }
  .ws-sheet .align-head { background: #ededed; font-size: 6.6pt; font-weight: 800; letter-spacing: 0.06em; color: #2a2a2a; padding: 1.6pt 5pt; border-bottom: 0.7pt solid #b8b8b8; }
  .ws-sheet .align-lbl { font-size: 6.8pt; font-weight: 800; color: #222222; }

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
    .sheet, .ws-sheet, .pg-sheet {
      margin: 0;
    }
  }
</style>
</head>
<body>
  <div class="toolbar">
    <table>
      <tr>
        <td><strong>Beginnings</strong> <span style="color:#666666;margin-left:6px;">{{.TotalPages}} US Letter pages &middot; Rules, Beginnings Worksheet &amp; {{.ExampleCount}} Example Builds</span></td>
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
                <li>Take a blank Character Sheet and a copy of the <strong>Beginnings Worksheet</strong> (next page).</li>
                <li>Separate the cards into the <strong>Act I</strong>, <strong>Act II</strong>, and <strong>Act III</strong> decks and shuffle each pile.</li>
                <li>Flip a number of <strong>Act I</strong> cards face up <strong>equal to the number of players</strong> to form the board.</li>
                <li>Give each player <strong>3 Fate tokens</strong> (and keep a <strong>d20</strong> handy).</li>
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
                <li><strong>Choose one of the two paths</strong> after reading the circumstance. Multiple players may pick the same path to share a backstory tie. <strong>Act I cards are automatic</strong> (no roll). For Acts II&ndash;III, roll <strong>1d20 + Stat/Skill</strong> against the path&rsquo;s DC &mdash; when players share a path, the <strong>highest total check</strong> resolves it for everyone walking it.</li>
                <li><strong>Apply every stat change</strong> (bonuses and penalties) on your chosen path to your Character Sheet, and add <strong>+1</strong> to that path&rsquo;s Alignment tally.</li>
                <li><strong>Check off your choice</strong> on your Beginnings Worksheet. That fills <strong>1 of your 3 slots</strong> for the Act.</li>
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
              <td class="r">Page 1 / {{.TotalPages}}</td>
            </tr>
          </table>
        </div>
      </div>
    </div>
  </section>

  <!-- PAGE 2: BEGINNINGS WORKSHEET -->
  <section class="ws-sheet">
    <table class="ws-header">
      <tr>
        <td>
          <div class="ws-title">BEGINNINGS WORKSHEET</div>
          <div class="ws-sub">Check each path taken; tally bonuses below. Hand a copy to your GM to look up hooks.</div>
        </td>
        <td class="ws-player-cell">Player / Character:<span class="ws-line"></span></td>
      </tr>
    </table>

    {{range .WorksheetSections}}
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
        <td class="t-col">
          <div class="t-group phys">
            <div class="t-group-head">PHYSICAL</div>
            <table class="t-grid">
              <tr class="t-subhead"><td colspan="3">STATUS POOL (BASE 10)</td></tr>
              <tr><td colspan="3" class="t-box-pool"><div class="t-label">Body <span class="t-base">base 10</span></div><div class="t-sign">+ / &minus;</div></td></tr>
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
        <td class="t-col">
          <div class="t-group ment">
            <div class="t-group-head">MENTAL</div>
            <table class="t-grid">
              <tr class="t-subhead"><td colspan="3">STATUS POOL (BASE 10)</td></tr>
              <tr><td colspan="3" class="t-box-pool"><div class="t-label">Mind <span class="t-base">base 10</span></div><div class="t-sign">+ / &minus;</div></td></tr>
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
        <td class="t-col">
          <div class="t-group emot">
            <div class="t-group-head">EMOTIONAL</div>
            <table class="t-grid">
              <tr class="t-subhead"><td colspan="3">STATUS POOL (BASE 10)</td></tr>
              <tr><td colspan="3" class="t-box-pool"><div class="t-label">Emotion <span class="t-base">base 10</span></div><div class="t-sign">+ / &minus;</div></td></tr>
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
  </section>

  <!-- PAGES 3-4: 4 EXAMPLE BUILDS (NON-EVIL) -->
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
