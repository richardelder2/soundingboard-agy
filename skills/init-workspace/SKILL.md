---
name: init-workspace
description: Initialize a local-first Soundingboard novel workspace with writers_room/, stages/, manuscript/, canon.md, and threads.md.
---

# Initialize Soundingboard Workspace

Set up a local-first, file-first Soundingboard novel workspace in the active directory.

## Steps

1. Run the `sb` CLI initializer in the workspace root (or bootstrap `sb` first if needed):
   ```bash
   sb init
   ```
   *(If `sb` is not yet built/installed, copy the scaffold templates from `../../templates/` directly into the workspace: `writers_room/{notes,beats,drafts,inputs}`, `stages/{01_onboarding,02_planning,03_drafting,04_diagnostics_edits,05_publishing}`, `manuscript/{scenes,chapters}`, `canon.md`, `threads.md`, `preferences.md`, and `manuscript.json`.)*
2. Offer a brief onboarding discovery interview (genre, POV/tense, target length, Solo vs. Hybrid mode) using `../../templates/setup/INDEX.md` to seed `preferences.md`.
3. Remind the author that `writers_room/` is immunity-shielded: they can drop raw notes, beats, or drafts there immediately with zero frontmatter or linter friction.
