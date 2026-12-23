---
name: spark
description: Pitch creative possibilities for any fuzzy character, plot twist, ending, secret, relationship, or scene using quick clickable rounds so the author can pick, remix, or reject ideas. The brainstorming counterpart to dig.
---

# Spark

Use when the author **wants ideas to react to** on any story element (character motive, twist, secret, ending, relationship seam, setting, or scene turn).

- Want to pull **only the author's own ideas** out (zero AI suggestions)? Route to `dig` instead.
- Want a deep worldbuilding card (public belief vs. hidden truth + 3 scene beats)? Route to `lore-brainstorm`.
- Stuck mid-draft on a stalled chapter and wanting sample rescue prose? Route to `unstuck`.

## Process

1. **Gather light context silently:**
   ```bash
   sb context spark <target_or_topic>
   ```
   Respect established facts in `canon.md` and the genre/tone in `preferences.md`. Never dump context output into chat.
2. **Run interactive, artifact-light rounds with `ask_question`:**
   - Each round asks **1 focused question** offering **3–4 genuinely distinct creative directions** (vary tone, cost, and angle — avoid slight variations of the same cliché).
   - Keep each option to 1 short punchy sentence so the author can scan and react quickly.
   - Let Antigravity's built-in "Other" box catch the author's custom twist or mashup.
3. **Iterate or lock in (author's pace):**
   - After each pick, push one layer deeper (*"Love that direction. What makes it hurt or complicate things?"* → another quick `ask_question` round, or plain chat if the author prefers).
   - Every 2–3 rounds, offer a quick off-ramp: keep sparking, switch to `dig` (no more AI ideas), or save what stuck.
4. **Save only what the author chooses to keep:**
   - Never auto-create heavy cards or edit scenes.
   - When the author confirms keepers, save their selected lines (and any custom wording verbatim) to `writers_room/notes/spark-<topic>-<YYYY-MM-DD>.md`, tagging any new world/character facts `[unverified spark YYYY-MM-DD]` only if offered for `canon.md` and approved.
