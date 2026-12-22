package beginnings

import (
	"bytes"
	"strings"
	"testing"
)

func TestRenderPrintableHTML_FullDeck(t *testing.T) {
	cards, err := LoadCardsFromDir("cards")
	if err != nil {
		t.Fatalf("LoadCardsFromDir(cards) failed: %v", err)
	}
	var buf bytes.Buffer
	if err := RenderPrintableHTML(&buf, cards); err != nil {
		t.Fatalf("RenderPrintableHTML failed: %v", err)
	}
	html := buf.String()

	if got := strings.Count(html, `<article class="card">`); got != 108 {
		t.Errorf("expected 108 rendered card articles, got %d", got)
	}
	if got := strings.Count(html, `<section class="sheet">`); got != 12 {
		t.Errorf("expected 12 US Letter pages (108 / 9), got %d", got)
	}
	for _, needle := range []string{
		"@media print",
		`class="mod phys`,
		`class="mod ment`,
		`class="mod emot`,
		"Page 12 / 12",
		"act3-defeated-overseer-1",
	} {
		if !strings.Contains(html, needle) {
			t.Errorf("printable HTML missing expected marker %q", needle)
		}
	}
}
