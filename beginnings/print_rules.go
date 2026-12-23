package beginnings

import (
	"html/template"
	"io"
)

// RenderRulesHTML renders a crisp, ink-saving, 1-page US Letter Diataxis How-To
// guide for playing Beginnings, matching docs/character-sheet.png and
// beginnings/print/cards.html. Uses WeasyPrint 61-safe HTML tables only.
func RenderRulesHTML(w io.Writer) error {
	return rulesTmpl.Execute(w, nil)
}

var rulesTmpl = template.Must(template.New("rules").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>Beginnings — How to Play</title>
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
    padding: 11pt 16pt 18pt;
    position: relative;
  }

  .banner {
    text-align: center;
    background: #eceae4;
    border-top: 1.2pt solid #585858;
    border-bottom: 1.2pt solid #585858;
    padding: 7pt 11pt 6pt;
    margin-bottom: 8pt;
  }

  .banner h1 {
    font-size: 18pt;
    font-weight: 800;
    letter-spacing: 0.05em;
    color: #1f1f1f;
    text-transform: uppercase;
    margin-bottom: 2.5pt;
  }

  .banner .subtitle {
    font-size: 9.5pt;
    color: #4d4d4d;
    letter-spacing: 0.04em;
    text-transform: uppercase;
    font-weight: 700;
  }

  .goal-box {
    border-left: 3pt solid #585858;
    background: #f8f7f3;
    padding: 5.5pt 10pt;
    margin-bottom: 9pt;
    font-size: 9.8pt;
    line-height: 1.38;
    color: #222222;
  }

  .step-table {
    width: 100%;
    border-collapse: collapse;
    margin-bottom: 7.5pt;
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
    padding-left: 6pt;
    border-bottom: 0.6pt solid #dcd9d0;
    padding-bottom: 6pt;
  }

  .step-table.no-rule .step-body-cell {
    border-bottom: none;
    padding-bottom: 2pt;
  }

  .step-title {
    font-size: 11.2pt;
    font-weight: 800;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    color: #1f1f1f;
    margin-bottom: 2.5pt;
  }

  p {
    font-size: 9.2pt;
    line-height: 1.32;
    color: #2a2a2a;
    margin-bottom: 3pt;
  }

  ul.clean-list {
    margin: 2pt 0 0 15pt;
    padding: 0;
  }

  ul.clean-list li {
    font-size: 9.2pt;
    line-height: 1.32;
    color: #2a2a2a;
    margin-bottom: 2pt;
  }

  ol.sub-steps {
    margin: 3pt 0 4pt 16pt;
    padding: 0;
    list-style-type: lower-alpha;
  }

  ol.sub-steps li {
    font-size: 9.2pt;
    line-height: 1.32;
    color: #2a2a2a;
    margin-bottom: 3pt;
  }

  .fate-strip {
    width: 100%;
    border-collapse: collapse;
    table-layout: fixed;
    margin: 3pt 0 4pt;
  }

  .fate-strip td {
    border: 0.65pt solid #b8b5ac;
    background: #faf9f6;
    padding: 3.5pt 6pt;
    vertical-align: top;
    font-size: 8.6pt;
    line-height: 1.28;
  }

  .fate-label {
    font-weight: 800;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    font-size: 8.5pt;
    color: #222222;
    display: block;
    margin-bottom: 1.5pt;
  }

  .round-note {
    font-size: 9.2pt;
    line-height: 1.35;
    color: #3d3d3d;
    background: #f5f4ef;
    border: 0.5pt solid #ccc8be;
    padding: 3pt 7pt;
    margin-top: 3pt;
  }

  .key-box {
    margin-top: 6pt;
    border: 0.9pt solid #585858;
    background: #faf9f6;
    padding: 6.5pt 10pt 5.5pt;
  }

  .key-title {
    font-size: 9.2pt;
    font-weight: 800;
    text-transform: uppercase;
    letter-spacing: 0.06em;
    color: #222222;
    margin-bottom: 4pt;
    border-bottom: 0.6pt solid #c8c5bc;
    padding-bottom: 2.5pt;
  }

  .pill-row {
    width: 100%;
    border-collapse: collapse;
    table-layout: fixed;
    margin-bottom: 5pt;
  }

  .pill-row td {
    vertical-align: middle;
    font-size: 8pt;
    color: #333333;
    padding: 1pt 3pt 1pt 0;
  }

  .mod {
    display: inline-block;
    font-size: 8.5pt;
    font-weight: 700;
    line-height: 1.1;
    padding: 1.6pt 4.5pt;
    margin-right: 4pt;
    border: 0.75pt solid #585858;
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

  .mod.align {
    border-color: #3f3f3f;
    background: #efefef;
    color: #1f1f1f;
  }

  .mod.neg {
    border-style: dashed;
  }

  .key-note {
    font-size: 8.3pt;
    line-height: 1.25;
    color: #444444;
    font-style: italic;
    margin-bottom: 0;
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
        <td><strong>Beginnings &mdash; How to Play</strong> <span style="color:#666666;margin-left:6px;">1 US Letter page &middot; Ink-saving edition</span></td>
        <td class="btn-cell"><button type="button" onclick="window.print()">Print Guide</button></td>
      </tr>
    </table>
  </div>

  <section class="sheet">
    <div class="frame">
      <div class="frame-inner">
        <div class="banner">
          <h1>Beginnings &mdash; How to Play</h1>
          <div class="subtitle">Player Quick-Start Guide &middot; Core Modular TTRPG</div>
        </div>

        <div class="goal-box">
          <strong>Goal:</strong> Build your character&rsquo;s backstory and starting stats by playing through <strong>3 Acts</strong> (3 hooks per Act = <strong>9 cards total</strong>).
        </div>

        <table class="step-table">
          <tr>
            <td class="step-badge-cell"><span class="step-badge">1</span></td>
            <td class="step-body-cell">
              <div class="step-title">Set Up</div>
              <ul class="clean-list">
                <li>Take a blank Character Sheet: <strong>Body / Mind / Emotion = 10</strong>, all <strong>Attributes = 10</strong>, all <strong>Skills = 0</strong>, and all <strong>Alignments = 0</strong>.</li>
                <li>Separate the cards into the <strong>Act I</strong>, <strong>Act II</strong>, and <strong>Act III</strong> decks and shuffle each pile.</li>
                <li>Deal <strong>Players + 2</strong> cards face up from the <strong>Act I</strong> deck to form the row.</li>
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
                <li><strong>Pick a card</strong> from the face-up row (skip any card whose requirement you don&rsquo;t meet).</li>
                <li><strong>Optional &mdash; spend a Fate token</strong> (3 per Act) for one of three effects:
                  <table class="fate-strip">
                    <tr>
                      <td><span class="fate-label">Cycle</span>Send one card in the row to the bottom of the deck and flip a replacement.</td>
                      <td><span class="fate-label">Hold</span>Pin a card in the row so it stays out instead of being shuffled back.</td>
                      <td><span class="fate-label">Push</span>Add <strong>+2</strong> to a check roll.</td>
                    </tr>
                  </table>
                </li>
                <li><strong>Choose one of the two paths</strong> after reading the circumstance. Multiple players may pick the same path to share a backstory tie. If the path lists a check, roll <strong>1d10 + Stat/Skill</strong> &mdash; when players share a path, the <strong>highest total check</strong> resolves it for everyone walking it.</li>
                <li><strong>Apply every pill</strong> on your chosen path to your Character Sheet, and add <strong>+1</strong> to that path&rsquo;s Alignment tally.</li>
                <li><strong>Write a brief hook note</strong> on the back of your sheet to record what happened. That fills <strong>1 of your 3 slots</strong> for the Act.</li>
              </ol>
              <div class="round-note"><strong>End of Round:</strong> Shuffle passed cards and any unpinned cards back into the current Act&rsquo;s deck, then deal a fresh row of <strong>Players + 2</strong> cards.</div>
            </td>
          </tr>
        </table>

        <table class="step-table">
          <tr>
            <td class="step-badge-cell"><span class="step-badge">3</span></td>
            <td class="step-body-cell">
              <div class="step-title">Finish an Act</div>
              <p>Once every player has completed <strong>3 cards</strong> for the current Act, clear the row, reset every player&rsquo;s Fate tokens back to <strong>3</strong>, and deal a new row from the next deck:</p>
              <p style="text-align:center;margin:5pt 0 2pt;font-size:10.5pt;font-weight:800;letter-spacing:0.03em;color:#1f1f1f;">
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
              <p>After <strong>9 cards total</strong>, add up your final <strong>Status Pools</strong>, <strong>Attributes</strong>, and <strong>Skills</strong>. Compare your Alignment tallies across both axes (<strong>Law vs. Chaos</strong> and <strong>Good vs. Evil</strong>): your highest tally sets your starting alignment &mdash; <strong>ties mean Neutral</strong>.</p>
            </td>
          </tr>
        </table>

        <div class="key-box">
          <div class="key-title">Card Key</div>
          <table class="pill-row">
            <tr>
              <td style="width:20%;"><span class="mod phys">Physical</span></td>
              <td style="width:19%;"><span class="mod ment">Mental</span></td>
              <td style="width:21%;"><span class="mod emot">Emotional</span></td>
              <td style="width:20%;"><span class="mod neg">&minus;1 Bane</span></td>
              <td style="width:20%;"><span class="mod align">+1 Align</span></td>
            </tr>
            <tr>
              <td>Crimson: Body &amp; STR/DEX/END</td>
              <td>Slate Blue: Mind &amp; INT/WIT/RES</td>
              <td>Gold: Emotion &amp; CHA/EMP/PRE</td>
              <td>Dashed border: penalty (&minus;)</td>
              <td>Charcoal: running tally</td>
            </tr>
          </table>
          <p class="key-note">Alignment is a running tally across all 9 cards &mdash; not a permanent label from any single choice.</p>
        </div>

        <div class="page-foot">
          <table>
            <tr>
              <td>Beginnings &middot; Core Modular TTRPG</td>
              <td class="r">Player How-To Guide &middot; Page 1 / 1</td>
            </tr>
          </table>
        </div>
      </div>
    </div>
  </section>
</body>
</html>
`))
