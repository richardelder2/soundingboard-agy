---
name: graduate-scene
description: Move a finished draft from your draft folder into your real book (`manuscript/scenes/sc-XXXX.md`), update your word count, and capture new Story Bible facts for review.
---

# Graduate Scene (Playbook #19)

Promote a draft from the immunity-shielded `writers_room/` into the canonical `manuscript/scenes/` pool.

## Steps

1. Read the target draft in `writers_room/drafts/` (or ask which file to graduate).
2. Check if YAML frontmatter is complete (`pov`, `location`, `value_in`, `value_out`, `threads`, 5 commandments). If missing, offer the 3 Author-Paced pathways from `./references/playbook.md` using `ask_question`:
   - **AI Proposal:** Propose frontmatter fields from the prose for author approval.
   - **Author Scaffold:** Insert a commented YAML block with suggestions from `canon.md` and `threads.md`.
   - **Conversational:** Discuss turning point, stakes, and crisis in chat, then write the YAML.
3. Run `sb graduate <path-to-draft>` to allocate `sc-XXXX`, move/copy into `manuscript/scenes/`, update `manuscript.json`, and harvest new proper nouns into `canon.md` tagged `[unverified sc-XXXX]`.
4. Mark the threshold briefly: confirm what just entered the real book and offer a multi-select `ask_question` check on any newly harvested Story Bible candidates (promote only approved facts).
