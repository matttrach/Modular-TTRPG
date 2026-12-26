package beginnings

import (
	"html/template"
	"io"
	"strings"
)

type rulesPreGenPage struct {
	PageNumber int
	TotalPages int
	CutLabel   string
	Top        PreGenCharacter
	Bottom     *PreGenCharacter
	IsVerso    bool
	IsRecto    bool
	IsLast     bool
}

type rulesPacketData struct {
	WorksheetSections []wsSection
	PreGenPages       []rulesPreGenPage
	TotalPages        int
	ExampleCount      int
	Booklet           bool
	Page1             rulesPageSlot
	Page2             rulesPageSlot
	Page3             rulesPreGenPage
	Page4             rulesPreGenPage
	OrderedPages      []rulesOrderedPage
}

type rulesPageSlot struct {
	IsVerso bool
	IsRecto bool
	IsLast  bool
}

type rulesOrderedPage struct {
	Kind   string // "rules", "worksheet", "pregen"
	IsLast bool
	IsVerso bool
	IsRecto bool
	PreGen *rulesPreGenPage
}

// RenderRulesHTML renders the Beginnings player booklet with no card/pre-gen
// data. Prefer RenderRulesPacketWithCardsHTML.
func RenderRulesHTML(w io.Writer) error {
	return RenderRulesPacketWithCardsHTML(w, nil, nil)
}

// RenderRulesPacketHTML renders the Beginnings booklet without embedded card
// worksheet data. Prefer RenderRulesPacketWithCardsHTML.
func RenderRulesPacketHTML(w io.Writer, pregens []PreGenCharacter) error {
	return RenderRulesPacketWithCardsHTML(w, nil, pregens)
}

// RenderRulesPacketWithCardsHTML renders a cohesive, ink-saving, 8-page US Letter
// printable Beginnings booklet:
//   - Page 1 (Front Cover): BEGINNINGS rules
//   - Pages 2-7 (Center): 12 non-Evil verified example builds (2 per page with cut line)
//   - Page 8 (Back Cover): Borderless maximized BEGINNINGS WORKSHEET (216 paths + tally)
//
// Uses WeasyPrint 61-safe HTML tables only.
func RenderRulesPacketWithCardsHTML(w io.Writer, cards []HookCard, pregens []PreGenCharacter) error {
	return RenderRulesPacketBookletHTML(w, cards, pregens, false)
}

