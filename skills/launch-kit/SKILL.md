---
name: launch-kit
description: Compile your finished book into clean print-ready HTML and build your back-cover blurb, ad hooks, synopsis, and query letter when ready to share or submit.
---

# Launch Kit (Publishing & Pitch Ceremony)

Mark the finish line with care: this is where a folder of scenes becomes a book you can hold, send, or pitch.

## References (Load Only What's Needed)

- `../../okf/craft/blurbs_queries_and_synopses.md`
- `../../templates/blurb_launch_kit.template.md`
- `../../templates/query_letter.template.md`
- `preferences.md`, `canon.md`, and `threads.md`

## Steps

1. **Confirm what the author wants to build** using `ask_question` (multi-select):
   - Compile a clean print-ready book file (`manuscript.html`)
   - Draft back-cover blurb + short ad hooks
   - Draft a 1-page query letter and narrative synopsis
   - Run a quick readiness check (`sb doctor` + `sb status`) first
2. **Readiness check (brief, warm):**
   - Run `sb status` and `sb doctor`. Flag unverified Story Bible notes or loose threads as optional reminders, never scolding blockers.
3. **Compile the manuscript:**
   - Run `sb compile stages/05_publishing/output/manuscript.html` (and note Pandoc EPUB/DOCX export only if the author asks and `pandoc` is installed).
   - Take a genuine pause to mark the milestone: report scene count, total words, and the clickable file path to `manuscript.html`.
4. **Draft pitch assets (only what was requested):**
   - Follow `../../okf/craft/blurbs_queries_and_synopses.md`: lead with protagonist, want, stakes, and hook without burying the voice in clichés.
   - Save approved outputs to `stages/05_publishing/output/blurb_launch_kit.md` and/or `stages/05_publishing/output/query_letter.md`.
   - Ask before overwriting existing files.
