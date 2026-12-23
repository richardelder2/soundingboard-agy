# Soundingboard (`soundingboard-agy`)

**Local-First, File-First Novel Engineering Plugin for Antigravity.**

> **The author is the novelist; the system bends to the author, never the author to the system.**
> **The human author always holds the red pen. The AI never unilaterally rewrites author prose.**

## What This Plugin Ships

- **Rules (`rules/AGENTS.md`):** Authorial Sovereignty, Solo/Hybrid-first modes, The Bracket Method, Dynamic Context Isolation, and the `writers_room/` Immunity Shield.
- **Craft & Workflow Skills (`skills/`):** 19 narrative craft skills + `init-workspace` (scaffolds local-first novel folders) + `graduate-scene`.
- **OKF Knowledge Bundle (`okf/`):** Open Knowledge Format craft cards, narrative audit rubric, and voice calibration guides.
- **Workspace Templates (`templates/`):** Local-first Markdown/YAML templates (`writers_room/`, `stages/`, `manuscript/`, `canon.md`, `threads.md`).
- **Zero-Prereq Go CLI (`cli/`):** Single-binary `sb` tool (`init`, `reindex`, `graduate`, `canon`, `threads`, `audit`, `okf-lint`, `compile`, `status`) with cross-platform GitHub Releases and a first-run bootstrapper (`bin/sb`).

## Quickstart

1. Clone and install the plugin:
   ```bash
   git clone https://github.com/richardelder2/soundingboard-agy.git
   agy plugin install ./soundingboard-agy
   ```
   *(For local development, symlink this repository into `~/.gemini/config/plugins/soundingboard`.)*
2. Open any empty novel folder or Obsidian vault in Antigravity.
3. Ask: *"Initialize a local-first Soundingboard novel workspace here."*

## Building the `sb` Binary Locally

```bash
cd cli
go build -o ../bin/sb-local ./cmd/sb
```
