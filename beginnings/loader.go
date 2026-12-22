package beginnings

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// LoadCardFile reads a single JSON HookCard object from path.
func LoadCardFile(path string) (HookCard, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return HookCard{}, fmt.Errorf("read card %s: %w", path, err)
	}
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return HookCard{}, fmt.Errorf("card file %s is empty", path)
	}
	if trimmed[0] != '{' {
		return HookCard{}, fmt.Errorf("expected single JSON card object in %s (use -dir or -file for arrays)", path)
	}

	var card HookCard
	if err := json.Unmarshal(trimmed, &card); err != nil {
		return HookCard{}, fmt.Errorf("parse card %s: %w", path, err)
	}
	return card, nil
}

// LoadCardsFromFile reads either a single HookCard JSON object or a JSON array
// of HookCard objects from path.
func LoadCardsFromFile(path string) ([]HookCard, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return nil, fmt.Errorf("file %s is empty", path)
	}

	switch trimmed[0] {
	case '{':
		var card HookCard
		if err := json.Unmarshal(trimmed, &card); err != nil {
			return nil, fmt.Errorf("parse card %s: %w", path, err)
		}
		return []HookCard{card}, nil
	case '[':
		var cards []HookCard
		if err := json.Unmarshal(trimmed, &cards); err != nil {
			return nil, fmt.Errorf("parse card array %s: %w", path, err)
		}
		return cards, nil
	default:
		return nil, fmt.Errorf("invalid JSON root token in %s (expected '{' or '[')", path)
	}
}

// LoadCardsFromDir loads all .json files directly inside dir (sorted by
// filename). Each file may contain either a single HookCard object or an array
// of HookCard objects.
func LoadCardsFromDir(dir string) ([]HookCard, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read dir %s: %w", dir, err)
	}

	var jsonFiles []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if strings.EqualFold(filepath.Ext(entry.Name()), ".json") {
			jsonFiles = append(jsonFiles, filepath.Join(dir, entry.Name()))
		}
	}
	sort.Strings(jsonFiles)

	var all []HookCard
	for _, path := range jsonFiles {
		cards, err := LoadCardsFromFile(path)
		if err != nil {
			return nil, err
		}
		all = append(all, cards...)
	}
	return all, nil
}
