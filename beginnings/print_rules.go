package beginnings

import (
	"html/template"
	"io"
)

// RenderRulesHTML renders a crisp, ink-saving, 2-page US Letter printable HTML
// rules reference for Beginnings matching docs/character-sheet.png and
// beginnings/print/cards.html. Uses WeasyPrint 61-safe HTML tables only.
func RenderRulesHTML(w io.Writer) error {
	return rulesTmpl.Execute(w, nil)
}

var rulesTmpl = template.Must(template.New("rules").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>Beginnings — Player Rules &amp; Quick Reference</title>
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
    padding: 10mm 13mm 9.5mm;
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
    height: 259.9mm;
    border: 1.1pt solid #585858;
    padding: 2pt;
    background: #ffffff;
    position: relative;
  }

  .frame-inner {
    height: 100%;
    border: 0.45pt solid #999999;
    padding: 7pt 11pt 18pt;
    position: relative;
  }

  .banner {
    text-align: center;
    background: #eceae4;
    border-top: 1.1pt solid #585858;
    border-bottom: 1.1pt solid #585858;
    padding: 5pt 9pt 4.5pt;
    margin-bottom: 7pt;
  }

  .banner h1 {
    font-size: 16.5pt;
    font-weight: 800;
    letter-spacing: 0.04em;
    color: #1f1f1f;
    text-transform: uppercase;
    margin-bottom: 2pt;
  }

  .banner .subtitle {
    font-size: 8.5pt;
    color: #555555;
    letter-spacing: 0.03em;
  }

  .banner.compact {
    padding: 4pt 9pt;
    margin-bottom: 6.5pt;
  }

  .banner.compact h1 {
    font-size: 13.5pt;
    margin-bottom: 0;
  }

  .section {
    margin-bottom: 4.5pt;
  }

  .sec-head {
    font-size: 8.6pt;
    font-weight: 800;
    text-transform: uppercase;
    letter-spacing: 0.06em;
    color: #222222;
    border-bottom: 0.9pt solid #585858;
    padding-bottom: 1.5pt;
    margin-bottom: 3.5pt;
  }

  p {
    font-size: 8pt;
    line-height: 1.24;
    color: #2a2a2a;
    margin-bottom: 2.5pt;
  }

  p:last-child {
    margin-bottom: 0;
  }

  ul, ol {
    margin: 2pt 0 3pt 14pt;
    padding: 0;
  }

  li {
    font-size: 8pt;
    line-height: 1.24;
    color: #2a2a2a;
    margin-bottom: 1.8pt;
  }

  table.two-col {
    width: 100%;
    border-collapse: collapse;
    table-layout: fixed;
    margin-bottom: 3pt;
  }

  table.two-col td {
    vertical-align: top;
    width: 50%;
  }

  table.two-col td.col-l {
    padding-right: 6pt;
  }

  table.two-col td.col-r {
    padding-left: 6pt;
  }

  .box {
    border: 0.7pt solid #888888;
    padding: 4pt 6pt;
    background: #ffffff;
    margin-bottom: 4pt;
  }

  .box.tint {
    background: #f9f8f5;
  }

  .box.phys {
    border-color: #9e3c3a;
    background: #fdf5f5;
  }

  .box.ment {
    border-color: #4a6b8a;
    background: #f3f7fa;
  }

  .box.emot {
    border-color: #c48a34;
    background: #fdf8ed;
  }

  .box.opt {
    border-style: dashed;
    border-color: #666666;
    background: #fafaf8;
  }

  .box-title {
    font-size: 8.4pt;
    font-weight: 800;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    color: #222222;
    margin-bottom: 3pt;
  }

  .box.phys .box-title { color: #6b2321; }
  .box.ment .box-title { color: #274159; }
  .box.emot .box-title { color: #7a5010; }

  .mod {
    display: inline-block;
    font-size: 7.4pt;
    font-weight: 700;
    line-height: 1.04;
    padding: 0.8pt 2.8pt;
    margin: 0 2pt 1.5pt 0;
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

  .mod.align {
    border-color: #3f3f3f;
    background: #efefef;
    color: #1f1f1f;
  }

  .mod.neg {
    border-style: dashed;
  }

  table.data {
    width: 100%;
    border-collapse: collapse;
    table-layout: fixed;
    margin-top: 2pt;
    margin-bottom: 4pt;
  }

  table.data th {
    font-size: 8pt;
    font-weight: 800;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    background: #eceae4;
    color: #222222;
    border: 0.6pt solid #585858;
    padding: 2.4pt 4pt;
    text-align: left;
  }

  table.data th.num,
  table.data td.num {
    text-align: center;
  }

  table.data td {
    font-size: 7.8pt;
    line-height: 1.18;
    border: 0.5pt solid #bbbbbb;
    padding: 1.9pt 4pt;
    vertical-align: top;
    color: #222222;
  }

  table.data tr.alt td {
    background: #faf9f6;
  }

  table.align-grid {
    width: 100%;
    border-collapse: collapse;
    table-layout: fixed;
  }

  table.align-grid td {
    width: 50%;
    vertical-align: top;
    padding: 3.8pt 5.5pt;
    border: 0.6pt solid #aaaaaa;
    font-size: 7.8pt;
    line-height: 1.22;
  }

  table.align-grid .atitle {
    font-size: 8.8pt;
    font-weight: 800;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    color: #1f1f1f;
    margin-bottom: 2pt;
  }

  .sample-card {
    border: 0.85pt solid #585858;
    padding: 2pt;
    background: #ffffff;
  }

  .sample-card-inner {
    border: 0.4pt solid #999999;
    padding: 4pt 5.5pt;
  }

  .sample-head {
    width: 100%;
    border-collapse: collapse;
    margin-bottom: 2pt;
  }

  .sample-head td {
    font-size: 7.5pt;
    font-weight: 700;
    color: #666666;
    text-transform: uppercase;
    letter-spacing: 0.05em;
  }

  .sample-head td.r {
    text-align: right;
  }

  .sample-title {
    font-size: 9pt;
    font-weight: 800;
    text-align: center;
    background: #eceae4;
    border-top: 0.6pt solid #585858;
    border-bottom: 0.6pt solid #585858;
    padding: 2pt 4pt;
    margin-bottom: 3pt;
  }

  .sample-path {
    border: 0.45pt solid #cccccc;
    padding: 2.5pt 4pt;
  }

  .sample-path-name {
    font-size: 8.2pt;
    font-weight: 800;
    margin-bottom: 1.5pt;
  }

  .sample-hook {
    font-size: 7.6pt;
    line-height: 1.16;
    color: #333333;
    margin-bottom: 2pt;
  }

  .page-foot {
    position: absolute;
    left: 13pt;
    right: 13pt;
    bottom: 5pt;
    border-top: 0.5pt solid #cccccc;
    padding-top: 2.5pt;
  }

  .page-foot table {
    width: 100%;
    border-collapse: collapse;
  }

  .page-foot td {
    font-size: 7.2pt;
    color: #666666;
    text-transform: uppercase;
    letter-spacing: 0.04em;
  }

  .page-foot td.r {
    text-align: right;
  }

  .small-note {
    font-size: 7.8pt;
    line-height: 1.3;
    color: #555555;
    font-style: italic;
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
        <td><strong>Beginnings — Printable Player Rules</strong> <span style="color:#666666;margin-left:6px;">2 US Letter pages · Ink-saving edition</span></td>
        <td class="btn-cell"><button type="button" onclick="window.print()">Print Rules</button></td>
      </tr>
    </table>
  </div>

  <!-- PAGE 1 -->
  <section class="sheet">
    <div class="frame">
      <div class="frame-inner">
        <div class="banner">
          <h1>Beginnings</h1>
          <div class="subtitle">Character Creation Story Game &middot; Core Modular TTRPG &middot; 3 Acts &times; 3 Hooks (9 Cards per Character)</div>
        </div>

        <div class="section">
          <div class="sec-head">1. Overview &amp; Setup</div>
          <p><strong>Beginnings</strong> is a solo or cooperative character-creation game played before Session 1. Over three life stages, players draft <strong>9 Story Hook cards</strong> (3 per Act) to turn a blank Core Modular Character Sheet into a finished hero with permanent stats, an alignment leaning, and <strong>9 Character Hooks</strong> for the GM's notes.</p>
          <table class="two-col" style="margin-top:4pt;">
            <tr>
              <td class="col-l">
                <div class="box tint">
                  <div class="box-title">Starting Character Sheet</div>
                  <ul>
                    <li><strong>Status Pools:</strong> Body <strong>10</strong>, Mind <strong>10</strong>, Emotion <strong>10</strong></li>
                    <li><strong>Core Attributes (9):</strong> All start at <strong>10</strong></li>
                    <li><strong>Skills (18):</strong> All start at Rank <strong>0</strong></li>
                    <li><strong>Alignments:</strong> Start at <strong>0</strong> (Law, Chaos, Good, Evil)</li>
                  </ul>
                </div>
              </td>
              <td class="col-r">
                <div class="box tint">
                  <div class="box-title">Table Setup</div>
                  <ul>
                    <li>Separate the 108-card deck into <strong>Act I</strong>, <strong>Act II</strong>, and <strong>Act III</strong> piles (36 cards each) and shuffle each pile.</li>
                    <li>Give every player <strong>3 Fate tokens</strong> at the start of each Act.</li>
                    <li>Prepare a <strong>d10</strong> and a blank Character Sheet (plus scratch space for your 9 Character Hooks).</li>
                  </ul>
                </div>
              </td>
            </tr>
          </table>
        </div>

        <div class="section">
          <div class="sec-head">2. How to Play &mdash; Locked-In Core Loop</div>
          <p>Play through <strong>Act I (Child)</strong>, then <strong>Act II (Adolescent)</strong>, then <strong>Act III (Young Adult)</strong>. Each Act continues until every player has filled <strong>3 Hook slots</strong> for that Act.</p>
          <ol>
            <li><strong>Deal the Row:</strong> Flip <strong>Player Count + 2</strong> Story Hook cards face up from the current Act's deck.</li>
            <li><strong>Spend Fate Tokens (Optional):</strong> Each player has <strong>3 Fate tokens per Act</strong>. Spend 1 token to:
              <br><strong>Cycle</strong> (send an unwanted card from the row to the bottom of the deck and flip a replacement),
              <strong>Hold</strong> (pin a card so it is <em>not</em> shuffled back at the end of the round), or
              <strong>Push</strong> (add <strong>+2</strong> to a check).</li>
            <li><strong>Simultaneous Path Selection:</strong> Players choose an eligible Hook card and one of its two paths. Multiple players may share the same path on the same card (forging a shared backstory tie).</li>
            <li><strong>Resolve Checks (1d10 + Stat/Skill):</strong> Everyone on a path rolls; the <strong>highest total check</strong> resolves the path for everyone walking it. Passing fills <strong>1 of 3 slots</strong> for the Act, applies all path modifiers (including <strong>+1</strong> to that path's Alignment), and lets you record the Character Hook note.</li>
            <li><strong>End of Round:</strong> Shuffle passed cards and any unpinned cards back into the current Act's deck, then deal a new row.</li>
          </ol>
        </div>

        <div class="section">
          <div class="sec-head">3. Reading a Story Hook Card</div>
          <p>Every card names a <strong>neutral circumstance</strong> with two contrasting paths. Color-coded pills at the bottom of each path match the Core Modular Character Sheet, and <strong>dashed borders</strong> always mean a <strong>&minus;1 Bane</strong> (penalty).</p>
          <table class="two-col" style="margin-top:4pt;">
            <tr>
              <td class="col-l">
                <div class="sample-card">
                  <div class="sample-card-inner">
                    <table class="sample-head"><tr><td>Act I</td><td class="r">Origin</td></tr></table>
                    <div class="sample-title">Sample Circumstance</div>
                    <div class="sample-path">
                      <div class="sample-path-name">Path Name</div>
                      <div class="sample-hook">Brief narrative hook describing how your character met the moment. Record it in your GM notes.</div>
                      <div>
                        <span class="mod phys">+1 Body</span><span class="mod ment neg">-1 Mind</span><span class="mod phys">+1 STR</span><span class="mod emot">+1 Insight</span><span class="mod align">+1 Law</span>
                      </div>
                    </div>
                  </div>
                </div>
              </td>
              <td class="col-r">
                <div class="box">
                  <div class="box-title">Pill Legend</div>
                  <p style="margin-bottom:1.8pt;"><span class="mod phys">Physical</span> Body pool, STR/DEX/END, physical skills</p>
                  <p style="margin-bottom:1.8pt;"><span class="mod ment">Mental</span> Mind pool, INT/WIT/RES, mental skills</p>
                  <p style="margin-bottom:1.8pt;"><span class="mod emot">Emotional</span> Emotion pool, CHA/EMP/PRE, social skills</p>
                  <p style="margin-bottom:1.8pt;"><span class="mod align">+1 Alignment</span> Running spectrum point (not a fixed label)</p>
                  <p><span class="mod neg">-1 Bane</span> Dashed border = negative modifier (penalty)</p>
                </div>
              </td>
            </tr>
          </table>
          <p class="small-note" style="margin-top:2pt;"><strong>Boons &amp; Banes Note:</strong> During <em>Beginnings</em>, Boons (<code>+</code>) and Banes (<code>&minus;</code>) may modify Status Max, Attributes, or Skills. After <em>Beginnings</em> ends, only <strong>Skills</strong> take Boons and Banes in play.</p>
        </div>

        <div class="section">
          <div class="sec-head">4. Alignments &mdash; Running Spectrum &amp; Player Guide</div>
          <p>Alignment is a <strong>running score</strong> across all 9 cards, not a permanent label from any single card. Taking one <strong>+1 Evil</strong> path does <em>not</em> make your character Evil &mdash; compare your final tallies across both axes (<strong>Law vs. Chaos</strong> and <strong>Good vs. Evil</strong>). Ties count as <strong>Neutral</strong>.</p>
          <table class="align-grid" style="margin-top:4pt;">
            <tr>
              <td>
                <div class="atitle">Lawful</div>
                Seeks structure and authority; often uncomfortable not knowing what to do next or facing situations they can't predict or control.
              </td>
              <td>
                <div class="atitle">Chaotic</div>
                Resists structure and authority, dislikes following rules, and values freedom.
              </td>
            </tr>
            <tr>
              <td>
                <div class="atitle">Good</div>
                Values improving the lives of others and feels uncomfortable with violence; often struggles with the reality of hurting others to protect the people they care about in harsh environments.
              </td>
              <td>
                <div class="atitle">Evil</div>
                Enjoys despicable, depraved, or selfish behavior; feels uncomfortable allowing others to get the better of them (as they see it) or passing up any possible advantage they can take.
              </td>
            </tr>
          </table>
        </div>

        <div class="page-foot">
          <table>
            <tr>
              <td>Beginnings Player Rules &middot; Core Modular TTRPG</td>
              <td class="r">Page 1 / 2</td>
            </tr>
          </table>
        </div>
      </div>
    </div>
  </section>

  <!-- PAGE 2 -->
  <section class="sheet last">
    <div class="frame">
      <div class="frame-inner">
        <div class="banner compact">
          <h1>Beginnings &mdash; Bounds, Quick Reference &amp; GM Notes</h1>
        </div>

        <div class="section">
          <div class="sec-head">5. Three Acts &amp; Card Progression</div>
          <table class="data">
            <thead>
              <tr>
                <th style="width:24%;">Act (Life Stage)</th>
                <th class="num" style="width:12%;">Hooks</th>
                <th class="num" style="width:13%;">Status Net</th>
                <th class="num" style="width:13%;">Ability Net</th>
                <th class="num" style="width:13%;">Skill Net</th>
                <th style="width:25%;">Gate Rules</th>
              </tr>
            </thead>
            <tbody>
              <tr>
                <td><strong>Act I &mdash; Child</strong></td>
                <td class="num">3 cards</td>
                <td class="num"><strong>0</strong></td>
                <td class="num"><strong>+2</strong></td>
                <td class="num"><strong>+1</strong></td>
                <td>No alignment gates.</td>
              </tr>
              <tr class="alt">
                <td><strong>Act II &mdash; Adolescent</strong></td>
                <td class="num">3 cards</td>
                <td class="num"><strong>0</strong></td>
                <td class="num"><strong>+2</strong></td>
                <td class="num"><strong>+2</strong></td>
                <td>May gate on alignment or prior Act I hooks.</td>
              </tr>
              <tr>
                <td><strong>Act III &mdash; Young Adult</strong></td>
                <td class="num">3 cards</td>
                <td class="num"><strong>+1</strong></td>
                <td class="num"><strong>+1</strong></td>
                <td class="num"><strong>+3</strong></td>
                <td>May gate on alignment or prior hooks; bridges to campaign.</td>
              </tr>
              <tr class="alt">
                <td><strong>9-Card Totals</strong></td>
                <td class="num"><strong>9 cards</strong></td>
                <td class="num"><strong>+3 net</strong></td>
                <td class="num"><strong>+15 net</strong></td>
                <td class="num"><strong>+18 ranks</strong></td>
                <td>Per-card single-stat cap: <strong>&plusmn;2</strong></td>
              </tr>
            </tbody>
          </table>
          <p class="small-note">Every path on every card in the 108-card deck follows these exact fixed budgets (with <strong>+1</strong> to one Alignment) and keeps Status Pools, Attributes, and Skills inside the global end-of-Beginnings caps below.</p>
        </div>

        <div class="section">
          <div class="sec-head">6. Character Sheet Stats, Abbreviations &amp; Global Caps</div>
          <table class="data">
            <thead>
              <tr>
                <th style="width:19%;">Layer</th>
                <th class="num" style="width:12%;">Start</th>
                <th class="num" style="width:14%;">Final Cap</th>
                <th style="width:55%;">Canonical Names &amp; Pill Abbreviations</th>
              </tr>
            </thead>
            <tbody>
              <tr>
                <td><strong>Status Pools (3)</strong></td>
                <td class="num">10</td>
                <td class="num"><strong>0 &ndash; 15</strong></td>
                <td><strong>Body</strong>, <strong>Mind</strong>, <strong>Emotion</strong></td>
              </tr>
              <tr class="alt">
                <td><strong>Core Attributes (9)</strong></td>
                <td class="num">10</td>
                <td class="num"><strong>4 &ndash; 18</strong></td>
                <td>
                  <strong>Physical:</strong> Strength (<strong>STR</strong>), Dexterity (<strong>DEX</strong>), Endurance (<strong>END</strong>)<br>
                  <strong>Mental:</strong> Intellect (<strong>INT</strong>), Wits (<strong>WIT</strong>), Resolve (<strong>RES</strong>)<br>
                  <strong>Emotional:</strong> Charisma (<strong>CHA</strong>), Empathy (<strong>EMP</strong>), Presence (<strong>PRE</strong>)
                </td>
              </tr>
              <tr>
                <td><strong>Skills (18)</strong></td>
                <td class="num">0</td>
                <td class="num"><strong>0 &ndash; 8</strong></td>
                <td>
                  <strong>Physical:</strong> Melee, Athletics, Aim, Acrobatics, Fortitude, Exertion<br>
                  <strong>Mental:</strong> Arcana, Tinkering, Perception, Deduction, Focus, Composure<br>
                  <strong>Emotional:</strong> Persuasion, Leadership, Insight, Streetwise, Intimidation, Deception
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <div class="section">
          <div class="sec-head">7. Quick-Reference Attribute &amp; Skill Grid</div>
          <table class="two-col" style="margin-top:2pt;">
            <tr>
              <td class="col-l">
                <div class="box phys">
                  <div class="box-title">Physical &middot; Body Pool</div>
                  <p><strong>STR:</strong> Melee, Athletics<br>
                  <strong>DEX:</strong> Aim, Acrobatics<br>
                  <strong>END:</strong> Fortitude, Exertion</p>
                </div>
                <div class="box emot">
                  <div class="box-title">Emotional &middot; Emotion Pool</div>
                  <p><strong>CHA:</strong> Persuasion, Leadership<br>
                  <strong>EMP:</strong> Insight, Streetwise<br>
                  <strong>PRE:</strong> Intimidation, Deception</p>
                </div>
              </td>
              <td class="col-r">
                <div class="box ment">
                  <div class="box-title">Mental &middot; Mind Pool</div>
                  <p><strong>INT:</strong> Arcana, Tinkering<br>
                  <strong>WIT:</strong> Perception, Deduction<br>
                  <strong>RES:</strong> Focus, Composure</p>
                </div>
                <div class="box tint">
                  <div class="box-title">Alignment Rule Reminders</div>
                  <p>Every 2-path card pairs <strong>orthogonal</strong> alignments only (<code>Law+Good</code>, <code>Law+Evil</code>, <code>Chaos+Good</code>, or <code>Chaos+Evil</code>). <strong>Chaos</strong> resists rules; <strong>Evil</strong> causes real, lasting harm for selfish ends.</p>
                </div>
              </td>
            </tr>
          </table>
        </div>

        <div class="section">
          <div class="sec-head">8. Optional GM Table Guidance (Not Core Rules)</div>
          <p>These are <strong>campaign-tone options</strong> you can agree on at Session 0. They are intentionally <em>not</em> enforced as core rules in the deck or tools:</p>
          <div class="box opt" style="margin-top:4pt;">
            <div class="box-title">No Evil Characters (Optional)</div>
            <p>For heroic tables, many GMs choose to disallow finishing <em>Beginnings</em> with an <strong>Evil</strong> alignment &mdash; doing so also naturally tempers pure Strength-focused min-maxing (which leans Evil). Left optional so anti-hero or darker tables remain supported.</p>
          </div>
          <div class="box opt">
            <div class="box-title">No Neutral / Tied Alignments (Optional)</div>
            <p>Many GMs prefer characters to finish with a clear alignment rather than a tie (Neutral) so they enter play with strong convictions, while grittier campaigns may welcome Neutral characters to lean into morally gray stories.</p>
          </div>
        </div>

        <div class="section">
          <div class="sec-head">9. Character Hook Checklist (End of Beginnings)</div>
          <table class="data">
            <thead>
              <tr>
                <th style="width:16%;">Act</th>
                <th style="width:28%;">Card Title</th>
                <th style="width:28%;">Path Chosen</th>
                <th style="width:28%;">GM / Story Note</th>
              </tr>
            </thead>
            <tbody>
              <tr><td>Act I &mdash; 1</td><td>&nbsp;</td><td>&nbsp;</td><td>&nbsp;</td></tr>
              <tr class="alt"><td>Act I &mdash; 2</td><td>&nbsp;</td><td>&nbsp;</td><td>&nbsp;</td></tr>
              <tr><td>Act I &mdash; 3</td><td>&nbsp;</td><td>&nbsp;</td><td>&nbsp;</td></tr>
              <tr class="alt"><td>Act II &mdash; 1</td><td>&nbsp;</td><td>&nbsp;</td><td>&nbsp;</td></tr>
              <tr><td>Act II &mdash; 2</td><td>&nbsp;</td><td>&nbsp;</td><td>&nbsp;</td></tr>
              <tr class="alt"><td>Act II &mdash; 3</td><td>&nbsp;</td><td>&nbsp;</td><td>&nbsp;</td></tr>
              <tr><td>Act III &mdash; 1</td><td>&nbsp;</td><td>&nbsp;</td><td>&nbsp;</td></tr>
              <tr class="alt"><td>Act III &mdash; 2</td><td>&nbsp;</td><td>&nbsp;</td><td>&nbsp;</td></tr>
              <tr><td>Act III &mdash; 3</td><td>&nbsp;</td><td>&nbsp;</td><td>&nbsp;</td></tr>
            </tbody>
          </table>
        </div>

        <div class="page-foot">
          <table>
            <tr>
              <td>Beginnings Player Rules &middot; Core Modular TTRPG</td>
              <td class="r">Page 2 / 2</td>
            </tr>
          </table>
        </div>
      </div>
    </div>
  </section>
</body>
</html>
`))
