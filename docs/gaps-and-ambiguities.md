# Gaps, Discrepancies, and Open Design Questions

This document tracks resolved decisions, remaining unresolved questions, and conflicts found across the three sources in the *Modular TTRPG* notebook (`Beginnings Ruleset & Fixed Act Budgets`, `Beginnings Core Mechanics`, and `Character Sheet`).

## 1. [RESOLVED] 9-Card Status Max Total

In `Beginnings Core Mechanics`, the Fixed Per-Card Budgets table sets:

- **Act I (3 cards):** Status Max Net `0`
- **Act II (3 cards):** Status Max Net `0`
- **Act III (3 cards):** Status Max Net `+1`

The earlier summary line wrote *"Status Max: +1 net total"* (forgetting to multiply Act III's `+1` by 3 cards). **Decision (confirmed):** *"I don't mind status maximums fluctuating a bit more."* The Act III per-card **Status Max Net `+1`** budget stands, yielding **`+3` net Status Max** total across 3 Act III cards (`0 + 0 + 3×1`), bounded by the global `7–13` Status Pool cap during *Beginnings*.

- **Status Max:** `3×0 + 3×0 + 3×(+1) = +3 net` (base 30 -> 33 total across 3 pools, capped `7–13` each)
- **Abilities:** `3×(+2) + 3×(+2) + 3×(+1) = +15 net` (base 90 -> 105 total, average `11.67`, capped `6–18` each)
- **Skills:** `3×(+1) + 3×(+2) + 3×(+3) = +18 ranks` (capped `+3` per skill)

## 2. [RESOLVED for Starter Examples] Legacy Card Examples Rebalanced

The 4 starter example cards in `beginnings/cards/` (`act1-born-orc.json`, `act1-born-elf.json`, `act2-join-thieves-guild.json`, `act3-first-real-contract.json`) and `beginnings/data/sample_hooks_draft.json` have been rebalanced to strictly match the finalized Fixed Per-Card Budgets, exact tuple menus, `±2` per-stat cap, and canonical Character Sheet names (`Aim`, `Intellect`, `Fortitude`, `Exertion`).

- There is still **no complete full deck** yet—only these 4 validated starter cards (`2` Act I, `1` Act II, `1` Act III).
- Older un-ported chat examples (`Temple Ward`, `Dockside Urchin`, `Oath of the Silver Order`, `Cursed Reliquary`, `Rival's Duel`, `Siege at Redwater`, `The Whispering Archive`, `The Apprentice's Theft`, `The Border Skirmish`, `The Syndicate Debt`) remain unmigrated draft ideas from earlier `2d6`/`d20` iterations.

## 3. Minor Naming Drift Across Drafts

- `Archery` (early skill brainstorm) -> **`Aim`** (finalized Character Sheet).
- `Endurance` (used as both Attribute and Skill in early draft) -> **`Fortitude`** & **`Exertion`** (finalized Skills).
- `Intelligence` (in *Born an Orc*) -> **`Intellect`** (finalized Character Sheet).

## 4. Unresolved Rules in *Beginnings*

- **Cap Overflow Handling:** When a card would push an Attribute above `18` or below `6` (or Status Max outside `7–13`, or Skill Rank above `+3`), the notebook mentions excess points are *"either wasted or redirected to another Attribute in the same category"*, without locking one option.
- **Pity Margin / Anti-Bad-Luck Rule:** The notebook discussed granting `+2` after two consecutive failed rounds on the same Act slot, alongside spending a Fate token for **+2 Push**. The concise `Beginnings Ruleset & Fixed Act Budgets` markdown lists **Cycle**, **Hold**, and **Push (+2)**, but does not mention the pity margin.
- **Act I `[ORIGIN]` Auto-Choice vs. Check:** **[RESOLVED]** The 12 Act I heritage cards are auto-choice (no roll, empty `check`, omitted `dc`). The 24 Act I non-heritage event cards require a check at `DC 12`.
- **DC Calibration Table:** **[RESOLVED]** Locked across all 108 cards (`1d10 + Stat/Skill`): Act I heritage cards auto-pass; Act I event cards `DC 11–13` (avg `12.0`); Act II cards `DC 14–15` (avg `14.5`); Act III cards `DC 16–18` (avg `17.0`). Every rollable card uses two distinct DCs and two distinct check stats.
- **Alignment Resolution at End of Act III:** An earlier proposal suggested `0–1 = Neutral`, `2–3 = Aligned`, `4+ = Zealot/Paragon` based on net difference per axis (`|Law - Chaos|`, `|Good - Evil|`), with narrative permissions/gates. This was not re-confirmed in the concise ruleset summary.
- **Simultaneous Path Failure / Reshuffle:** Clarify whether a failed check allows retrying a different card in the same round or strictly waits until the next round's reveal (`Player Count + 2` cards).

## 5. Missing Core Rules for the Five Game Modes

`Clash!`, `Delve`, `Shadowbound`, `Intrigue`, and `Cipher` have high-level design concepts, reference board-game inspirations, and bridge-layer ideas, but **no finalized**:

- Core turn loops or physical component specs
- Win/loss conditions
- `0`-pool breakdown effects for `Body`, `Mind`, and `Emotion`
- Post-*Beginnings* character advancement / XP / skill-point rules
