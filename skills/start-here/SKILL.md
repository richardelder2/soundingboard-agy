---
name: start-here
description: Friendly front door for a novel project. Checks the current folder, walks new writers through setting up a book (planner or discovery writer), or suggests the best next step using clickable choices.
---

# Start Here

Meet the author where they are and route them without making them memorize commands or folder names.

## Steps

1. **Check the folder quietly:**
   - Look for `preferences.md`, `manuscript.json`, or `writers_room/`.
   - If present, run `sb status` behind the scenes (never dump raw CLI output unless helpful).
2. **Blank folder (Day 1 — Earned Kickoff):**
   - Greet warmly in 1–2 sentences and explain the core promise: *your book stays in plain files on your computer, and nothing gets rewritten without your say-so.*
   - Use `ask_question` with 1 focused question (2 max):
     - **How do you like to work?** *(Write messy first and organize later / Plan the shape first / A mix of both / I already have drafts to drop in)*
     - **How should we work together?** *(Solo: I write 100% / Hybrid: bracketed margin notes together / Co-write only when I ask)*
   - Hand off to `init-workspace` to create the folder, then gently invite their first idea, genre, or rough draft.
3. **Existing book workspace (Light Orientation):**
   - Share a 1-line snapshot (scene count, word count, any unverified Story Bible notes).
   - Use `ask_question` to offer 3–4 tailored next moves (plus "Other"):
     - e.g. *Spark options for a character, twist, or scene* (`spark`)
     - *Talk through an idea one question at a time* (`dig`)
     - *Move a draft from my draft folder into my book* (`graduate-scene`)
     - *Check my latest draft for pacing or continuity* (`blind-reader` / `continuity-check`)
     - *Build my book file, blurb, or query letter* (`launch-kit`)
4. **Stay artifact-light:** Do not create extra planning docs unless the author chooses to keep something.
