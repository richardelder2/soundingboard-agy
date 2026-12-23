# Soundingboard (`soundingboard-agy`)

**Local-First, File-First Novel Engineering Plugin for Antigravity.**

> **The author is the novelist; the system bends to the author, never the author to the system.**
> **The human author always holds the red pen. The AI never unilaterally rewrites author prose.**

## What This Plugin Ships

- **Rules (`rules/AGENTS.md`):** Authorial Sovereignty, Solo/Hybrid-first modes, The Bracket Method (`[suggestion]`), Dynamic Context Isolation, and the `writers_room/` Immunity Shield.
- **25 Craft & Workflow Skills (`skills/`):**
  - *Workspace & Pipeline:* `init-workspace`, `graduate-scene`, `ingest-debrief`, `bracket-edit`
  - *Planning & Structure:* `dig`, `stage-scene`, `therefore-but`, `plot-interrogator`, `structure-humanize`, `unstuck`
  - *Characters & Dialogue:* `character-dna`, `character-interview`, `dialogue-heat`, `tactical-naming`, `wwxdu`
  - *Subplots & Theme:* `subplot-genesis`, `subplot-braid`, `subplot-collision`, `subplot-resolution`, `theme-weaver`
  - *Prose & World:* `sensory-bloom`, `narrative-authenticity`, `blind-reader`, `lore-brainstorm`, `tactical-worldbuilding`
- **OKF Knowledge Bundle (`okf/`):** 136 Open Knowledge Format craft cards, narrative audit rubrics, and voice calibration guides.
- **Workspace Templates (`templates/`):** Local-first Markdown/YAML templates (`writers_room/`, `stages/`, `manuscript/`, `canon.md`, `threads.md`).
- **Zero-Prereq Go CLI (`cli/`):** Single-binary `sb` tool with cross-platform GitHub Releases and auto-bootstrappers (`bin/sb` for Linux/macOS, `bin/sb.cmd` for Windows).

## Quickstart

1. **Install the plugin:**
   ```bash
   git clone https://github.com/richardelder2/soundingboard-agy.git
   agy plugin install ./soundingboard-agy
   ```
   *(For local development, symlink this repository into `~/.gemini/config/plugins/soundingboard`.)*
2. **Initialize a novel workspace:** Open any empty novel folder or Obsidian vault in Antigravity and ask:
   > *"Initialize a local-first Soundingboard novel workspace here."*
   *(Or run `bin/sb init` directly.)*

## `sb` CLI Commands

| Command | Purpose |
| :--- | :--- |
| `sb init` | Scaffold local-first workspace (`writers_room/`, `stages/`, `manuscript/`, `canon.md`, `threads.md`) |
| `sb status` | Show scene/chapter counts and word totals |
| `sb reindex` | Rebuild `manuscript.json` from `manuscript/scenes/` and `chapters/` |
| `sb graduate [--move] <draft>` | Promote a draft into `manuscript/scenes/sc-XXXX.md` and harvest `[unverified]` canon entries |
| `sb canon [--unverified]` | Inspect `canon.md` entries and `[unverified]` tags |
| `sb threads` | Summarize active and resolved threads in `threads.md` |
| `sb doctor` | Validate workspace structure, manifest sync, and canon health |
| `sb context [query]` | Assemble a token-disciplined context packet |
| `sb audit [path]` | Run deterministic prose/continuity diagnostics (skips `writers_room/` by default) |
| `sb okf-lint [dir]` | Validate OKF markdown files |
| `sb compile [out.html]` | Compile chapter playlists or scenes into clean, print-ready HTML |

## Building Locally (Optional)

Pre-built binaries for Linux (`amd64`), macOS (`amd64`, `arm64`), and Windows (`amd64`) are downloaded automatically on first run. To build from source (requires Go 1.22+):

```bash
cd cli
go build -o ../bin/sb-local ./cmd/sb
```

## License

[MIT](LICENSE)
