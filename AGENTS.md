# Soundingboard-AGY — Project Instructions

Follow `~/.config/agents/AGENTS.md` for all global rules of behavior.

## Repo Scope

- This repository is an **Antigravity Plugin** (`plugin.json` at root).
- Keep `plugin.json` strictly limited to supported top-level keys (`name`, `displayName`, `version`, `description`, `logo`, `author`, `homepage`, `repository`, `suggestedPrompts`, `disabled`).
- Keep `rules/AGENTS.md` concise and token-disciplined (always-on while the plugin is enabled).
- Keep `cli/` in Go with zero external runtime dependencies (`sb compile` outputs clean print-ready HTML only).
- Validate changes with `agy plugin validate` before committing.
