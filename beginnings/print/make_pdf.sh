#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

render_one() {
  local HTML="$1"
  local PDF="$2"

  if [[ ! -f "$HTML" ]]; then
    echo "Error: input HTML not found at $HTML" >&2
    exit 1
  fi

  local ABS_HTML ABS_PDF
  ABS_HTML="$(cd "$(dirname "$HTML")" && pwd)/$(basename "$HTML")"
  ABS_PDF="$(cd "$(dirname "$PDF")" && pwd)/$(basename "$PDF")"

  # Option 1: WeasyPrint (CLI or Python module) — fast and native on Codespaces
  if command -v weasyprint >/dev/null 2>&1; then
    echo "Rendering $ABS_PDF via weasyprint..."
    weasyprint "$ABS_HTML" "$ABS_PDF"
    echo "Done: $ABS_PDF"
    return 0
  fi

  if command -v python3 >/dev/null 2>&1 && python3 -c "import weasyprint" >/dev/null 2>&1; then
    echo "Rendering $ABS_PDF via Python weasyprint..."
    python3 - "$ABS_HTML" "$ABS_PDF" <<'PY'
import sys
from weasyprint import HTML
HTML(sys.argv[1]).write_pdf(sys.argv[2])
PY
    echo "Done: $ABS_PDF"
    return 0
  fi

  # Option 2: Headless Chromium / Chrome (if already installed)
  for bin in google-chrome chromium chromium-browser; do
    if command -v "$bin" >/dev/null 2>&1; then
      echo "Rendering $ABS_PDF via $bin..."
      "$bin" --headless=new --disable-gpu --no-sandbox --no-pdf-header-footer \
        --print-to-pdf="$ABS_PDF" "file://$ABS_HTML"
      echo "Done: $ABS_PDF"
      return 0
    fi
  done

  # Option 3: wkhtmltopdf
  if command -v wkhtmltopdf >/dev/null 2>&1; then
    echo "Rendering $ABS_PDF via wkhtmltopdf..."
    wkhtmltopdf --page-size Letter --margin-top 0 --margin-right 0 --margin-bottom 0 --margin-left 0 \
      "$ABS_HTML" "$ABS_PDF"
    echo "Done: $ABS_PDF"
    return 0
  fi

  cat >&2 <<'MSG'
No HTML-to-PDF renderer found. Install one of the following in Codespaces:

  Option A (WeasyPrint via apt — recommended in Codespaces):
    sudo apt-get update && sudo apt-get install -y weasyprint

  Option B (WeasyPrint via pip):
    pip install weasyprint

  Option C (Playwright Chromium, optional alternative):
    pip install playwright && python3 -m playwright install chromium

Then re-run:
  bash beginnings/print/make_pdf.sh
MSG
  exit 1
}

if [[ $# -ge 1 ]]; then
  render_one "$1" "${2:-${1%.html}.pdf}"
else
  render_one "$SCRIPT_DIR/cards.html" "$SCRIPT_DIR/cards.pdf"
  if [[ -f "$SCRIPT_DIR/rules.html" ]]; then
    render_one "$SCRIPT_DIR/rules.html" "$SCRIPT_DIR/rules.pdf"
  fi
  if [[ -f "$SCRIPT_DIR/rules-booklet.html" ]]; then
    render_one "$SCRIPT_DIR/rules-booklet.html" "$SCRIPT_DIR/rules-booklet.pdf"
  fi
  if [[ -f "$SCRIPT_DIR/pregens.html" ]]; then
    render_one "$SCRIPT_DIR/pregens.html" "$SCRIPT_DIR/pregens.pdf"
  fi
  if [[ -f "$SCRIPT_DIR/worksheet.html" ]]; then
    render_one "$SCRIPT_DIR/worksheet.html" "$SCRIPT_DIR/worksheet.pdf"
  fi
  DOCS_SHEET="$SCRIPT_DIR/../../docs/character-sheet.html"
  if [[ -f "$DOCS_SHEET" ]]; then
    render_one "$DOCS_SHEET" "$SCRIPT_DIR/../../docs/character-sheet.pdf"
  fi
fi
