package contextpack

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/richardelder2/soundingboard-agy/cli/internal/workspace"
)

var knownModes = map[string]bool{
	"dna":                true,
	"character-dna":      true,
	"interview":          true,
	"scene":              true,
	"setting":            true,
	"world":              true,
	"wiki":               true,
	"blind-reader":       true,
	"reader":             true,
	"plot-interrogator":  true,
	"interrogator":       true,
	"devil":              true,
	"causality":          true,
	"dialogue-heat":      true,
	"heat":               true,
	"unstuck":            true,
	"bloom":              true,
	"sensory-bloom":      true,
	"stage-scene":        true,
	"subplot-braid":      true,
	"subplot-collision":  true,
	"subplot-genesis":    true,
	"subplot-resolution": true,
	"theme":              true,
	"theme-weaver":       true,
	"bracket":            true,
	"naming":             true,
	"debrief":            true,
	"ingest-debrief":     true,
	"wwxdu":              true,
	"brainstorm":         true,
	"spark":              true,
	"continuity":         true,
	"launch-kit":         true,
}

const maxSectionBytes = 2500
const maxSceneMatches = 3
const maxSceneBytes = 4000

// ParseArgs splits optional mode verb from target query string.
func ParseArgs(args []string) (mode, target string) {
	if len(args) == 0 {
		return "general", ""
	}
	first := strings.ToLower(strings.TrimSpace(args[0]))
	if knownModes[first] {
		return first, strings.TrimSpace(strings.Join(args[1:], " "))
	}
	return "general", strings.TrimSpace(strings.Join(args, " "))
}

// Build prints a token-disciplined context packet for a mode + target query.
func Build(root, query string) error {
	args := strings.Fields(query)
	mode, target := ParseArgs(args)
	packet, err := Format(root, mode, target)
	if err != nil {
		return err
	}
	fmt.Print(packet)
	return nil
}

// Format builds the context packet string for a specific mode and target.
func Format(root, mode, target string) (string, error) {
	if mode == "" {
		mode = "general"
	}
	var out strings.Builder
	if target == "" {
		out.WriteString(fmt.Sprintf("# Soundingboard Context Packet (mode: %s)\n\n", mode))
	} else {
		out.WriteString(fmt.Sprintf("# Soundingboard Context Packet (mode: %s, target: %s)\n\n", mode, target))
	}

	if data, err := os.ReadFile(filepath.Join(root, "manuscript.json")); err == nil {
		var m workspace.Manifest
		if json.Unmarshal(data, &m) == nil {
			words := 0
			for _, s := range m.Scenes {
				words += s.Words
			}
			out.WriteString(fmt.Sprintf("- **Indexed Scenes:** %d (%d words)\n", len(m.Scenes), words))
		}
	}

	for _, name := range []string{"preferences.md", "canon.md", "threads.md"} {
		p := filepath.Join(root, name)
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		text := truncate(strings.TrimSpace(string(data)), maxSectionBytes)
		out.WriteString(fmt.Sprintf("\n## %s\n%s\n", name, text))
	}

	// Explicit target file inside workspace (including writers_room/ only when explicitly named)
	if target != "" {
		if explicit := resolveExplicitFile(root, target); explicit != "" {
			if data, err := os.ReadFile(explicit); err == nil {
				rel, _ := filepath.Rel(root, explicit)
				out.WriteString(fmt.Sprintf("\n## %s\n%s\n", filepath.ToSlash(rel), truncate(strings.TrimSpace(string(data)), maxSceneBytes)))
				return out.String(), nil
			}
		}

		// Otherwise search canonical manuscript/scenes/ only (preserves writers_room/ immunity shield).
		scenesDir := filepath.Join(root, "manuscript", "scenes")
		if entries, err := os.ReadDir(scenesDir); err == nil {
			targetLower := strings.ToLower(target)
			var matched int
			for _, e := range entries {
				if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
					continue
				}
				nameMatch := strings.Contains(strings.ToLower(e.Name()), targetLower)
				data, err := os.ReadFile(filepath.Join(scenesDir, e.Name()))
				if err != nil {
					continue
				}
				contentMatch := !nameMatch && strings.Contains(strings.ToLower(string(data)), targetLower)
				if nameMatch || contentMatch {
					out.WriteString(fmt.Sprintf("\n## manuscript/scenes/%s\n%s\n", e.Name(), truncate(strings.TrimSpace(string(data)), maxSceneBytes)))
					matched++
					if matched >= maxSceneMatches {
						break
					}
				}
			}
		}
	}

	return out.String(), nil
}

func resolveExplicitFile(root, target string) string {
	cleaned := filepath.Clean(target)
	if filepath.IsAbs(cleaned) {
		if info, err := os.Stat(cleaned); err == nil && !info.IsDir() {
			return cleaned
		}
		return ""
	}
	candidate := filepath.Join(root, cleaned)
	if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
		return candidate
	}
	return ""
}

func truncate(s string, limit int) string {
	if len(s) <= limit {
		return s
	}
	return s[:limit] + "\n... [truncated for token discipline]"
}
