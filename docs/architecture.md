# System Architecture

## Core Design Principles

1. **Modular Scene-Games:** Instead of resolving every RPG scene through one heavy rulebook, the GM swaps in a self-contained game module suited to the scene (`Clash!`, `Delve`, `Shadowbound`, `Intrigue`, `Cipher`).
2. **Minimal Arithmetic & Zero Bloat:** Options stay visible on the table (cards, tiles, boards, or tracks) rather than buried in lookup tables.
3. **Setting-Agnostic Core:** The Character Sheet and five modes remain era- and genre-neutral. Setting flavor (e.g., Fantasy ancestries vs. Steampunk origins) lives primarily inside swappable *Beginnings* decks and mode skins.
4. **Capped, Anti-Min-Max Progression:** *Beginnings* uses fixed per-Act net budgets, exact legal tuple menus, a `±2` per-stat-per-card cap, and global end-of-creation ceilings.

## Hub-and-Spoke Bridge Layer

Earlier iterations explored cross-mode card compatibility (poker-sized cards with mode-tag icons). That approach was superseded in favor of a **Character Sheet hub**:

- Every module **reads** starting state from the centralized Character Sheet (Status Pools, Attributes, Skills, permanent Boons & Banes).
- Every module **writes** lasting outcomes (pool depletion, permanent Skill Boons/Banes) back to the sheet when it ends.
- Temporary buffs/debuffs stay strictly inside the active module and clear when the module ends.
- After *Beginnings*, **Attributes are locked permanently**—only **Skills** receive ongoing Boons and Banes in play.

## Cross-Mode Carryover Concept

| Source Mode | Example Outputs (Bridges) |
| --- | --- |
| **Clash!** | Loot/gear, fame/intimidation; wounds (`Body`), noise/carnage (raising `Shadowbound` pressure) |
| **Delve** | Weapons/armor (Boons), relics/map fragments; exhaustion/hunger (`Body`/`Mind`), curses/banes |
| **Intrigue** | Secrets/weaknesses (Intel/leverage), disguises/passes; suspicion/bad rep, debts/favors |
| **Shadowbound** | Ambush advantages, stolen gear/blackmail; raised alarms (forced `Clash!`), heat/wanted status |
| **Cipher** | Unlocked vaults/shortcuts, disabled traps/defenses; triggered trap damage, wasted time |

*Note: Exact numeric conversion rules between individual modes and the three Status Pools (`Body`, `Mind`, `Emotion`) are not yet finalized in the design notebook.*
