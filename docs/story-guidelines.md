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

## Alignment & Card Structure Rules

- **Non-Opposite Alignment Pairs:** Every 2-path Story Hook card must pair **orthogonal (adjacent)** alignments on the 2-axis track—**never** opposites (`Law` vs `Chaos` or `Good` vs `Evil`) and never duplicates.
  - **Allowed pairs:** `Law + Good`, `Law + Evil`, `Chaos + Good`, `Chaos + Evil`.
  - **Forbidden pairs:** `Law + Chaos`, `Good + Evil`, and identical pairs (`Law + Law`, etc.).
- **Enforced by Code:** The Go validator (`beginnings/checker.go`) rejects any 2-path card with opposite or identical alignments.
- **Act I Race Hooks:** Classic generic fantasy ancestries (`Human`, `Elf`, `Dwarf`, `Halfling`, `Gnome`, `Orc`), each with 2 orthogonal-alignment paths obeying the locked Act I budget (`Status Max Net 0`, `Ability Net +2`, `Skill Rank Net +1`, `±2` max per stat/skill/pool per path).
