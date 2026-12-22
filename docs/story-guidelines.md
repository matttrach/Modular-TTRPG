# Story & Creative Guidelines

These guidelines govern all Story Hooks, character prompts, and module flavor text across **Modular TTRPG**.

## Setting-Agnostic / No Implied Lore

- **Leave Worldbuilding to the GM:** Card titles, path names, modifier reasons, and Character Hooks must **not** infer specific world lore, named places, landmarks, factions, or historical events (avoid phrases like *"Ruined Keep"*, *"Fading Glade"*, *"Cold Spire"*, *"Silent Forge"*, *"Deep Gate"*, *"Ash-Winds"*, *"Iron Oath"*, or *"Brass Bell"*).
- **Use Generic Archetypes:** Keep path names and prompts concise and open-ended (e.g., *Duty-Bound*, *Kind-Hearted*, *Traditionalist*, *Outcast*, *Artisan*, *Protector*, *Wanderer*, *Caretaker*, *Tinkerer*, *Secret-Keeper*, *Nomad*, *Enforcer*) so the GM and player can decide where and how each choice fits their own campaign world.

## Tone & Aesthetic

- **Classic High Fantasy:** Grounded in classic tabletop fantasy archetypes (Tolkien and AD&D feel) while remaining generic and free of Lord of the Rings IP names, places, or trademarks.
- **Emotional Range:** Somber, bittersweet, and melancholy themes are welcome—such as quiet grief, exile, loss, duty, rivalry, and hard choices—without dictating a specific setting's history.

## Age-Appropriateness Guardrails (Under 16)

All card text and default hooks are written for a **young-teen / under-16** audience:

- **Exclude:** Sex or sexual content, murder, gore, famine, suicide, or starving.
- **Prefer:** Hard moral choices, exile, rivalry, ambition, secrecy, stubborn pride, duty, curiosity, quiet loss, and bittersweet departure.
- **Writing Evil Without Breaking Under-16 Rules:** Instead of depicting murder, gore, or literal starvation/famine, convey real moral harm through taking someone's last tools, savings, or shelter; beating down someone who can't fight back; framing an innocent to lose everything; leaving someone trapped or blamed; or cruel intimidation.

## Alignment & Card Structure Rules

- **Non-Opposite Alignment Pairs:** Every 2-path Story Hook card must pair **orthogonal (adjacent)** alignments on the 2-axis track—**never** opposites (`Law` vs `Chaos` or `Good` vs `Evil`) and never duplicates.
  - **Allowed pairs:** `Law + Good`, `Law + Evil`, `Chaos + Good`, `Chaos + Evil`.
  - **Forbidden pairs:** `Law + Chaos`, `Good + Evil`, and identical pairs (`Law + Law`, etc.).
- **Enforced by Code:** The Go validator (`beginnings/checker.go`) rejects any 2-path card with opposite or identical alignments.

### Alignment Definitions

- **Chaotic:** Resists structure and authority, dislikes following rules, and values freedom.
- **Lawful:** Seeks structure and authority; often uncomfortable not knowing what to do next or facing situations they can't predict or control.
- **Good:** Values improving the lives of others and feels uncomfortable with violence; often struggles with the reality of hurting others to protect the people they care about in harsh environments.
- **Evil:** Enjoys despicable, depraved, or selfish behavior; feels uncomfortable allowing others to get the better of them (as they see it) or passing up any possible advantage they can take. *(Card text still stays under-16 safe—no graphic depravity, gore, sex, or murder.)*

### Neutral Circumstance Card Titles

Every Story Hook card across the deck must have a **unique title** (enforced as a hard error by `checkhooks`) that names a **neutral circumstance or moment**—never summarizing, pairing, or telegraphing the two choices (avoid `"X & Y"` path-splitting titles).

### Evil vs. Chaos Rubric

Do **not** label merely unlawful, mischievous, blunt, or moody behavior as `Evil`.

- **Chaos** is about **breaking rules, defying authority, and acting impulsively or unorthodoxly** (e.g., sneaking past curfew, taking a wild gamble, bending a rigid schedule, or outsmarting a wealthy bully).
- **Evil** causes **real, lasting harm to others for selfish ends**, including:
  - Exploiting or taking from vulnerable people who cannot afford the loss (e.g., stripping a struggling family's last tools or savings rather than tricking someone wealthy).
  - Using violence, cruelty, or intimidation **when not protecting anyone** (e.g., hurting someone who already yielded or beating down someone weaker).
  - Framing an innocent person so they suffer harsh, lasting ruin (exile, crippling debt, or loss of livelihood).
  - Sabotaging what others depend on, or knowingly handing a dangerous item to someone who will use it to hurt others, purely for profit.

## Act I–III Card Decks (`108` cards)

- **Act I — Child (`36` cards):** Nature (`act1-born-*`, 12), Environment/Socioeconomic (`act1-upbringing-*`, 12), and Nurture (`act1-nurture-*`, 12).
  - **Heritage-in-Path Origins (`act1-born-*`):** Origin cards name a neutral birth circumstance while each of the 2 paths represents a **distinct race/heritage** (**Human** is the only heritage spanning all `4` alignments; each of the other `10` heritages — High Elf, Wood Elf, Dark Elf, Mountain Dwarf, Hill Dwarf, Halfling, Gnome, Orc, Half-Elf, Half-Orc — appears on `2` paths pairing a traditional D&D lean with an unconventional twist).
- **Act II — Adolescent (`36` cards):** Trouble & Overconfidence (12), Danger & Escape (12), and Early Craft & Proving Yourself (12).
- **Act III — Young Adult (`36` cards):** Established Professions (12), First Achievements (12), and Things Defeated (12).

## Optional GM Table Guidance (Not Core Rules)

These are **campaign-tone options**, not codified rules or validator/simulator constraints:

- **No Evil Characters (Optional):** For heroic tables, many GMs choose to disallow finishing *Beginnings* with an `Evil` alignment—and as `simhooks` shows, doing so also naturally tempers pure `Strength`-focused min-maxing (which leans `Evil`). It is intentionally left out of the core rules so anti-hero or darker tables remain supported.
- **No Neutral / Tied Alignments (Optional):** Many GMs prefer characters to finish with a clear alignment rather than a tie (Neutral) so they enter play with strong convictions, while grittier campaigns may welcome Neutral characters to lean into morally gray stories.
