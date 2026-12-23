package contextpack

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/richardelder2/soundingboard-agy/cli/internal/workspace"
)

// Build prints a token-disciplined context packet for a chapter, scene, or topic.
func Build(root, query string) error {
	var out strings.Builder
	out.WriteString(fmt.Sprintf("# Soundingboard Context Packet (%s)\n\n", query))

	if data, err := os.ReadFile(filepath.Join(root, "manuscript.json")); err == nil {
		var m workspace.Manifest
		if json.Unmarshal(data, &m) == nil {
			out.WriteString(fmt.Sprintf("- **Indexed Scenes:** %d\n", len(m.Scenes)))
		}
	}

	for _, name := range []string{"preferences.md", "canon.md", "threads.md"} {
		p := filepath.Join(root, name)
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		text := strings.TrimSpace(string(data))
		if len(text) > 2500 {
			text = text[:2500] + "\n... [truncated for token discipline]"
		}
		out.WriteString(fmt.Sprintf("\n## %s\n%s\n", name, text))
	}

	// If query matches a scene ID or substring in manuscript/scenes, include it
	if query != "" {
		scenesDir := filepath.Join(root, "manuscript", "scenes")
		if entries, err := os.ReadDir(scenesDir); err == nil {
			for _, e := range entries {
				if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
					continue
				}
				if strings.Contains(strings.ToLower(e.Name()), strings.ToLower(query)) {
					if data, err := os.ReadFile(filepath.Join(scenesDir, e.Name())); err == nil {
						out.WriteString(fmt.Sprintf("\n## %s\n%s\n", e.Name(), strings.TrimSpace(string(data))))
					}
				}
			}
		}
	}

	fmt.Print(out.String())
	return nil
}
