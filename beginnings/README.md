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

## Creative, Content & Alignment Rules

See [`docs/story-guidelines.md`](../docs/story-guidelines.md) for full details:

- **Setting-Agnostic / No Implied Lore:** Avoid named places, landmarks, or implied world histories (no specific keeps, spires, glades, or factions); use generic archetypes so the GM supplies the worldbuilding.
- **Tone:** Classic generic Tolkien/AD&D high fantasy (no Lord of the Rings IP names/trademarks). Somber, melancholy themes (loss, exile, duty, quiet grief) are welcome.
- **Under-16 Audience:** **NO** sex, murder, gore, famine, suicide, or starving.
- **Non-Opposite Alignment Rule (enforced in `checker.go`):** Every 2-path card must pair **orthogonal/adjacent** alignments (`Law+Good`, `Law+Evil`, `Chaos+Good`, or `Chaos+Evil`). Opposite pairs (`Law+Chaos`, `Good+Evil`) and duplicate alignments are rejected.
- **Evil vs. Chaos Rubric:** `Chaos` breaks rules or defies authority; `Evil` causes real, lasting harm to others for selfish ends (exploiting the vulnerable, framing an innocent to face ruin, sabotaging livelihoods, or using cruelty/violence when not protecting someone).

### Alignment Definitions

- **Chaotic:** Resists structure and authority, dislikes following rules, and values freedom.
- **Lawful:** Seeks structure and authority; often uncomfortable not knowing what to do next or facing situations they can't predict or control.
- **Good:** Values improving the lives of others and feels uncomfortable with violence; often struggles with the reality of hurting others to protect the people they care about in harsh environments.
- **Evil:** Enjoys despicable, depraved, or selfish behavior; feels uncomfortable allowing others to get the better of them (as they see it) or passing up any possible advantage they can take. *(Card text still stays under-16 safe—no graphic depravity, gore, sex, or murder.)*

### Neutral Circumstance Card Titles

Every Story Hook card across the deck must have a **unique title** (enforced as a hard error by `checkhooks`) that names a **neutral circumstance or moment**—never summarizing, pairing, or telegraphing the two choices (avoid `"X & Y"` path-splitting titles).

## Terminology & Global Caps

- **Story Hook vs. Character Hook:** *Story Hooks* are the cards played in *Beginnings*; *Character Hooks* are GM notes (`9` per player) capturing motivations and adventure entry points.
- **Boons & Banes:** **Boons** are any `+` modifiers; **Banes** are any `-` modifiers. During *Beginnings*, they may apply to Status Max, Attributes (Abilities), or Skills. After *Beginnings*, only **Skills** take Boons/Banes in play.
- **Per-Card Single-Stat Cap:** Max `±2` to any single Status Pool, Attribute, or Skill on one path.
- **End-of-Beginnings Caps:**
  - **Status Max (`Body`, `Mind`, `Emotion`):** `0–15` (base `10`)
  - **Attributes (9):** `4–18` (base `10`)
  - **Skill Ranks (18):** `0–8` rank (base `0`)

## Fixed Per-Card Budgets (Every Card in the Act)

| Act (Life Stage) | Status Max Net | Ability Net | Skill Rank Net |
| --- | :---: | :---: | :---: |
| **Act I: Child** | `0` | `+2` | `+1` |
| **Act II: Adolescent** | `0` | `+2` | `+2` |
| **Act III: Young Adult** | `+1` | `+1` | `+3` |

**Locked 9-Card Totals (3 cards per Act):**
- **Status Max:** **`+3` net total** across 3 Act III cards (`0 + 0 + 3×1`), bounded by the `0–15` cap per pool. (Confirmed: status maximums are allowed to fluctuate up to that cap.)
- **Abilities:** `+15` net total (`6 + 6 + 3`, base 90 → 105, average `11.67`), bounded `4–18`.
- **Skill Ranks:** `+18` total ranks (`3 + 6 + 9`), bounded `0–8` per skill.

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

Store one Story Hook card per JSON file inside `beginnings/cards/`, prefixed with the card's Act in lowercase `kebab-case` (`act<N>-<slug>-<variant>.json` when multiple hooks share a title/theme, e.g., `act1-born-human-1.json` / `act1-born-human-2.json`).

