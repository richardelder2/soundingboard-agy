---
name: init-workspace
description: Set up a new book folder with a safe draft folder, Story Bible, plot tracker, and project settings (supports both planner and discovery-writer setups).
---

# Initialize Soundingboard Workspace

Set up a local-first, file-first Soundingboard novel workspace in the active directory.

## Steps

1. Run the `sb` CLI initializer in the workspace root (or bootstrap `sb` first if needed):
   ```bash
   sb init
   ```
   *(If `sb` is not yet built/installed, copy the scaffold templates from `../../templates/` directly into the workspace: `writers_room/{notes,beats,drafts,inputs}`, `stages/{01_onboarding,02_planning,03_drafting,04_diagnostics_edits,05_publishing}`, `manuscript/{scenes,chapters}`, `canon.md`, `threads.md`, `preferences.md`, and `manuscript.json`.)*
2. Offer a brief onboarding discovery check using `ask_question` for structured picks (genre/vibe, POV/tense, planner vs. discovery writer, and Solo vs. Hybrid mode), then seed `preferences.md`. Keep creative questions (premise, flaw, stakes) in plain chat.
3. Remind the author warmly that their draft folder (`writers_room/`) is a safe scratchpad: they can drop raw notes, beats, or drafts there immediately with zero formatting friction.
