# Beginnings — Character Creation Game

Solo or cooperative backstory/character-creation module inspired by a simplified *Call to Adventure*. Turns a blank Character Sheet (all `10`s in Status Pools and Attributes, `0` Skill Ranks) into a playable character with permanent modifiers, alignment skew, and **9 Character Hooks** for the GM's notes.

## Locked-In Core Loop

- **Row Size:** Flip **Player Count + 2** Story Hook cards per round.
- **Fate Tokens:** **3 Fate tokens per Act** per player. Spend 1 token to:
  - **Cycle:** Send an unwanted card from the row to the bottom of the deck and flip a replacement.
  - **Hold:** Pin a card in the row so it is **not** shuffled back at the end of the round.
  - **Push:** Add **+2** to a check.
- **Simultaneous Path Selection:** Players pick an eligible Hook card and one of its two alignment-tied paths (`Law` / `Chaos` / `Good` / `Evil`). Multiple players may share a path.
- **Resolution (`1d10 + Stat/Skill`):** Everyone on a path rolls; the **highest total check** resolves the path for everyone walking it. Passing fills **1 of 3 slots** for the Act and grants all path rewards (creating a shared backstory tie when done together).
- **End of Round:** Passed cards and unpinned cards shuffle back into the deck.
- **Acts & Progression:** `3 Acts × 3 Hooks` per character (`9` total):
  - **Act I (Child):** No alignment gates.
  - **Act II (Adolescent):** May gate on alignment or specific prior Act I hooks.
  - **Act III (Young Adult):** May gate on alignment or prior hooks; bridges into campaign entry.

## Terminology & Global Caps

- **Story Hook vs. Character Hook:** *Story Hooks* are the cards played in *Beginnings*; *Character Hooks* are GM notes (`9` per player) capturing motivations and adventure entry points.
- **Boons & Banes:** **Boons** are any `+` modifiers; **Banes** are any `-` modifiers. During *Beginnings*, they may apply to Status Max, Attributes (Abilities), or Skills. After *Beginnings*, only **Skills** take Boons/Banes in play.
- **Per-Card Single-Stat Cap:** Max `±2` to any single Status Pool, Attribute, or Skill on one path.
- **End-of-Beginnings Caps:**
  - **Status Max (`Body`, `Mind`, `Emotion`):** `7–13` (base `10`)
  - **Attributes (9):** `6–18` (base `10`)
  - **Skill Ranks (18):** max `+3` rank (base `0`)

## Fixed Per-Card Budgets (Every Card in the Act)

| Act (Life Stage) | Status Max Net | Ability Net | Skill Rank Net |
| --- | :---: | :---: | :---: |
| **Act I: Child** | `0` | `+2` | `+1` |
| **Act II: Adolescent** | `0` | `+2` | `+2` |
| **Act III: Young Adult** | `+1` | `+1` | `+3` |

**Locked 9-Card Totals (3 cards per Act):**
- **Status Max:** **`+3` net total** across 3 Act III cards (`0 + 0 + 3×1`), bounded by the `7–13` cap per pool. (Confirmed: status maximums are allowed to fluctuate up to that cap.)
- **Abilities:** `+15` net total (`6 + 6 + 3`, base 90 → 105, average `11.67`), bounded `6–18`.
- **Skill Ranks:** `+18` total ranks (`3 + 6 + 9`), capped `+3` per skill.

### Exact Legal Tuple Menus (Max `±2` per Stat/Pool/Skill)

- **Status Max (`Body`, `Mind`, `Emotion`):**
  - Net `0` (Acts I & II): `(0)`, `(+1, -1)`, `(+2, -2)`
  - Net `+1` (Act III): `(+1)`, `(+2, -1)`, `(+1, +1, -1)`
- **Abilities (9 stats, base `10`):**
  - Net `+2` (Acts I & II): `(+2)`, `(+1, +1)`, `(+2, +1, -1)`, `(+2, +2, -2)`, `(+2, +2, -1, -1)`, `(+1, +1, +1, -1)`, `(+2, +1, +1, -2)`
  - Net `+1` (Act III): `(+1)`, `(+2, -1)`, `(+1, +1, -1)`, `(+2, +1, -2)`
- **Skill Ranks (18 skills, base `0` rank):**
  - Net `+1` (Act I): `(+1)`, `(+2, -1)`
  - Net `+2` (Act II): `(+2)`, `(+1, +1)`, `(+2, +1, -1)`
  - Net `+3` (Act III): `(+2, +1)`, `(+1, +1, +1)`, `(+2, +2, -1)`

## Card Directory Convention (`beginnings/cards/`)

Store one Story Hook card per JSON file inside `beginnings/cards/`, prefixed with the card's Act in lowercase `kebab-case` (`act<N>-<slug>.json`, e.g., `act1-born-orc.json`):

```text
beginnings/cards/
├── act1-born-orc.json
├── act1-born-elf.json
├── act2-join-thieves-guild.json
└── act3-first-real-contract.json
```

All 4 starter cards are rebalanced and validated with **0 rule issues** against the locked Act budgets. Each file is a single JSON `HookCard` object. `beginnings/data/sample_hooks_draft.json` is kept in sync as a combined array copy for `-file` testing.

## Balance Checker & Deck Analyzer (Go)

- `types.go` — Canonical types for Acts, Alignments, Status Pools, Attributes, Skills, Modifiers, HookPaths, HookCards, and Characters.
- `budgets.go` — Locked-in per-Act budgets, exact legal tuple menus, and global cap/floor constants.
- `checker.go` — Path/Card validation, tuple matching, duplicate-target aggregation, and 9-card build cap checking.
- `loader.go` — Single-card, deck-array, and directory `.json` loaders.
- `analyze.go` — Cross-card deck balance analyzer: Act/alignment counts, modifier frequency, zero-coverage targets, and exact min/max reachable totals across up to 3 distinct cards per Act.
- `checker_test.go` / `analyze_test.go` — Unit tests for validation rules, loaders, distribution metrics, and cap/floor reachability.
- `cmd/checkhooks/` — CLI validator and deck analyzer.

### CLI Usage

Validate a single card file:

```bash
go run ./beginnings/cmd/checkhooks -card beginnings/cards/act1-born-orc.json
```

Validate and analyze an entire directory of cards:

```bash
go run ./beginnings/cmd/checkhooks -dir beginnings/cards
```

Combined array file mode:

```bash
go run ./beginnings/cmd/checkhooks -file beginnings/data/sample_hooks_draft.json
```

Run all tests:

```bash
go test -v ./...
```
