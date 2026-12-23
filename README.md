# Modular TTRPG

A setting-agnostic, modular tabletop RPG system where distinct scene types are resolved by standalone, purpose-built board/card games instead of a single monolithic rulebook. A centralized **Character Sheet** bridges all modules using three cross-game Status Pools, nine Attributes, eighteen Skills, and permanent **Boons & Banes**.

## Repository Structure

Each game/mode lives in its own top-level directory, like modules in a workspace:

| Directory | Role | Status |
| --- | --- | --- |
| [`beginnings/`](beginnings/) | Solo or co-op backstory & character-creation game (`3 Acts × 3 Hooks`) + Go balance checker | Rules & budgets locked; Complete 108-card deck validated (36 Act I + 36 Act II + 36 Act III) |
| [`clash/`](clash/) | Tactical combat & multi-phase boss encounters | Concept & bridge notes only |
| [`delve/`](delve/) | Dungeon crawling, ruins, and overland travel/survival | Concept & bridge notes only |
| [`shadowbound/`](shadowbound/) | Stealth, heists, and chases | Concept & bridge notes only |
| [`intrigue/`](intrigue/) | Social manipulation, negotiation, and mystery/investigation | Concept & bridge notes only |
| [`cipher/`](cipher/) | Puzzles, riddles, codes, mechanical locks, and traps | Concept & bridge notes only |
| [`docs/`](docs/) | System architecture, character sheet ([`character-sheet.png`](docs/character-sheet.png)), story guidelines, and open questions | Distilled from design notebook |

## Shared System Summary

- **Status Pools (3, base `10`):** `Body`, `Mind`, `Emotion` — `Total = 10 + Boons - Banes`.
- **Attributes (9, `1–20` scale, base `10`):** Permanent after *Beginnings*. Only *Beginnings* may alter Attributes (capped `4–18` during character creation).
  - **Physical:** Strength, Dexterity, Endurance
  - **Mental:** Intellect, Wits, Resolve
  - **Emotional:** Charisma, Empathy, Presence
- **Skills (18, 2 per Attribute, base rank `0`):** `Total = Base + Rank + Boons - Banes`. In play after *Beginnings*, only **Skills** take Boons and Banes.
- **Boons & Banes:** Unified terminology where **Boons** are any `+` modifiers (including starting gear/relics) and **Banes** are any `-` modifiers (including psychological/social tolls).

## Go Tooling

Requires Go 1.19+.

Run all unit tests:

```bash
go test -v ./...
```

Validate a single Hook card:

```bash
go run ./beginnings/cmd/checkhooks -card beginnings/cards/act1-child-of-a-river-town.json
```

Validate and analyze the entire `beginnings/cards/` directory (strict, zero warnings):

```bash
go run ./beginnings/cmd/checkhooks -dir beginnings/cards
```

Run a 10,000-run Monte Carlo simulation of random or focused 9-card builds:

```bash
go run ./beginnings/cmd/simhooks -dir beginnings/cards -runs 10000 -seed 42
go run ./beginnings/cmd/simhooks -dir beginnings/cards -runs 10000 -seed 42 -strategy focus -target Strength
```

Generate the ink-saving US Letter printable HTML card sheet (`beginnings/print/cards.html`, 12 pages):

```bash
go run ./beginnings/cmd/printhooks -dir beginnings/cards -out beginnings/print/cards.html
```

See [`docs/story-guidelines.md`](docs/story-guidelines.md) for creative tone, under-16 content guardrails, and alignment-pairing rules, and [`docs/gaps-and-ambiguities.md`](docs/gaps-and-ambiguities.md) for resolved decisions and open design questions.
