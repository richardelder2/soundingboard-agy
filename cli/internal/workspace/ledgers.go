package workspace

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Canon summarizes canon.md entries and lists [unverified] lore tags.
func Canon(root string, unverifiedOnly bool) error {
	p := filepath.Join(root, "canon.md")
	data, err := os.ReadFile(p)
	if err != nil {
		return fmt.Errorf("read canon.md: %w", err)
	}

	lines := strings.Split(string(data), "\n")
	var unverified []string
	verifiedRows := 0
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.Contains(trimmed, "[unverified") && !strings.Contains(trimmed, "[unverified sc-NNNN]") {
			unverified = append(unverified, fmt.Sprintf("L%d: %s", i+1, trimmed))
		} else if strings.HasPrefix(trimmed, "|") && !strings.HasPrefix(trimmed, "|---") && !strings.HasPrefix(trimmed, "| Entity") && !strings.HasPrefix(trimmed, "| Date") && !strings.HasPrefix(trimmed, "| [") {
			verifiedRows++
		}
	}

	if !unverifiedOnly {
		fmt.Printf("Canon Ledger: %d verified entries, %d unverified entries\n", verifiedRows, len(unverified))
	}
	if len(unverified) == 0 {
		fmt.Println("No [unverified] canon entries.")
		return nil
	}
	fmt.Println("Unverified entries:")
	for _, u := range unverified {
		fmt.Println("  " + u)
	}
	return nil
}

// Threads summarizes active and resolved threads from threads.md.
func Threads(root string) error {
	p := filepath.Join(root, "threads.md")
	data, err := os.ReadFile(p)
	if err != nil {
		return fmt.Errorf("read threads.md: %w", err)
	}

	lines := strings.Split(string(data), "\n")
	section := ""
	var active, resolved []string
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "## ") {
			section = trimmed
			continue
		}
		if !strings.HasPrefix(trimmed, "|") || strings.HasPrefix(trimmed, "|---") || strings.HasPrefix(trimmed, "| Thread ID") {
			continue
		}
		cols := splitMarkdownRow(trimmed)
		if len(cols) < 2 {
			continue
		}
		id := cols[0]
		desc := cols[1]
		if strings.Contains(section, "Active") {
			status := "open"
			if len(cols) >= 8 {
				status = cols[7]
			}
			active = append(active, fmt.Sprintf("%s: %s [%s]", id, desc, status))
		} else if strings.Contains(section, "Resolved") {
			resolved = append(resolved, fmt.Sprintf("%s: %s", id, desc))
		}
	}

	fmt.Printf("Thread Ledger: %d active, %d resolved\n", len(active), len(resolved))
	for _, a := range active {
		fmt.Println("  [active] " + a)
	}
	for _, r := range resolved {
		fmt.Println("  [closed] " + r)
	}
	return nil
}

// Doctor validates workspace structure, manifest sync, chapter playlists, and canon health.
func Doctor(root string) error {
	warnings := 0

	requiredDirs := []string{
		"writers_room/notes",
		"writers_room/beats",
		"writers_room/drafts",
		"writers_room/inputs",
		"stages/01_onboarding",
		"stages/02_planning",
		"stages/03_drafting",
		"stages/04_diagnostics_edits",
		"stages/05_publishing",
		"manuscript/scenes",
		"manuscript/chapters",
	}
	for _, d := range requiredDirs {
		if info, err := os.Stat(filepath.Join(root, d)); err != nil || !info.IsDir() {
			fmt.Printf("[warn] missing directory: %s\n", d)
			warnings++
		}
	}

	requiredFiles := []string{"canon.md", "threads.md", "preferences.md", "manuscript.json"}
	for _, f := range requiredFiles {
		if _, err := os.Stat(filepath.Join(root, f)); err != nil {
			fmt.Printf("[warn] missing file: %s\n", f)
			warnings++
		}
	}

	// Check manuscript.json sync with manuscript/scenes/
	sceneFiles := countSceneFiles(filepath.Join(root, "manuscript", "scenes"))
	if data, err := os.ReadFile(filepath.Join(root, "manuscript.json")); err == nil {
		var m Manifest
		if err := json.Unmarshal(data, &m); err != nil {
			fmt.Printf("[warn] invalid manuscript.json: %v\n", err)
			warnings++
		} else if len(m.Scenes) != sceneFiles {
			fmt.Printf("[warn] manuscript.json has %d scenes, disk has %d (run 'sb reindex')\n", len(m.Scenes), sceneFiles)
			warnings++
		} else {
			fmt.Printf("[ok] manuscript.json in sync (%d scenes)\n", sceneFiles)
		}
	}

	// Check canon.md unverified count
	if data, err := os.ReadFile(filepath.Join(root, "canon.md")); err == nil {
		count := 0
		for _, line := range strings.Split(string(data), "\n") {
			if strings.Contains(line, "[unverified") && !strings.Contains(line, "[unverified sc-NNNN]") {
				count++
			}
		}
		if count > 0 {
			fmt.Printf("[warn] canon.md has %d [unverified] entries\n", count)
			warnings++
		} else {
			fmt.Println("[ok] canon.md has 0 [unverified] entries")
		}
	}

	if warnings == 0 {
		fmt.Println("Doctor check passed: workspace healthy.")
	} else {
		fmt.Printf("Doctor check complete: %d warning(s).\n", warnings)
	}
	return nil
}

func splitMarkdownRow(row string) []string {
	trimmed := strings.Trim(row, "|")
	parts := strings.Split(trimmed, "|")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}

func countSceneFiles(scenesDir string) int {
	entries, err := os.ReadDir(scenesDir)
	if err != nil {
		return 0
	}
	n := 0
	for _, e := range entries {
		if !e.IsDir() && sceneFileRe.MatchString(e.Name()) {
			n++
		}
	}
	return n
}
