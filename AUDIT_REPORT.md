# Soundingboard-AGY — Baseline Parity & Pre-Release Audit Report

**Target Repo:** [soundingboard-agy](file:///home/rae/Projects/soundingboard-agy)  
**Baseline Source:** [Soundingboard](file:///home/rae/Projects/Soundingboard)  
**Plugin Validation Status:** `agy plugin validate` passes (`21` skills, `1` hook), **but content, links, and CLI parity have critical gaps** before this is ready for real-world or Marketplace use.

---

## 1. Readiness Overview

```mermaid
flowchart LR
    A["Plugin Shell<br/>(plugin.json, logo, rules, hooks)"] -->|PASS| B["Content & Paths<br/>(skills, okf, templates)"]
    B -->|BROKEN REFS| C["CLI Parity<br/>(init, graduate, audit, compile)"]
    C -->|PARTIAL| D["Cross-Platform<br/>(Linux/macOS/Windows)"]
    D -->|LINUX ONLY| E["Marketplace Ready"]
```

| Area | Current State | Blocking? | Summary |
| :--- | :--- | :--- | :--- |
| **Plugin Manifest & Structure** | Valid | No | [plugin.json](file:///home/rae/Projects/soundingboard-agy/plugin.json), [logo.svg](file:///home/rae/Projects/soundingboard-agy/assets/logo.svg), [rules/AGENTS.md](file:///home/rae/Projects/soundingboard-agy/rules/AGENTS.md), and [hooks.json](file:///home/rae/Projects/soundingboard-agy/hooks.json) pass `agy plugin validate`. |
| **Skills (`skills/`)** | Mostly ported | **Yes** | 21 skills present, but [init-workspace](file:///home/rae/Projects/soundingboard-agy/skills/init-workspace/SKILL.md) and [narrative-authenticity](file:///home/rae/Projects/soundingboard-agy/skills/narrative-authenticity/SKILL.md) contain stale workspace paths. |
| **Templates (`templates/`)** | Polluted / Stale | **Yes** | 25 playbook templates are mixed into `templates/` with **146+** legacy `node scripts/` and `_config/` references. |
| **OKF Bundle (`okf/`)** | Stale refs | **Yes** | Core OKF docs still point to `_config/` and `node scripts/soundingboard.js`. |
| **Go CLI (`cli/`)** | Skeleton only | **Yes** | `init`, `status`, `reindex`, `graduate`, `audit`, `compile`, `context`, `okf-lint` exist, but lack full Soundingboard baseline logic (`canon`, `threads`, `ingest`, AI-tell/continuity diagnostics, chapter playlists). |
| **Windows Support** | Missing | Medium | [bin/sb](file:///home/rae/Projects/soundingboard-agy/bin/sb) and [hooks.json](file:///home/rae/Projects/soundingboard-agy/hooks.json) assume `bash`; no `sb.cmd` / `sb.ps1` wrapper yet. |

---

## 2. Broken Links & Stale Context Found

### A. Legacy References by Directory

| Directory | `node scripts/` | `soundingboard.js` | `pack-*.js` | `_config/` | `stages/.../output` | Primary Culprits |
| :--- | :---: | :---: | :---: | :---: | :---: | :--- |
| `templates/` | 53 | 36 | 17 | 40 | 46 | 25 `*_playbook.template.md` files + 27 `templates/setup/*_blueprint.md` files |
| `okf/` | 3 | 3 | 0 | 9 | 2 | [narrative_authenticity.md](file:///home/rae/Projects/soundingboard-agy/okf/narrative_authenticity.md), [narrative_audit_rubric.md](file:///home/rae/Projects/soundingboard-agy/okf/narrative_audit_rubric.md), [voice.md](file:///home/rae/Projects/soundingboard-agy/okf/voice.md), [SPECIFICATION.md](file:///home/rae/Projects/soundingboard-agy/okf/craft/SPECIFICATION.md) |
| `skills/` | 0 | 0 | 0 | 0 | 5 | [narrative-authenticity](file:///home/rae/Projects/soundingboard-agy/skills/narrative-authenticity/SKILL.md), [structure-humanize](file:///home/rae/Projects/soundingboard-agy/skills/structure-humanize/SKILL.md) |

### B. Specific Broken / Wrong Context Items in Skills

1. **[skills/init-workspace/SKILL.md](file:///home/rae/Projects/soundingboard-agy/skills/init-workspace/SKILL.md#L17):**
   - References `../../templates/setup/INDEX.md` as `setup/INDEX.md` (which does not exist in a freshly initialized novel workspace).
   - **Fix:** Point explicitly to `../../templates/setup/INDEX.md` (plugin-bundled).
2. **[skills/narrative-authenticity/SKILL.md](file:///home/rae/Projects/soundingboard-agy/skills/narrative-authenticity/SKILL.md#L29):**
   - Claims `sb audit [path]` writes reports to `stages/04_diagnostics_edits/output/reports/`. Our Go `sb audit` currently prints to stdout only.
   - **Fix:** Either make `sb audit` write markdown reports there when in a Soundingboard workspace, or update the skill text.
3. **[skills/structure-humanize/SKILL.md](file:///home/rae/Projects/soundingboard-agy/skills/structure-humanize/SKILL.md#L36):**
   - References `stages/02_planning/output/structure_plan.md`, but `sb init` does not create `stages/*/output/` or `stages/*/CONTEXT.md`.
4. **Playbook Separation (`templates/` vs. `playbooks/`):**
   - `templates/` currently mixes **workspace scaffold templates** (`canon.template.md`, `threads.template.md`) with **25 agent playbook contracts** (`*_playbook.template.md`).
   - **Fix:** Move `*_playbook.template.md` into `playbooks/` (or each skill's `references/`), rewrite their `node scripts/` calls to `sb` / native skill steps, and update the 19 skills to point there.

---

## 3. Baseline Parity Gaps (`Soundingboard` → `soundingboard-agy`)

### A. Workspace Scaffolding (`sb init`)

| Baseline File/Folder in `Soundingboard` | Status in `soundingboard-agy` `sb init` | Action Needed |
| :--- | :--- | :--- |
| `writers_room/{notes,beats,drafts,inputs}` | Created | Add `writers_room/inputs/README.md` from [inputs_readme.template.md](file:///home/rae/Projects/soundingboard-agy/templates/inputs_readme.template.md). |
| `stages/01_onboarding` .. `05_publishing` | Empty dirs only | Copy `CONTEXT.md` files from baseline [stages/](file:///home/rae/Projects/Soundingboard/stages) and create `output/` subdirs. |
| `canon.md`, `threads.md`, `preferences.md` | Minimal 3-line stubs | Seed from [canon.template.md](file:///home/rae/Projects/soundingboard-agy/templates/canon.template.md), [threads.template.md](file:///home/rae/Projects/soundingboard-agy/templates/threads.template.md), [preferences.template.md](file:///home/rae/Projects/soundingboard-agy/templates/preferences.template.md). |
| `.gitignore` | Missing | Seed from [project.gitignore](file:///home/rae/Projects/soundingboard-agy/templates/project.gitignore). |

### B. Go CLI (`cli/`) vs. Baseline `scripts/`

| Command | Baseline Capability | Current Go CLI State | Priority |
| :--- | :--- | :--- | :---: |
| `sb init` | Full scaffold + templates | Minimal dirs + 3 stubs | **P0** |
| `sb graduate <file>` | Allocates `sc-XXXX`, moves/copies to `manuscript/scenes/`, reindexes, **harvests proper nouns into `canon.md` as `[unverified sc-XXXX]`** | Allocates `sc-XXXX`, copies, reindexes (no canon harvest) | **P0** |
| `sb audit [path]` | Checks AI tells, embodied-emotion density, rhythm variance, tense slips, commandment fields, skips `writers_room/` | Only checks missing YAML frontmatter & `[unverified` tags | **P0** |
| `sb compile` | Reads `manuscript/chapters/ch-XX.md` playlists + break rationales → HTML | Compiles `manuscript/scenes/*.md` alphabetically (ignores `chapters/`) | **P1** |
| `sb canon` | Lists/verifies/promotes `[unverified]` canon entries | Not implemented | **P1** |
| `sb threads` | Lists open/dormant/resolved threads & dormancy counts | Not implemented | **P1** |
| `sb ingest <file>` | Imports external `.md`/`.txt` into `writers_room/inputs/` or scenes | Not implemented | **P2** |
| `sb doctor` | Checks workspace health, broken chapter playlist refs, ID collisions | Not implemented | **P1** |

---

## 4. Packaging & Cross-Platform Gaps

1. **GitHub Release URL ([bin/sb](file:///home/rae/Projects/soundingboard-agy/bin/sb#L22)):** Points to `https://github.com/richardelder2/soundingboard-agy/releases/latest/download/...`, which will 404 until the repo is pushed and a `v*` tag is released.
2. **Windows Entrypoint:** [release.yml](file:///home/rae/Projects/soundingboard-agy/.github/workflows/release.yml) builds `sb-windows-amd64.exe`, but there is no `bin/sb.cmd` or `bin/sb.ps1` wrapper and [hooks.json](file:///home/rae/Projects/soundingboard-agy/hooks.json) invokes `bash -c`.

---

## 5. Recommended Fix Order

1. **P0 — Clean Content & Paths:**
   - Move `templates/*playbook*.md` → `playbooks/` and update all 19 skills + `okf/` + `templates/setup/` to remove every `_config/`, `node scripts/`, and `soundingboard.js` reference.
   - Fix `skills/init-workspace/SKILL.md` (`../../templates/setup/INDEX.md`).
2. **P0 — Baseline Workspace & CLI Parity:**
   - Upgrade `sb init` to seed full templates + `stages/*/CONTEXT.md` + `.gitignore`.
   - Upgrade `sb graduate` (canon proper-noun harvesting) and `sb audit` (AI-tell / rhythm / continuity checks + optional report output).
3. **P1 — Chapters, Canon, Threads, Doctor:**
   - Update `sb compile` to assemble via `manuscript/chapters/ch-XX.md` playlists.
   - Implement `sb canon`, `sb threads`, and `sb doctor` in Go.
4. **P2 — Cross-Platform & Release:**
   - Add `bin/sb.cmd` for Windows, push to GitHub, tag `v3.0.0`, and re-run `agy plugin validate`.
