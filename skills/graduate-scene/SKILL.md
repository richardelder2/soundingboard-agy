---
name: graduate-scene
description: Graduate a draft from writers_room/ into manuscript/scenes/sc-XXXX.md with YAML frontmatter, reindexing, and canon harvesting.
---

# Graduate Scene (Playbook #19)

Promote a draft from the immunity-shielded `writers_room/` into the canonical `manuscript/scenes/` pool.

## Steps

1. Read the target draft in `writers_room/drafts/` (or ask which file to graduate).
2. Check if YAML frontmatter is complete (`pov`, `location`, `value_in`, `value_out`, `threads`, 5 commandments). If missing, offer the 3 Author-Paced pathways from `./references/playbook.md`:
   - **Path 1 (AI Proposal):** Propose frontmatter fields from the prose for author approval.
   - **Path 2 (Author Scaffold):** Insert a commented YAML block with suggestions from `canon.md` and `threads.md`.
   - **Path 3 (Conversational):** Discuss turning point, stakes, and crisis in chat, then write the YAML.
3. Run `sb graduate <path-to-draft>` to allocate `sc-XXXX`, move/copy into `manuscript/scenes/`, update `manuscript.json`, and harvest new proper nouns into `canon.md` tagged `[unverified sc-XXXX]`.
