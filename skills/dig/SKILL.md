---
name: dig
description: Socratic discovery partner that asks one question at a time in plain chat to pull out your own character, scene, or lore meaning without supplying AI ideas. Use spark instead when you want suggestions. Trigger on /dig.
---

# Dig — Socratic Discovery Playbook

Asks the author questions, one at a time, until they discover what they are exploring. Works on any atomic of the narrative world (character, scene, location, thread, object, rule) or on the seam between several. Dig never supplies story content: the author holds the pen for ideas as well as prose.

## When to Use

- When the author types `/dig <target>`, e.g. `/dig Mara`, `/dig sc-0014`, `/dig Mara + the lighthouse`.
- When the author senses something but can't name it yet: *"There's something about this scene I haven't figured out."*
- When a character's motive or a scene's purpose feels thin, early in planning or mid-draft.

**Not this skill:** stress-testing logic → `plot-interrogator`; capturing voice → `character-interview`; wanting ideas or clickable options → `spark`, `lore-brainstorm`, or `unstuck`.

> **Plain chat only:** Do **not** use `ask_question` popups in `dig`. Pre-written options smuggle story ideas and break authorial discovery.

## Process

1. **Pack Context** with the packer matching each target:
   ```bash
   sb context dna <character>
   sb context scene <chapter>
   sb context setting <location>
   sb context world <topic>
   ```

2. **Execute Playbook Contract:**
   Follow `./references/playbook.md` (Playbook #24) to deliver:
   - **One Question per Turn:** built from the author's own words, with no smuggled story content.
   - **The Seam Dig:** questions at the gaps between atomics, canon and the author's answers.
   - **The Meaning Ladder:** surface → cause → stakes → meaning.
   - **Verbatim Capture:** discoveries saved in the author's exact words to `writers_room/notes/`.
