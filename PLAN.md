# Soundingboard-AGY — Multi-Phase Implementation Plan

> **How to use across conversations:** Open `/home/rae/Projects/soundingboard-agy` as the active workspace in a fresh chat and say:
> *"Execute Phase N of PLAN.md"*
> Each phase is self-contained and ends with an explicit verification command before checking off tasks.

---

## Phase 1 (P0) — Fold Playbooks into Skills & Purge Legacy Debt
- [x] Move the 18 1:1 `*_playbook.template.md` files from `templates/` into `skills/<skill>/references/playbook.md` and update each `SKILL.md` to reference `./references/playbook.md`.
- [x] Consolidate the remaining 7 playbooks into lean skills (`bracket-edit`, `tactical-naming`, `tactical-worldbuilding`, `ingest-debrief`) and fold `git_playbook` essentials into `rules/AGENTS.md` (no extra skill).
- [x] Tighten verbose `SKILL.md` descriptions (~25–30 words max) to preserve token efficiency for \$20 plans.
- [x] Fix [skills/init-workspace/SKILL.md](skills/init-workspace/SKILL.md) (`setup/INDEX.md` → `../../templates/setup/INDEX.md`) and align [skills/narrative-authenticity/SKILL.md](skills/narrative-authenticity/SKILL.md) + [skills/structure-humanize/SKILL.md](skills/structure-humanize/SKILL.md).
- [x] Purge all `14` legacy `SAGA` acronym references in `okf/craft/` and moved playbooks, and rewrite all `node scripts/`, `soundingboard.js`, `pack-*.js`, and `_config/` references in `skills/*/references/`, `okf/`, and `templates/setup/`.
- [x] **Verify:** Run a repo-wide Python check confirming `0` legacy hits, `0` `SAGA` acronym hits, `0` `.ps1` files, `0` broken links, and `agy plugin validate .` passes.

---

## Phase 2 (P0) — Self-Contained `sb init` & `stages/` Parity
- [x] Copy `stages/01_onboarding`..`05_publishing` `CONTEXT.md` files from `/home/rae/Projects/Soundingboard/stages/` into `templates/stages/`.
- [x] Embed workspace templates (`canon.template.md`, `threads.template.md`, `preferences.template.md`, `inputs_readme.template.md`, `project.gitignore`, and `templates/stages/*/CONTEXT.md`) into the Go binary via `//go:embed`.
- [x] Upgrade `sb init` in [cli/internal/workspace/workspace.go](cli/internal/workspace/workspace.go) to seed full templates, `stages/*/output/` directories, `writers_room/inputs/README.md`, and `.gitignore`.
- [x] **Verify:** Rebuild `bin/sb-local`, run `sb init` in a fresh scratch folder, and confirm all baseline files/dirs exist.

---

## Phase 3 (P0–P1) — Go CLI Baseline Parity
- [x] **`sb graduate`** ([cli/internal/workspace/workspace.go](cli/internal/workspace/workspace.go)): Harvest candidate proper nouns into `canon.md` tagged `[unverified sc-XXXX]` (skipping existing entries) and support `--move`.
- [x] **`sb audit`** ([cli/internal/audit/audit.go](cli/internal/audit/audit.go)): Port deterministic diagnostics (AI-tell lexical slop, embodied-emotion density, em-dash/triad counts, sentence rhythm variance, missing frontmatter) while strictly skipping `writers_room/` unless targeted; write `stages/04_diagnostics_edits/output/reports/audit_latest.md` when in a workspace.
- [x] **`sb compile`** ([cli/internal/compile/html.go](cli/internal/compile/html.go)): Assemble via `manuscript/chapters/ch-XX.md` playlists (with chapter headings & break rationales) when chapters exist, falling back to `manuscript/scenes/*.md`.
- [x] **Add `sb canon`, `sb threads`, and `sb doctor`** subcommands in `cli/`.
- [x] **Verify:** Run `go test ./...` and test all subcommands end-to-end in `/home/rae/.gemini/antigravity/scratch/soundingboard-test-novel`.

---

## Phase 4 (P2) — Cross-Platform & Release Readiness
- [x] Add `bin/sb.cmd` for Windows and ensure `hooks.json` degrades cleanly across shells.
- [x] Rebuild `bin/sb-local`, run `sb okf-lint okf`, run `go test ./...`, and run `agy plugin validate .`.
- [x] Initialize Git in `/home/rae/Projects/soundingboard-agy`, verify clean `git status`, and prepare `v3.0.0` tag for GitHub Releases.