// RenderRulesPacketBookletHTML renders the 8-page US Letter Beginnings booklet.
// When booklet is false, pages are in reading order (1, 2, 3, 4, 5, 6, 7, 8).
// When booklet is true, pages are imposed in saddle-stitch spread order
// (8, 1, 2, 7, 6, 3, 4, 5) with mirrored spine/outer margins (12.5mm spine,
// 7.5mm outer) and outer-corner page numbers for pasting onto facing spreads.
func RenderRulesPacketBookletHTML(w io.Writer, cards []HookCard, pregens []PreGenCharacter, booklet bool) error {
	var filtered []PreGenCharacter
	for _, pg := range pregens {
		if strings.Contains(pg.AlignSummary, "Evil") {
			continue
		}
		filtered = append(filtered, pg)
	}

	var pages []rulesPreGenPage
	totalPages := 2 + (len(filtered)+1)/2
	for i := 0; i < len(filtered); i += 2 {
		pageNum := 2 + i/2
		p := rulesPreGenPage{
			PageNumber: pageNum,
			TotalPages: totalPages,
			CutLabel:   "Cut along dashed line",
			Top:        filtered[i],
			IsVerso:    booklet && pageNum%2 == 0,
			IsRecto:    booklet && pageNum%2 == 1,
		}
		if i+1 < len(filtered) {
			hasBot := filtered[i+1]
			p.Bottom = &hasBot
		}
		pages = append(pages, p)
	}

	var ordered []rulesOrderedPage
	if booklet && len(pages) == 6 {
		p2 := pages[0]
		p3 := pages[1]
		p4 := pages[2]
		p5 := pages[3]
		p6 := pages[4]
		p7 := pages[5]
		// Saddle-stitch 8-page imposition order: 8, 1, 2, 7, 6, 3, 4, 5
		ordered = []rulesOrderedPage{
			{Kind: "worksheet", IsVerso: true},
			{Kind: "rules", IsRecto: true},
			{Kind: "pregen", IsVerso: true, PreGen: &p2},
			{Kind: "pregen", IsRecto: true, PreGen: &p7},
			{Kind: "pregen", IsVerso: true, PreGen: &p6},
			{Kind: "pregen", IsRecto: true, PreGen: &p3},
			{Kind: "pregen", IsVerso: true, PreGen: &p4},
			{Kind: "pregen", IsRecto: true, IsLast: true, PreGen: &p5},
		}
	} else {
		ordered = []rulesOrderedPage{
			{Kind: "rules"},
		}
		for i := range pages {
			p := pages[i]
			ordered = append(ordered, rulesOrderedPage{
				Kind:   "pregen",
				PreGen: &p,
			})
		}
		ordered = append(ordered, rulesOrderedPage{
			Kind:   "worksheet",
			IsLast: true,
		})
	}

	return rulesTmpl.Execute(w, rulesPacketData{
		WorksheetSections: buildWorksheetSections(cards),
		PreGenPages:       pages,
		TotalPages:        totalPages,
		ExampleCount:      len(filtered),
		Booklet:           booklet,
		OrderedPages:      ordered,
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
    font-family: "Liberation Sans", "DejaVu Sans", Arial, Helvetica, sans-serif;
    background: #f4f3ef;
    color: #202020;
  }

  /* Browser-only print toolbar */
  .toolbar {
    width: 215.9mm;
    margin: 12px auto 10px;
    padding: 9px 14px;
    background: #ffffff;
    border: 1px solid #d4d1c9;
    font-size: 11px;
  }
  .toolbar table { width: 100%; border-collapse: collapse; }
  .toolbar td { vertical-align: middle; }
  .toolbar .btn-cell { text-align: right; width: 110px; }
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

  /* === Unified Page Shell & Double-Line Charcoal Frame (ALL 4 PAGES) === */
  .bk-page {
    width: 215.9mm;
    height: 279.4mm;
    margin: 0 auto 14px;
    padding: 8mm 9.5mm 8mm 9.5mm;
    position: relative;
    background: #ffffff;
    page-break-after: always;
    break-after: page;
  }
  .bk-page.last {
    page-break-after: auto;
    break-after: auto;
  }
  /* Booklet mirrored margins: 12.5mm spine (gutter) / 7.5mm outer */
  .bk-page.verso {
    padding: 8mm 12.5mm 8mm 7.5mm;
  }
  .bk-page.recto {
    padding: 8mm 7.5mm 8mm 12.5mm;
  }

  .bk-frame {
    width: 100%;
    height: 263.4mm;
    border: 1.2pt solid #4d4d4d;
    padding: 2pt;
    background: #ffffff;
    position: relative;
  }

  .bk-frame-inner {
    height: 258.5mm;
    border: 0.5pt solid #999999;
    padding: 7pt 10pt 17pt 10pt;
    position: relative;
  }

  /* === Unified Header Band === */
  .bk-banner {
    background: #f1f0ec;
    border-top: 1.1pt solid #4d4d4d;
    border-bottom: 1.1pt solid #4d4d4d;
    padding: 8pt 12pt 7.5pt;
    margin-bottom: 12pt;
    text-align: center;
  }
  .bk-banner h1 {
    font-size: 22pt;
    font-weight: 800;
    letter-spacing: 0.1em;
    color: #1c1c1c;
    text-transform: uppercase;
    margin: 0;
    line-height: 1.04;
  }

  table.supp-band {
    width: 100%;
    border-collapse: collapse;
    background: #f1f0ec;
    border-top: 1.1pt solid #4d4d4d;
    border-bottom: 1.1pt solid #4d4d4d;
    margin-bottom: 4pt;
  }
  table.supp-band td {
    padding: 4.5pt 8pt;
    vertical-align: middle;
  }
  .supp-title {
    font-size: 11.5pt;
    font-weight: 800;
    letter-spacing: 0.08em;
    color: #1c1c1c;
    text-transform: uppercase;
    line-height: 1.05;
  }
  .supp-sub {
    font-size: 6.5pt;
    color: #4f4f4f;
    margin-top: 1.2pt;
  }
  .supp-right {
    text-align: right;
    vertical-align: middle;
    font-size: 7pt;
    font-weight: 700;
    color: #3a3a3a;
    letter-spacing: 0.06em;
  }
  .supp-tag {
    display: inline-block;
    border: 0.7pt solid #666666;
    background: #ffffff;
    padding: 1.5pt 5pt;
    font-size: 6.2pt;
    font-weight: 700;
    letter-spacing: 0.08em;
    text-transform: uppercase;
    color: #444444;
  }
  .ws-line {
    display: inline-block;
    width: 118pt;
    border-bottom: 0.85pt solid #444444;
    margin-left: 3pt;
    height: 8pt;
  }

  /* === Unified Footer Bar (ALL 4 PAGES) === */
  .bk-foot {
    position: absolute;
    left: 11pt;
    right: 11pt;
    bottom: 5pt;
    border-top: 0.5pt solid #c6c6c6;
    padding-top: 2.8pt;
  }
  .bk-foot table { width: 100%; border-collapse: collapse; }
  .bk-foot td {
    font-size: 6.8pt;
    color: #606060;
    letter-spacing: 0.05em;
    text-transform: uppercase;
  }
  .bk-foot td.r {
    text-align: right;
    font-weight: 700;
    color: #444444;
  }
  .bk-foot td.l-pg {
    text-align: left;
    font-weight: 700;
    color: #444444;
  }
  .bk-foot td.r-lbl {
    text-align: right;
    font-weight: 400;
    color: #606060;
  }

  /* === PAGE 1: RULES BODY === */
  .rules-inner {
    padding: 13pt 16pt 22pt 16pt;
  }

  .goal-box {
    border-left: 3pt solid #4d4d4d;
    background: #f8f7f3;
    padding: 8pt 12pt;
    margin-bottom: 16pt;
    font-size: 10.6pt;
    line-height: 1.4;
    color: #202020;
  }

  .step-table {
    width: 100%;
    border-collapse: collapse;
    margin-bottom: 14pt;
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
    border-bottom: 0.6pt solid #dad7cf;
    padding-bottom: 11pt;
  }
  .step-table.no-rule .step-body-cell {
    border-bottom: none;
    padding-bottom: 2pt;
  }
  .step-title {
    font-size: 11.8pt;
    font-weight: 800;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    color: #1c1c1c;
    margin-bottom: 4.5pt;
  }

  p {
    font-size: 10pt;
    line-height: 1.44;
    color: #262626;
    margin-bottom: 3.5pt;
  }
  ul.clean-list { margin: 2pt 0 0 15pt; padding: 0; }
  ul.clean-list li { font-size: 10pt; line-height: 1.46; color: #262626; margin-bottom: 4pt; }
  ol.sub-steps { margin: 3pt 0 5pt 16pt; padding: 0; list-style-type: lower-alpha; }
  ol.sub-steps li { font-size: 10pt; line-height: 1.46; color: #262626; margin-bottom: 5.5pt; }

  .fate-strip {
    width: 100%;
    border-collapse: collapse;
    margin: 5pt 0 5pt;
    background: #f8f7f3;
    border: 0.6pt solid #c9c6be;
  }
  .fate-strip td {
    width: 33.33%;
    vertical-align: top;
    padding: 5.5pt 8pt;
    border-right: 0.6pt solid #d8d5cd;
    font-size: 9pt;
    line-height: 1.36;
  }
  .fate-strip td:last-child { border-right: none; }
  .fate-label {
    font-weight: 800;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    font-size: 8.6pt;
    color: #1c1c1c;
    display: block;
    margin-bottom: 1.5pt;
  }

  .round-note {
    margin-top: 6pt;
    padding: 6pt 9pt;
    border: 0.6pt solid #c9c6be;
    background: #f8f7f3;
    font-size: 9.4pt;
    line-height: 1.4;
    color: #262626;
  }

  /* === PAGE 8 (BACK COVER): BORDERLESS MAXIMIZED BEGINNINGS WORKSHEET === */
  .bk-page.ws-borderless {
    padding: 6mm 7mm 5mm 7mm;
  }
  .bk-page.ws-borderless.verso {
    padding: 6mm 11mm 5mm 6mm;
  }
  .ws-foot-tag {
    position: absolute;
    bottom: 2.2mm;
    font-size: 6.4pt;
    font-weight: 700;
    color: #555555;
    letter-spacing: 0.05em;
    text-transform: uppercase;
  }
  .ws-foot-tag.left { left: 6mm; }
  .ws-foot-tag.right { right: 7mm; }

  .ws-section { margin-bottom: 3pt; }
  table.sec-bar { width: 100%; border-collapse: collapse; margin-bottom: 1.6pt; }
  table.sec-bar td {
    background: #f1f0ec;
    border-top: 0.9pt solid #4d4d4d;
    border-bottom: 0.9pt solid #4d4d4d;
    padding: 1.2pt 5pt;
    vertical-align: middle;
  }
  .sec-title { font-size: 7.4pt; font-weight: 800; letter-spacing: 0.07em; color: #1c1c1c; }
  .sec-meta { text-align: right; font-size: 6.3pt; font-weight: 600; color: #555555; }

  table.four-col { width: 100%; border-collapse: collapse; table-layout: fixed; }
  table.four-col > tbody > tr > td.ws-col { width: 25%; vertical-align: top; padding: 0 2.6pt; }
  table.four-col > tbody > tr > td.ws-col:first-child { padding: 0 3.8pt 0 0; }
  table.four-col > tbody > tr > td.ws-col:last-child { padding: 0 0 0 3.8pt; }

  table.card-pair { width: 100%; border-collapse: collapse; border-bottom: 0.65pt solid #b8b8b8; font-size: 6.0pt; line-height: 1.0; }
  table.card-pair tr.second td { border-top: 0.45pt dotted #dcdcdc; }
  table.card-pair td.cb-cell { width: 9.8pt; vertical-align: middle; padding: 0.5pt 0 0.5pt 0.2pt; font-size: 6.0pt; line-height: 1.0; }
  .checkbox {
    display: inline-block;
    width: 6.5pt;
    height: 6.5pt;
    border: 0.85pt solid #2a2a2a;
    border-radius: 0.8pt;
    background: #ffffff;
    vertical-align: middle;
  }
  table.card-pair td.name-cell {
    vertical-align: middle;
    padding: 0.5pt 0.3pt 0.5pt 0.4pt;
    font-size: 6.35pt;
    font-weight: 600;
    color: #181818;
    line-height: 1.04;
    white-space: nowrap;
  }

  .tally-header {
    margin-top: 3.5pt;
    margin-bottom: 2.5pt;
    border-top: 1.1pt solid #4d4d4d;
    border-bottom: 0.75pt solid #666666;
    background: #f1f0ec;
    padding: 2.2pt 5.5pt;
  }
  table.tally-head-tbl { width: 100%; border-collapse: collapse; }
  .tally-title { font-size: 7.8pt; font-weight: 800; letter-spacing: 0.07em; color: #1c1c1c; }
  .tally-hint { text-align: right; font-size: 6.2pt; color: #4a4a4a; }

  table.tally-cols { width: 100%; border-collapse: collapse; table-layout: fixed; margin-bottom: 4pt; }
  table.tally-cols > tbody > tr > td.t-col { width: 33.33%; vertical-align: top; padding: 0 2.8pt; }
  table.tally-cols > tbody > tr > td.t-col:first-child { padding: 0 4.2pt 0 0; }
  table.tally-cols > tbody > tr > td.t-col:last-child { padding: 0 0 0 4.2pt; }

  .t-group { border: 0.9pt solid #555555; border-radius: 2pt; }
  .t-group.phys { border-color: #9e3c3a; }
  .t-group.ment { border-color: #4a6b8a; }
  .t-group.emot { border-color: #c48a34; }

  .t-group-head { font-size: 7.1pt; font-weight: 800; letter-spacing: 0.07em; text-align: center; padding: 2pt 3pt; border-bottom: 0.7pt solid #888888; }
  .phys .t-group-head { background: #f5e6e5; color: #7e2826; border-bottom-color: #c89a99; }
  .ment .t-group-head { background: #e8f0f6; color: #314d68; border-bottom-color: #9fb5ca; }
  .emot .t-group-head { background: #faf1df; color: #8c5f18; border-bottom-color: #d9bd8a; }

  table.t-grid { width: 100%; border-collapse: collapse; table-layout: fixed; }
  table.t-grid td { border-right: 0.55pt solid #cccccc; border-bottom: 0.55pt solid #cccccc; padding: 2pt 3.5pt 1.6pt 3.5pt; vertical-align: top; background: #ffffff; }
  table.t-grid td:last-child { border-right: none; }
  table.t-grid tr.last-row td { border-bottom: none; }
  .t-subhead td { background: #fafafa; font-size: 5.7pt; font-weight: 700; letter-spacing: 0.05em; color: #555555; padding: 1.2pt 3.5pt; border-bottom: 0.55pt solid #d0d0d0; }
  .t-label { font-size: 6.4pt; font-weight: 800; color: #222222; line-height: 1.05; }
  .phys .t-label { color: #7e2826; }
  .ment .t-label { color: #314d68; }
  .emot .t-label { color: #8c5f18; }
  .t-base { font-size: 5.4pt; font-weight: 400; color: #666666; float: right; }
  .t-box-pool { height: 25pt; }
  .t-box-attr { height: 26pt; }
  .t-box-skill { height: 23.5pt; }
  .t-sign { font-size: 5.5pt; color: #999999; margin-top: 1pt; }

  .align-group { border: 0.9pt solid #4d4d4d; border-radius: 2pt; }
  table.align-tbl { width: 100%; border-collapse: collapse; table-layout: fixed; }
  table.align-tbl td { width: 25%; border-right: 0.55pt solid #cccccc; padding: 2pt 4.5pt; vertical-align: top; height: 29pt; }
  table.align-tbl td:last-child { border-right: none; }
  .align-head { background: #f1f0ec; font-size: 6.6pt; font-weight: 800; letter-spacing: 0.06em; color: #2a2a2a; padding: 1.8pt 5.5pt; border-bottom: 0.65pt solid #b8b8b8; }
  .align-lbl { font-size: 6.8pt; font-weight: 800; color: #222222; }

  /* === PAGES 3-4: EXAMPLE BUILDS === */
  .pg-card {
    border: 0.9pt solid #666666;
    border-radius: 2pt;
    padding: 9pt 11pt 10pt;
    background: #ffffff;
    height: 112mm;
    position: relative;
  }

  .cut-line {
    height: 8.5mm;
    position: relative;
    text-align: center;
  }
  .cut-rule {
    border-top: 0.8pt dashed #888888;
    position: absolute;
    left: 0;
    right: 0;
    top: 4.2mm;
  }
  .cut-label {
    display: inline-block;
    background: #ffffff;
    padding: 0 7pt;
    font-size: 6.5pt;
    color: #666666;
    letter-spacing: 0.06em;
    text-transform: uppercase;
    position: relative;
    top: 2.3mm;
  }

  table.pg-head {
    width: 100%;
    border-collapse: collapse;
    border-bottom: 1pt solid #4d4d4d;
    padding-bottom: 4pt;
    margin-bottom: 5pt;
  }
  table.pg-head td { vertical-align: top; padding-bottom: 3.5pt; }
  .pg-arch { font-size: 13pt; font-weight: 800; color: #1c1c1c; letter-spacing: 0.01em; line-height: 1.1; }
  .pg-name { font-size: 8.6pt; font-weight: 700; color: #4a4a4a; margin-top: 1.5pt; }
  .pg-align-cell { text-align: right; width: 138pt; }
  .pg-align-badge {
    display: inline-block;
    border: 0.9pt solid #333333;
    background: #f1f0ec;
    font-size: 7.8pt;
    font-weight: 800;
    letter-spacing: 0.05em;
    text-transform: uppercase;
    padding: 1.5pt 6pt;
    color: #1c1c1c;
  }
  .pg-align-tally { font-size: 7pt; color: #555555; margin-top: 2pt; }

  .pg-concept { font-size: 8.3pt; font-style: italic; color: #363636; margin-bottom: 6pt; line-height: 1.3; }

  table.stat-grid { width: 100%; border-collapse: collapse; table-layout: fixed; margin-bottom: 6pt; }
  table.stat-grid td { vertical-align: top; padding-right: 4pt; }
  table.stat-grid td:last-child { padding-right: 0; }

  .stat-box { border: 0.8pt solid #555555; border-radius: 2pt; padding: 3pt 4.5pt; background: #f8f7f3; }
  .stat-box.phys { border-color: #9e3c3a; background: #fcf5f5; }
  .stat-box.ment { border-color: #4a6b8a; background: #f3f7fa; }
  .stat-box.emot { border-color: #c48a34; background: #fdf8ed; }
  .stat-box-title {
    font-size: 6.7pt;
    font-weight: 800;
    text-transform: uppercase;
    letter-spacing: 0.06em;
    color: #333333;
    margin-bottom: 1.5pt;
    border-bottom: 0.5pt solid #bbbbbb;
    padding-bottom: 1pt;
  }
  .stat-box.phys .stat-box-title { color: #7e2826; border-bottom-color: #d6a2a1; }
  .stat-box.ment .stat-box-title { color: #314d68; border-bottom-color: #a6bdd1; }
  .stat-box.emot .stat-box-title { color: #8c5f18; border-bottom-color: #dfbe89; }

  table.kv { width: 100%; border-collapse: collapse; }
  table.kv td { font-size: 7.7pt; line-height: 1.24; padding: 0.3pt 0; color: #222222; }
  table.kv td.v { text-align: right; font-weight: 800; }

  .sub-head {
    font-size: 7pt;
    font-weight: 800;
    text-transform: uppercase;
    letter-spacing: 0.06em;
    color: #333333;
    margin-bottom: 2.5pt;
  }

  .skill-strip { margin-bottom: 5.5pt; line-height: 1.4; }
  .sk-chip {
    display: inline-block;
    font-size: 7.4pt;
    font-weight: 700;
    background: #f5f5f5;
    border: 0.6pt solid #666666;
    border-radius: 1.5pt;
    color: #1f1f1f;
    padding: 0.9pt 3.5pt;
    margin: 0 2pt 1.8pt 0;
  }

  table.hooks { width: 100%; border-collapse: collapse; table-layout: fixed; }
  table.hooks th {
    font-size: 6.6pt;
    font-weight: 800;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    background: #f1f0ec;
    border: 0.5pt solid #666666;
    padding: 1.6pt 3.5pt;
    text-align: left;
    color: #222222;
  }
  table.hooks td {
    font-size: 7pt;
    line-height: 1.18;
    border: 0.45pt solid #c0c0c0;
    padding: 1.6pt 3.5pt;
    color: #262626;
  }
  table.hooks tr.alt td { background: #faf9f6; }

  .card-foot {
    position: absolute;
    left: 11pt;
    right: 11pt;
    bottom: 4.5pt;
    font-size: 6.2pt;
    color: #666666;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    text-align: right;
  }

  @page {
    size: 215.9mm 279.4mm;
    margin: 0;
  }

  @media print {
    html, body { background: #ffffff; margin: 0; padding: 0; }
    .toolbar { display: none !important; }
    .bk-page { margin: 0; }
  }
</style>
</head>
<body>
  <div class="toolbar">
    <table>
      <tr>
        <td><strong>Beginnings</strong> <span style="color:#666666;margin-left:6px;">{{.TotalPages}} US Letter pages &middot; Rules + Supplemental Worksheet &amp; {{.ExampleCount}} Example Builds{{if .Booklet}} &middot; Booklet Order (8, 1, 2, 7, 6, 3, 4, 5){{end}}</span></td>
        <td class="btn-cell"><button type="button" onclick="window.print()">Print Booklet</button></td>
      </tr>
    </table>
  </div>

  {{range .OrderedPages}}
  {{if eq .Kind "rules"}}
  <section class="bk-page{{if .IsVerso}} verso{{end}}{{if .IsRecto}} recto{{end}}{{if .IsLast}} last{{end}}">
    <div class="bk-frame">
      <div class="bk-frame-inner rules-inner">
        <div class="bk-banner">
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
                <li>Take a blank Character Sheet and a copy of the <strong>Beginnings Worksheet</strong> (back cover, Page {{$.TotalPages}}).</li>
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
              <p style="text-align:center;margin:7pt 0 3pt;font-size:10.8pt;font-weight:800;letter-spacing:0.03em;color:#1c1c1c;">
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

        <div class="bk-foot">
          <table>
            <tr>
              <td>Modular TTRPG &middot; Beginnings &middot; Rules</td>
              <td class="r">Page 1 / {{$.TotalPages}}</td>
            </tr>
          </table>
        </div>
      </div>
    </div>
  </section>
  {{else if eq .Kind "worksheet"}}
  <section class="bk-page ws-borderless{{if .IsVerso}} verso{{end}}{{if .IsRecto}} recto{{end}}{{if .IsLast}} last{{end}}">
        <table class="supp-band">
          <tr>
            <td>
              <div class="supp-title">Beginnings Worksheet</div>
              <div class="supp-sub">Check each path taken; tally bonuses below. Hand a copy to your GM to look up hooks.</div>
            </td>
            <td class="supp-right" style="width:205pt;">Player / Character:<span class="ws-line"></span></td>
          </tr>
        </table>

        {{range $.WorksheetSections}}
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

    <div class="ws-foot-tag{{if .IsVerso}} left{{else}} right{{end}}">Page {{$.TotalPages}} / {{$.TotalPages}}</div>
  </section>
  {{else if eq .Kind "pregen"}}
  <section class="bk-page{{if .IsVerso}} verso{{end}}{{if .IsRecto}} recto{{end}}{{if .IsLast}} last{{end}}">
    <div class="bk-frame">
      <div class="bk-frame-inner">
        <table class="supp-band">
          <tr>
            <td><div class="supp-title">Example Builds</div></td>
            <td class="supp-right"><span class="supp-tag">Supplemental</span></td>
          </tr>
        </table>

        {{template "pgCardRules" .PreGen.Top}}
        <div class="cut-line">
          <div class="cut-rule"></div>
          <div class="cut-label">&#9986; {{.PreGen.CutLabel}} &#9986;</div>
        </div>
        {{if .PreGen.Bottom}}
        {{template "pgCardRules" .PreGen.Bottom}}
        {{end}}

        <div class="bk-foot">
          <table>
            <tr>
              {{if .IsVerso}}
              <td class="l-pg">Page {{.PreGen.PageNumber}} / {{.PreGen.TotalPages}}</td>
              <td class="r-lbl">Modular TTRPG &middot; Beginnings &middot; Supplemental &middot; Example Builds</td>
              {{else}}
              <td>Modular TTRPG &middot; Beginnings &middot; Supplemental &middot; Example Builds</td>
              <td class="r">Page {{.PreGen.PageNumber}} / {{.PreGen.TotalPages}}</td>
              {{end}}
            </tr>
          </table>
        </div>
      </div>
    </div>
  </section>
  {{end}}
  {{end}}
</body>
</html>

{{define "pgCardRules"}}
<div class="pg-card">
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
{{end}}
`))
