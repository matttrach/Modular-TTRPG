# Gaps, Discrepancies, and Open Design Questions

This document tracks every unresolved question, math discrepancy, or conflict found across the three sources in the *Modular TTRPG* notebook (`Beginnings Ruleset & Fixed Act Budgets`, `Beginnings Core Mechanics`, and `Character Sheet`). Nothing below has been fabricated or silently assumed.

## 1. Arithmetic Discrepancy: 9-Card Status Max Total

In `Beginnings Core Mechanics`, the finalized Fixed Per-Card Budgets table sets:

- **Act I (3 cards):** Status Max Net `0`
- **Act II (3 cards):** Status Max Net `0`
- **Act III (3 cards):** Status Max Net `+1`

The accompanying summary line in the chat states *"Status Max: +1 net total"*, which appears to forget multiplying Act III's `+1` by 3 cards. With 3 Act III cards per character, the guaranteed total is **`+3` net Status Max** (not `+1`).

- **Abilities:** `3×(+2) + 3×(+2) + 3×(+1) = +15 net` (base 90 -> 105 total, average `11.67`).
- **Skills:** `3×(+1) + 3×(+2) + 3×(+3) = +18 ranks`.

The Go balance checker enforces the **per-card** Act budget (`0`, `0`, `+1`), so a 9-card run produces `+3` Status Max net.

## 2. Legacy Card Examples vs. Finalized Fixed Act Budgets

Every concrete Hook card drafted in the chat logs came from **earlier** iterations before the Fixed Per-Card Budgets and exact tuple menus were locked in:

- **Dice System Drift:** Older examples use `2d6 + Stat vs. TN 7/8/9` (`The Apprentice's Theft`, `The Border Skirmish`, `The Syndicate Debt`), `d20 + Stat vs. DC 12/14/16` (`Born an Elf`, `Temple Ward`, `Dockside Urchin`, `Oath of the Silver Order`, `Cursed Reliquary`, `Rival's Duel`, `Siege at Redwater`, `The Whispering Archive`), or `1d10 + Ability/Skill vs. DC 14–18` (`Join the Thieves' Guild`, `The First Real Contract`). The locked ruleset uses **`1d10 + Stat/Skill`**.
- **Orc Ancestry Parity:** In the user's Act I example *Born an Orc*, `Warlike Clan` has `+2 Str, +2 End, -2 Emp` (Net `+2`, legal tuple `(+2, +2, -2)`) and `+1 Melee`, while `Peaceful Clan` has `+2 End, +2 Emp, -2 Intelligence, -1 Wits` (Net `+1`, **illegal** under Act I's fixed Net `+2` budget). Dropping `-1 Wits` (moving it to GM Hook notes) brings it into compliance.
- **No Finalized Full Deck:** There is no complete, finalized Act I / Act II / Act III card deck yet—only isolated draft examples.

## 3. Minor Naming Drift Across Drafts

- `Archery` (early skill brainstorm) -> **`Aim`** (finalized Character Sheet).
- `Endurance` (used as both Attribute and Skill in early draft) -> **`Fortitude`** & **`Exertion`** (finalized Skills).
- `Intelligence` (in *Born an Orc*) -> **`Intellect`** (finalized Character Sheet).

## 4. Unresolved Rules in *Beginnings*

- **Cap Overflow Handling:** When a card would push an Attribute above `18` or below `6` (or Status Max outside `7–13`, or Skill Rank above `+3`), the notebook mentions excess points are *"either wasted or redirected to another Attribute in the same category"*, without locking one option.
- **Pity Margin / Anti-Bad-Luck Rule:** The notebook discussed granting `+2` after two consecutive failed rounds on the same Act slot, alongside spending a Fate token for **+2 Push**. The concise `Beginnings Ruleset & Fixed Act Budgets` markdown lists **Cycle**, **Hold**, and **Push (+2)**, but does not mention the pity margin.
- **Act I `[ORIGIN]` Auto-Choice vs. Check:** Earlier notes split Act I into `[ORIGIN]` (no roll, max 1 Ancestry card) and `[EVENT]` (roll required). The concise ruleset summary omits this tag distinction.
- **DC Calibration Table:** No finalized fixed DC table per Act is listed in the concise ruleset summary (earlier 1d10 discussions suggested `DC 12` for Act I events, `DC 14–15` for Act II, `DC 16–18` for Act III).
- **Alignment Resolution at End of Act III:** An earlier proposal suggested `0–1 = Neutral`, `2–3 = Aligned`, `4+ = Zealot/Paragon` based on net difference per axis (`|Law - Chaos|`, `|Good - Evil|`), with narrative permissions/gates. This was not re-confirmed in the concise ruleset summary.
- **Simultaneous Path Failure / Reshuffle:** Clarify whether a failed check allows retrying a different card in the same round or strictly waits until the next round's reveal (`Player Count + 2` cards).

## 5. Missing Core Rules for the Five Game Modes

`Clash!`, `Delve`, `Shadowbound`, `Intrigue`, and `Cipher` have high-level design concepts, reference board-game inspirations, and bridge-layer ideas, but **no finalized**:

- Core turn loops or physical component specs
- Win/loss conditions
- `0`-pool breakdown effects for `Body`, `Mind`, and `Emotion`
- Post-*Beginnings* character advancement / XP / skill-point rules