**Deck-Size Norm:** Each Act targets **36 cards** (3 categories × 12 cards each, 6 themes × 2 opposite-orthogonal cards per theme).

`beginnings/cards/` holds the **complete 108-card validated *Beginnings* deck** (**36 Act I + 36 Act II + 36 Act III**, 216 paths), balanced **54 Law / 54 Chaos / 54 Good / 54 Evil**, with **0 errors** (strict zero-warning validation) and full symmetric coverage across **all 3 Status Pools**, **all 9 Attributes**, and **all 18 Skills**:

### Act I — Child (36 cards, 3 categories)
1. **Nature (`act1-born-*`, 12 cards):** Neutral birth circumstances with **2 distinct heritage paths per card** (`24` paths total: **Human** × `4` spanning `Law`/`Chaos`/`Good`/`Evil`, plus `10` heritages × `2` paths each pairing a classic lean with an unconventional twist — Dark Elf, Gnome, Half-Elf, Half-Orc, Halfling, High Elf, Hill Dwarf, Mountain Dwarf, Orc, Wood Elf)
2. **Environment / Socioeconomic (`act1-upbringing-*`, 12 cards):** Artisan, Laborer, Merchant, Noble, Traveler, Ward
3. **Nurture (`act1-nurture-*`, 12 cards):** Independent, Mentor, Rivalry, Solitary, Strict, Warm

### Act II — Adolescent (36 cards, 3 categories)
1. **Trouble & Overconfidence (12 cards):**
   - `act2-after-curfew-{1,2}.json` — `1: C+G | 2: L+E`
   - `act2-bad-wager-{1,2}.json` — `1: C+E | 2: L+G`
   - `act2-borrowed-thing-{1,2}.json` — `1: L+G | 2: C+E`
   - `act2-forbidden-place-{1,2}.json` — `1: C+G | 2: L+E`
   - `act2-found-secret-{1,2}.json` — `1: L+G | 2: C+E`
   - `act2-outmatched-contest-{1,2}.json` — `1: L+E | 2: C+G`
2. **Danger & Escape (12 cards):**
   - `act2-collapsing-structure-{1,2}.json` — `1: L+E | 2: C+G`
   - `act2-lost-in-storm-{1,2}.json` — `1: L+G | 2: C+E`
   - `act2-night-ambush-{1,2}.json` — `1: C+E | 2: L+G`
   - `act2-rising-flood-{1,2}.json` — `1: L+G | 2: C+E`
   - `act2-wild-beast-{1,2}.json` — `1: C+G | 2: L+E`
   - `act2-wildfire-{1,2}.json` — `1: C+G | 2: L+E`
3. **Early Craft & Proving Yourself (12 cards):**
   - `act2-borrowed-workshop-{1,2}.json` — `1: C+G | 2: L+E`
   - `act2-failed-audition-{1,2}.json` — `1: L+E | 2: C+G`
   - `act2-first-apprenticeship-{1,2}.json` — `1: L+G | 2: C+E`
   - `act2-first-errand-{1,2}.json` — `1: L+G | 2: C+E`
   - `act2-prove-yourself-{1,2}.json` — `1: C+G | 2: L+E`
   - `act2-unlicensed-trade-{1,2}.json` — `1: C+E | 2: L+G`

### Act III — Young Adult (36 cards, 3 categories)
1. **Established Professions (12 cards):**
   - `act3-first-office-{1,2}.json` — `1: C+E | 2: L+G`
   - `act3-guild-member-{1,2}.json` — `1: L+G | 2: C+E`
   - `act3-journeyman-craft-{1,2}.json` — `1: L+E | 2: C+G`
   - `act3-own-practice-{1,2}.json` — `1: C+G | 2: L+E`
   - `act3-scholar-initiate-{1,2}.json` — `1: L+E | 2: C+G`
   - `act3-sworn-knight-{1,2}.json` — `1: L+G | 2: C+E`
