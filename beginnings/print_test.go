package beginnings

import (
	"bytes"
	"fmt"
	"html"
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
	out := buf.String()

	if got := strings.Count(out, `<article class="card">`); got != 108 {
		t.Errorf("expected 108 rendered card articles, got %d", got)
	}
	if got := strings.Count(out, `<section class="sheet`); got != 12 {
		t.Errorf("expected 12 US Letter pages (108 / 9), got %d", got)
	}
	for _, needle := range []string{
		"@media print",
		`class="mod phys`,
		`class="mod ment`,
		`class="mod emot`,
		`class="mod align`,
		"width: 59mm;",
		"height: 84mm;",
		"width: 50mm;",
		"font-size: 8pt;",
		"&#43;1 DEX",
		"Page 12 / 12",
		"act3-a-petition-ignored",
	} {
		if !strings.Contains(out, needle) {
			t.Errorf("printable HTML missing expected marker %q", needle)
		}
	}
	if strings.Contains(out, `class="align-tag"`) {
		t.Errorf("printable HTML should no longer render header align-tag badge")
	}
}

func TestRenderPrintableHTML_Deterministic(t *testing.T) {
	cards, err := LoadCardsFromDir("cards")
	if err != nil {
		t.Fatalf("LoadCardsFromDir(cards) failed: %v", err)
	}

	var run1, run2, runReversed bytes.Buffer
	if err := RenderPrintableHTML(&run1, cards); err != nil {
		t.Fatalf("run1 RenderPrintableHTML failed: %v", err)
	}
	if err := RenderPrintableHTML(&run2, cards); err != nil {
		t.Fatalf("run2 RenderPrintableHTML failed: %v", err)
	}
	if !bytes.Equal(run1.Bytes(), run2.Bytes()) {
		t.Fatalf("RenderPrintableHTML is not byte-for-byte deterministic across repeated runs")
	}

	// Reverse input card order and reverse modifier order on a copy to verify
	// output remains byte-for-byte identical regardless of input order.
	rev := make([]HookCard, len(cards))
	for i := range cards {
		c := cards[len(cards)-1-i]
		cPaths := make([]HookPath, len(c.Paths))
		for j, p := range c.Paths {
			mCopy := make([]Modifier, len(p.Modifiers))
			for k := range p.Modifiers {
				mCopy[k] = p.Modifiers[len(p.Modifiers)-1-k]
			}
			p.Modifiers = mCopy
			cPaths[j] = p
		}
		c.Paths = cPaths
		rev[i] = c
	}

	if err := RenderPrintableHTML(&runReversed, rev); err != nil {
		t.Fatalf("runReversed RenderPrintableHTML failed: %v", err)
	}
	if !bytes.Equal(run1.Bytes(), runReversed.Bytes()) {
		t.Fatalf("RenderPrintableHTML output changed when input card/modifier order was reversed")
	}
}

func TestRenderPrintableHTML_MatchesJSON(t *testing.T) {
	cards, err := LoadCardsFromDir("cards")
	if err != nil {
		t.Fatalf("LoadCardsFromDir(cards) failed: %v", err)
	}
	var buf bytes.Buffer
	if err := RenderPrintableHTML(&buf, cards); err != nil {
		t.Fatalf("RenderPrintableHTML failed: %v", err)
	}
	unescaped := html.UnescapeString(buf.String())

	for _, c := range cards {
		for _, want := range []string{c.ID, c.Title, c.Requirement} {
			if want != "" && !strings.Contains(unescaped, want) {
				t.Errorf("card %s missing field %q in rendered HTML", c.ID, want)
			}
		}
		for _, p := range c.Paths {
			for _, want := range []string{p.Name, p.CharacterHook} {
				if want != "" && !strings.Contains(unescaped, want) {
					t.Errorf("card %s path %q missing field %q in rendered HTML", c.ID, p.Name, want)
				}
			}
			if p.Alignment != "" {
				alignPill := fmt.Sprintf(`<span class="mod align">+1 %s</span>`, string(p.Alignment))
				if !strings.Contains(unescaped, alignPill) {
					t.Errorf("card %s path %q missing alignment modifier pill %q in rendered HTML", c.ID, p.Name, alignPill)
				}
			}
			for _, m := range p.Modifiers {
				sign := "+"
				if m.Delta < 0 {
					sign = ""
				}
				label := fmt.Sprintf("%s%d %s", sign, m.Delta, displayTarget(m.Target))
				if !strings.Contains(unescaped, label) {
					t.Errorf("card %s path %q missing modifier %q in rendered HTML", c.ID, p.Name, label)
				}
			}
		}
	}
}
