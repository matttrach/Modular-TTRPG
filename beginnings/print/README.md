# Beginnings — Printable Assets & Backing Card (`Card.stl`)

This directory holds the print-ready PDFs, HTML generators, and 3D-printable MTG-sized backing card used to prototype *Beginnings* Story Hook cards inside standard MTG sleeves.

## Files in This Directory

- **`Card.stl`** — 3D-printable backing card with 4 corner tuck slots for holding cut paper inserts inside standard MTG sleeves.
- **`cards.html` / `cards.pdf`** — Complete 108-card Story Hook deck (`12` US Letter pages, `3×3` grid, `59 × 84 mm` sharp rectangular cuts, `2 mm` safe border, `55 × 80 mm` inner card frame, `50 mm` calibration bar).
- **`rules.html` / `rules.pdf`** — 8-page *Beginnings* player booklet in reading order (`1..8`: front cover rules, 12 non-Evil example builds on Pages `2–7`, borderless back cover worksheet on Page `8`).
- **`rules-booklet.html` / `rules-booklet.pdf`** — Same 8 full US Letter portrait pages imposed in saddle-stitch booklet order (`8, 1, 2, 7, 6, 3, 4, 5`) with mirrored margins (`12.5 mm` spine / `7.5 mm` outer) and outer-corner page numbers for pasting onto facing spreads: **Sheet 1 (outside):** `PDF 1 | PDF 2` (`Page 8 | Page 1`), **Sheet 1 (inside):** `PDF 3 | PDF 4` (`Page 2 | Page 7`), **Sheet 2 (outside):** `PDF 5 | PDF 6` (`Page 6 | Page 3`), **Sheet 2 (inside):** `PDF 7 | PDF 8` (`Page 4 | Page 5`).
- **`pregens.html` / `pregens.pdf`** — Standalone 3-page printable sheet of the 6 verified example characters (`2` half-page cards per page).
- **`worksheet.html` / `worksheet.pdf`** — 1-page single-sided *Beginnings* checklist worksheet listing all `216` path names (`108` cards, 4 columns by Act) plus color-coded tally boxes for Status Pools, Attributes, Skills, and Alignment.
- **`make_pdf.sh`** — Helper script to regenerate `cards.pdf`, `rules.pdf`, `pregens.pdf`, `worksheet.pdf`, and `docs/character-sheet.pdf` from their HTML files via WeasyPrint, Chromium, or `wkhtmltopdf`.

## `Card.stl` Measurements (Verified Binary STL)

- **File format & mesh integrity:** Binary STL (`15,284` bytes), `304` triangles, `146` vertices, `456` edges, `1` connected shell, watertight and manifold (`0` boundary, non-manifold, or degenerate edges; genus `4`).
- **Outer card dimensions:** **`63.000 × 88.000 × 0.480 mm`** (standard MTG footprint, `~2.52 mm` corner radius, pure 2.5D extrusion between `Z = 0` and `Z = 0.480 mm`, volume `2,634.603 mm³`).
- **Corner photo-corner tuck slots (`4` symmetric right-isosceles triangle through-holes):**
  - Legs: **`5.004 × 5.004 mm`**
  - Hypotenuse: **`7.077 mm`** at `±45°`
  - Distance from outer straight edges: **`1.997 mm`**
  - Inner corner distance: **`7.001 mm`**
  - Perpendicular tuck depth: **`3.534 mm`**
  - Sharp `59 × 84 mm` paper corners sit **`1.811 mm`** inside the rounded outer arc.

## Paper Insert Pairing (`cards.pdf` + `Card.stl`)

- Print `cards.pdf` at **100% / Actual Size** on US Letter and verify the **`50 mm` calibration bar** at the top of the page.
- Cut along the sharp 90° dashed borders (**`59 × 84 mm`**, `border-radius: 0`), giving **`2 mm` clearance** on all four sides inside the `63 × 88 mm` backing card.
- The **`2 mm` white safe border** leaves a **`55 × 80 mm`** inner card frame with all readable text at **`>= 8.0pt`**.
- Tuck all four corners of the paper insert into `Card.stl` and slide the assembled card into a standard MTG sleeve (confirmed to fit cleanly in practice).

## Regenerating Print Files

From the repository root:

```bash
go run ./beginnings/cmd/printhooks -dir beginnings/cards -out beginnings/print/cards.html
go run ./beginnings/cmd/printrules -dir beginnings/cards -out beginnings/print/rules.html
go run ./beginnings/cmd/printrules -dir beginnings/cards -booklet -out beginnings/print/rules-booklet.html
go run ./beginnings/cmd/printpregens -dir beginnings/cards -out beginnings/print/pregens.html
go run ./beginnings/cmd/printworksheet -dir beginnings/cards -out beginnings/print/worksheet.html
go run ./beginnings/cmd/printsheet -out docs/character-sheet.html
bash beginnings/print/make_pdf.sh
```
