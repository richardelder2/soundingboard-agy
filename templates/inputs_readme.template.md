# Author Inputs Vault (`writers_room/inputs/`)

This directory is the author's dedicated drop-zone for raw, unedited materials.

## Structure
- `writers_room/inputs/` — Raw chapter scenes, rough drafts, `.docx` files, Scrivener exports, audio transcripts, brain dumps, and research scraps.
- `writers_room/drafts/` — Working copies you are actively revising before moving them into your book.

## Immutable Preservation Rule
Files placed in `writers_room/inputs/` are **sacred and append-only**. Automated tools, diagnostics, and AI agents will **never** overwrite, truncate, or delete files inside `writers_room/inputs/`.

When you run `sb graduate <file>` (or ask the agent to move a draft into your book), Soundingboard will:
1. Keep your original file untouched in `writers_room/inputs/`
2. Save a formatted scene into `manuscript/scenes/sc-XXXX.md`
3. Update `manuscript.json` with your scene and word count
4. Automatically harvest candidate character and world facts into `canon.md` tagged `[unverified sc-XXXX]`
5. Offer a debrief of what emerged on the page.
