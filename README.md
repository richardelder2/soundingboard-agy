# Soundingboard (`soundingboard-agy`)

**Local-First, File-First Novel Engineering Plugin for Antigravity.**

> **The author is the novelist; the system bends to the author, never the author to the system.**
> **The human author always holds the red pen. The AI never unilaterally rewrites author prose.**

## What This Plugin Ships

- **Rules (`rules/AGENTS.md`):** Authorial Sovereignty, Solo/Hybrid-first modes, The Bracket Method (`[suggestion]`), Earned Ceremony & Plain-Language Concierge tone, Interactive Choices (`ask_question` popups where structured; plain chat in `dig` / `character-interview`), Dynamic Context Isolation, and the `writers_room/` Immunity Shield.
- **29 Craft & Workflow Skills (`skills/`):**
  - *Start & Keep Things Straight:* `start-here`, `init-workspace`, `ingest-debrief`, `graduate-scene`, `continuity-check`
  - *Discover, Spark & Plan:* `dig`, `spark`, `stage-scene`, `therefore-but`, `plot-interrogator`, `unstuck`
  - *Cast, Voice & Worlds:* `character-dna`, `character-interview`, `wwxdu`, `tactical-naming`, `lore-brainstorm`, `tactical-worldbuilding`
  - *Subplots & Theme:* `subplot-genesis`, `subplot-braid`, `subplot-collision`, `subplot-resolution`, `theme-weaver`
  - *Sharpen, Road-Test & Launch:* `sensory-bloom`, `dialogue-heat`, `blind-reader`, `narrative-authenticity`, `structure-humanize`, `bracket-edit`, `launch-kit`
- **OKF Knowledge Bundle (`okf/`):** 139 Open Knowledge Format craft cards, narrative audit rubrics, and voice calibration guides (including the Four Throughlines lens, Discovery Writer Fast-Track, and Blurb/Query craft guide).
- **Lifecycle Hooks (`hooks.json`):** Cross-platform `sb hook` handlers providing dormant-safe `SessionStart` orientation, `PreToolUse` protection for `writers_room/inputs/` and Solo Mode scenes, and silent `PostToolUse` reindexing.
- **Workspace Templates (`templates/`):** Local-first Markdown/YAML templates (`writers_room/`, `stages/`, `manuscript/`, `canon.md`, `threads.md`, `preferences.md`).
- **Zero-Prereq Go CLI (`cli/`):** Single-binary `sb` tool with cross-platform GitHub Releases and auto-bootstrappers (`scripts/sb` for Linux/macOS, `scripts/sb.cmd` for Windows).

## Quickstart

1. **Install the plugin:**
   ```bash
   git clone https://github.com/richardelder2/soundingboard-agy.git
   agy plugin install ./soundingboard-agy
   ```
   *(For local development, symlink this repository into `~/.gemini/config/plugins/soundingboard`.)*
2. **Initialize a novel workspace:** Open any empty novel folder or Obsidian vault in Antigravity and ask:
   > *"Set up my book project in this folder and help me get started."*
   *(Or run `scripts/sb init` directly.)*

## `sb` CLI Commands

| Command | Purpose |
| :--- | :--- |
| `sb init` | Scaffold local-first workspace (`writers_room/`, `stages/`, `manuscript/`, `canon.md`, `threads.md`, `preferences.md`) |
| `sb status` | Show scene/chapter counts and word totals |
| `sb reindex` | Rebuild `manuscript.json` from `manuscript/scenes/` |
| `sb graduate [--move] <draft>` | Promote a draft into `manuscript/scenes/sc-XXXX.md` and harvest `[unverified]` canon entries |
| `sb canon [--unverified]` | Inspect `canon.md` entries and `[unverified]` tags |
| `sb threads` | Summarize active and resolved threads in `threads.md` |
| `sb doctor` | Validate workspace structure, manifest sync, and canon health |
| `sb context [mode] [target]` | Assemble a token-disciplined context packet (skips `writers_room/` unless explicitly named) |
| `sb hook <event>` | Handle Antigravity lifecycle hooks (`session-start`, `pre-tool`, `post-tool`) via JSON stdin/stdout |
| `sb audit [path]` | Run deterministic prose/continuity diagnostics (skips `writers_room/` by default) |
| `sb okf-lint [dir]` | Validate OKF markdown files |
| `sb compile [out.html]` | Compile scenes into clean, print-ready HTML |

*(Windows note: if using `hooks.json` natively under `cmd.exe`, update hook commands to `scripts\\sb.cmd hook <event>`.)*

## Privacy, Safety & Transparency

- **Zero data egress:** No telemetry, analytics, or remote uploads of prompts, reasoning, drafts, or tool outputs. Outside Soundingboard novel workspaces, hooks remain completely dormant (`{}`).
- **No remote instruction overrides:** All rules (`rules/AGENTS.md`), skills (`skills/`), and craft guides (`okf/`) ship statically inside this plugin bundle and never fetch or override instructions remotely.
- **No silent binary installs or auto-approvals:**
  - Lifecycle hooks (`scripts/sb hook ...`) **never download binaries or access the network**. If the `sb` binary is not yet cached locally, hooks output `{}` and exit immediately.
  - Pre-built CLI binaries are fetched from this repository's GitHub Releases (`richardelder2/soundingboard-agy`) **only** when a user or authorized tool command explicitly invokes `scripts/sb` (such as `scripts/sb init`), or can be built locally from `cli/`.
  - `PreToolUse` never emits `auto_approve`. It delegates normal writes to standard Antigravity permission checks, blocks writes to the immutable `writers_room/inputs/` vault (`deny`), and enforces confirmation before modifying `manuscript/scenes/` in Solo Mode (`force_ask`).

## Building Locally (Optional)

Pre-built binaries for Linux (`amd64`), macOS (`amd64`, `arm64`), and Windows (`amd64`) are downloaded automatically on first run. To build from source (requires Go 1.22+):

```bash
cd cli
go build -o ../scripts/sb-local ./cmd/sb
```

## License

[MIT](LICENSE)