2. **First Achievements (12 cards):**
   - `act3-first-acclaim-{1,2}.json` — `1: C+G | 2: L+E`
   - `act3-first-bargain-{1,2}.json` — `1: L+E | 2: C+G`
   - `act3-first-discovery-{1,2}.json` — `1: C+G | 2: L+E`
   - `act3-first-masterwork-{1,2}.json` — `1: L+E | 2: C+G`
   - `act3-first-rescue-{1,2}.json` — `1: L+G | 2: C+E`
   - `act3-first-victory-{1,2}.json` — `1: L+G | 2: C+E`
3. **Things Defeated (12 cards):**
   - `act3-defeated-blockade-{1,2}.json` — `1: L+G | 2: C+E`
   - `act3-defeated-curse-{1,2}.json` — `1: L+E | 2: C+G`
   - `act3-defeated-monster-{1,2}.json` — `1: L+G | 2: C+E`
   - `act3-defeated-rival-{1,2}.json` — `1: C+E | 2: L+G`
   - `act3-defeated-overseer-{1,2}.json` — `1: C+G | 2: L+E`
   - `act3-defeated-shadow-{1,2}.json` — `1: L+E | 2: C+G`

## Balance Checker & Deck Analyzer (Go)

- `types.go` — Canonical types for Acts, Alignments, Status Pools, Attributes, Skills, Modifiers, HookPaths, HookCards, and Characters.
- `budgets.go` — Locked-in per-Act budgets, exact legal tuple menus, and global cap/floor constants.
- `checker.go` — Path/Card validation, non-opposite alignment pair enforcement, tuple matching, and 9-card build cap checking.
- `loader.go` — Single-card, deck-array, and directory `.json` loaders.
- `analyze.go` — Cross-card deck balance analyzer: Act/alignment counts, modifier frequency, zero-coverage targets, and exact min/max reachable totals across up to 3 distinct cards per Act.
- `checker_test.go` / `analyze_test.go` — Unit tests for validation rules, alignment-pair rules, loaders, distribution metrics, and cap/floor reachability.
- `sim.go` / `sim_test.go` — Monte Carlo simulator for 9-card *Beginnings* runs (`random` and `focus`/`min-max` strategies).
- `cmd/checkhooks/` — CLI strict validator and deck analyzer.
- `print.go` / `print_test.go` — Ink-saving US Letter (`3×3`) printable HTML card sheet generator matching `docs/character-sheet.png`.
- `cmd/simhooks/` — CLI Monte Carlo simulation runner.
- `cmd/printhooks/` — CLI printable HTML generator (writes `beginnings/print/cards.html`).

### CLI Usage

Validate a single card file:

```bash
go run ./beginnings/cmd/checkhooks -card beginnings/cards/act1-born-human-1.json
```

Validate and analyze the entire `beginnings/cards/` directory:

```bash
go run ./beginnings/cmd/checkhooks -dir beginnings/cards
```

Run a 10,000-run Monte Carlo simulation (random play):

```bash
go run ./beginnings/cmd/simhooks -dir beginnings/cards -runs 10000 -seed 42
```

Run a focused optimization simulation (chasing a target Attribute, Skill, or Status Pool):

```bash
go run ./beginnings/cmd/simhooks -dir beginnings/cards -runs 10000 -seed 42 -strategy focus -target Strength
```

Generate the ink-saving printable HTML sheet for all 108 cards (`12` US Letter pages, `3×3`):

```bash
go run ./beginnings/cmd/printhooks -dir beginnings/cards -out beginnings/print/cards.html
```

To export `beginnings/print/cards.html` to a printable PDF (`beginnings/print/cards.pdf`) in Codespaces:

```bash
bash beginnings/print/make_pdf.sh
```

Run all tests:

```bash
go test -v ./...
```

## Optional GM Table Guidance (Not Core Rules)

These are **campaign-tone options**, not codified rules or validator/simulator constraints:

- **No Evil Characters (Optional):** For heroic tables, many GMs choose to disallow finishing *Beginnings* with an `Evil` alignment—and as `simhooks` shows, doing so also naturally tempers pure `Strength`-focused min-maxing (which leans `Evil`). It is intentionally left out of the core rules so anti-hero or darker tables remain supported.
- **No Neutral / Tied Alignments (Optional):** Many GMs prefer characters to finish with a clear alignment rather than a tie (Neutral) so they enter play with strong convictions, while grittier campaigns may welcome Neutral characters to lean into morally gray stories.
