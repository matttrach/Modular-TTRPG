# Character Sheet Specification

Visual reference: [`docs/character-sheet.png`](character-sheet.png) · Vector print edition: [`character-sheet.html`](character-sheet.html) / [`character-sheet.pdf`](character-sheet.pdf) (regenerate via `go run ./beginnings/cmd/printsheet -out docs/character-sheet.html && bash beginnings/print/make_pdf.sh`). (finalized single-page formula sheet with Crimson/Physical, Slate Blue/Mental, and Gold/Emotional color coding).

The centralized Character Sheet is inspired by the D&D 3.5 layout structure (with formulas instead of gauges for Status Pools) and bridges all modules.

## 1. Status Pools (3)

Each Status Pool represents cross-game condition/reserve without tying the sheet to fantasy terms like HP or Mana.

- **Formula:** `Total = 10 + Boons - Banes` (no gauge on the sheet)
- **Beginnings Cap:** `0–15` (base `10`)

| Pool | Represents | Fantasy Skin | Sci-Fi / Noir Skin |
| --- | --- | --- | --- |
| **Body** | Physical integrity, blood, breath, stamina | HP, wounds, exhaustion | Health, shield integrity, injury |
| **Mind** | Focus, bandwidth, arcane/psychic reserve | Mana, spell strain, clarity | Power cells, neural load, nerves |
| **Emotion** | Morale, composure, social currency, will | Courage, favor, dread | Stress, clout, reputation |

*Note: Breakdown rules when a Status Pool reaches `0` are left to each individual game module and are not yet specified.*

## 2. Attributes (9)

- **Scale:** `1–20` (`10` = average human NPC)
- **Beginnings Cap / Floor:** `4–18` (base `10`)
- **Mutability:** Modified **only** during *Beginnings*. Locked permanently once main play starts.

| Category | Attributes |
| --- | --- |
| **Physical** | `Strength`, `Dexterity`, `Endurance` |
| **Mental** | `Intellect`, `Wits`, `Resolve` |
| **Emotional** | `Charisma`, `Empathy`, `Presence` |

### Reference Tier Modifiers (Discussed in Early Draft)

| Attribute Score | Tier | Modifier |
| --- | --- | --- |
| `1–5` | Weak | `-2` |
| `6–9` | Below Average | `-1` |
| `10–11` | Average Human | `0` |
| `12–15` | Trained / Gifted | `+1` |
| `16–19` | Heroic | `+2` |
| `20` | Legendary | `+3` |

## 3. Skills (18 — 2 per Attribute)

- **Formula:** `Total = Base Attribute + Rank + Boons - Banes`
- **Beginnings Cap:** `0–8` Rank in any single skill (base rank `0`).
- **Post-Beginnings Mutability:** Only Skills receive Boons and Banes in play after *Beginnings*.
- **Design Note:** Skills are era-agnostic and have no fixed "home" game; modules may invoke cross-wired checks. `Fortitude` = passive resistance/shock; `Exertion` = active output/stamina.

| Category | Skill | Base Attribute | Notes |
| --- | --- | --- | --- |
| **Physical** | `Melee` | Strength | Close-quarters combat |
| **Physical** | `Athletics` | Strength | Climbing, hauling, forceful movement |
| **Physical** | `Aim` | Dexterity | Renamed from early draft `Archery` |
| **Physical** | `Acrobatics` | Dexterity | Balance, dodging, agile maneuvering |
| **Physical** | `Fortitude` | Endurance | Passive resistance / shock |
| **Physical** | `Exertion` | Endurance | Active output / stamina (replaced duplicate `Endurance` skill) |
| **Mental** | `Arcana` | Intellect | Arcane lore, wards, rituals |
| **Mental** | `Tinkering` | Intellect | Locks, mechanisms, rigging gear |
| **Mental** | `Perception` | Wits | Spotting hazards, ambushes, tells |
| **Mental** | `Deduction` | Wits | Connecting clues, pattern recognition |
| **Mental** | `Focus` | Resolve | Concentration, resisting distraction/fear |
| **Mental** | `Composure` | Resolve | Holding nerve under pressure |
| **Emotional** | `Persuasion` | Charisma | Negotiation, winning allies |
| **Emotional** | `Leadership` | Charisma | Rallying, commanding |
| **Emotional** | `Insight` | Empathy | Reading motives, detecting deception |
| **Emotional** | `Streetwise` | Empathy | Rumors, safe houses, underground contacts |
| **Emotional** | `Intimidation` | Presence | Coercion, breaking morale |
| **Emotional** | `Deception` | Presence | Bluffs, false identities |

## 4. Permanent Modifiers: Boons & Banes

- **Boon:** Any `+` modifier (starting gear and relics are classified as Boons; there is no separate Relic category).
- **Bane:** Any `-` modifier (e.g., lingering wounds, psychological tolls, marked reputation).
- The bottom box of the sheet is planned to be titled **PERMANENT BOONS & BANES**.
