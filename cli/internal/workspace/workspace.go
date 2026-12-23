package workspace

import (
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

//go:embed templates
var embeddedTemplates embed.FS

type SceneEntry struct {
	ID    string `json:"id"`
	File  string `json:"file"`
	Title string `json:"title,omitempty"`
	Words int    `json:"words"`
}

type Manifest struct {
	Version string       `json:"version"`
	Scenes  []SceneEntry `json:"scenes"`
}

var sceneFileRe = regexp.MustCompile(`^sc-(\d{4})\.md$`)

// Init creates the local-first Soundingboard directory structure if missing.
func Init(root string) error {
	dirs := []string{
		"writers_room/notes",
		"writers_room/beats",
		"writers_room/drafts",
		"writers_room/inputs",
		"stages/01_onboarding/output",
		"stages/02_planning/output",
		"stages/03_drafting/output",
		"stages/04_diagnostics_edits/output/reports",
		"stages/05_publishing/output",
		"manuscript/scenes",
		"manuscript/chapters",
	}
	for _, d := range dirs {
		if err := os.MkdirAll(filepath.Join(root, d), 0o755); err != nil {
			return err
		}
	}

	seeds := []struct {
		dest string
		src  string
	}{
		{"canon.md", "templates/canon.template.md"},
		{"threads.md", "templates/threads.template.md"},
		{"preferences.md", "templates/preferences.template.md"},
		{"writers_room/inputs/README.md", "templates/inputs_readme.template.md"},
		{".gitignore", "templates/project.gitignore"},
		{"stages/01_onboarding/CONTEXT.md", "templates/stages/01_onboarding/CONTEXT.md"},
		{"stages/02_planning/CONTEXT.md", "templates/stages/02_planning/CONTEXT.md"},
		{"stages/03_drafting/CONTEXT.md", "templates/stages/03_drafting/CONTEXT.md"},
		{"stages/04_diagnostics_edits/CONTEXT.md", "templates/stages/04_diagnostics_edits/CONTEXT.md"},
		{"stages/05_publishing/CONTEXT.md", "templates/stages/05_publishing/CONTEXT.md"},
	}
	for _, s := range seeds {
		p := filepath.Join(root, s.dest)
		if _, err := os.Stat(p); os.IsNotExist(err) {
			data, err := embeddedTemplates.ReadFile(s.src)
			if err != nil {
				return fmt.Errorf("read embedded template %s: %w", s.src, err)
			}
			if err := os.WriteFile(p, data, 0o644); err != nil {
				return err
			}
		}
	}

	if err := Reindex(root); err != nil {
		return err
	}
	fmt.Println("Initialized local-first Soundingboard workspace.")
	return nil
}

// Reindex scans manuscript/scenes and rebuilds manuscript.json losslessly.
func Reindex(root string) error {
	scenesDir := filepath.Join(root, "manuscript", "scenes")
	entries, err := os.ReadDir(scenesDir)
	if err != nil && !os.IsNotExist(err) {
		return err
	}

	var scenes []SceneEntry
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		m := sceneFileRe.FindStringSubmatch(e.Name())
		if m == nil {
			continue
		}
		data, err := os.ReadFile(filepath.Join(scenesDir, e.Name()))
		if err != nil {
			return err
		}
		scenes = append(scenes, SceneEntry{
			ID:    "sc-" + m[1],
			File:  filepath.ToSlash(filepath.Join("manuscript", "scenes", e.Name())),
			Words: countWords(string(data)),
		})
	}

	sort.Slice(scenes, func(i, j int) bool { return scenes[i].ID < scenes[j].ID })
	manifest := Manifest{Version: "3.0", Scenes: scenes}
	out, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(root, "manuscript.json"), append(out, '\n'), 0o644)
}

// Status prints a concise summary of indexed scenes and total word count.
func Status(root string) error {
	if err := Reindex(root); err != nil {
		return err
	}
	data, err := os.ReadFile(filepath.Join(root, "manuscript.json"))
	if err != nil {
		return err
	}
	var m Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return err
	}
	totalWords := 0
	for _, s := range m.Scenes {
		totalWords += s.Words
	}
	fmt.Printf("Soundingboard Status: %d scenes, %d words\n", len(m.Scenes), totalWords)
	return nil
}

// Graduate promotes a draft into manuscript/scenes/sc-XXXX.md, harvests candidate proper nouns into canon.md, and reindexes.
func Graduate(root, draftPath string, move bool) error {
	data, err := os.ReadFile(draftPath)
	if err != nil {
		return err
	}
	scenesDir := filepath.Join(root, "manuscript", "scenes")
	if err := os.MkdirAll(scenesDir, 0o755); err != nil {
		return err
	}
	nextID := nextSceneNumber(scenesDir)
	sceneID := fmt.Sprintf("sc-%04d", nextID)
	destName := sceneID + ".md"
	destPath := filepath.Join(scenesDir, destName)
	if err := os.WriteFile(destPath, data, 0o644); err != nil {
		return err
	}
	if move {
		if err := os.Remove(draftPath); err != nil {
			return fmt.Errorf("move graduated draft %s: %w", draftPath, err)
		}
	}

	candidates := harvestProperNouns(stripFrontmatter(string(data)))
	added, err := appendCanonCandidates(root, sceneID, candidates)
	if err != nil {
		return err
	}

	if err := Reindex(root); err != nil {
		return err
	}
	action := "Graduated"
	if move {
		action = "Moved and graduated"
	}
	fmt.Printf("%s %s -> manuscript/scenes/%s (%d new canon candidates harvested)\n", action, draftPath, destName, added)
	return nil
}

var properNounRe = regexp.MustCompile(`\b([A-Z][a-zA-Z'-]{2,})\b`)

var commonStarters = map[string]bool{
	"The": true, "She": true, "He": true, "They": true, "There": true, "These": true, "Those": true,
	"This": true, "That": true, "When": true, "Where": true, "What": true, "Which": true, "Who": true,
	"Why": true, "How": true, "But": true, "And": true, "For": true, "With": true, "From": true,
	"Into": true, "Then": true, "Now": true, "Here": true, "After": true, "Before": true, "While": true,
	"Though": true, "Although": true, "Because": true, "Since": true, "Until": true, "Unless": true,
	"Yes": true, "Not": true, "All": true, "Some": true, "One": true, "Two": true, "Three": true,
	"First": true, "Last": true, "Next": true, "Still": true, "Even": true, "Just": true, "Only": true,
	"Every": true, "Each": true, "Both": true, "More": true, "Most": true, "Many": true, "Much": true,
	"Chapter": true, "Scene": true, "His": true, "Her": true, "Their": true, "Our": true, "Your": true,
}

func harvestProperNouns(prose string) []string {
	type stats struct {
		midSentence bool
		count       int
	}
	seen := make(map[string]*stats)
	var order []string

	for _, match := range properNounRe.FindAllStringSubmatchIndex(prose, -1) {
		word := prose[match[2]:match[3]]
		if commonStarters[word] {
			continue
		}
		isMid := isMidSentence(prose, match[2])
		st, ok := seen[word]
		if !ok {
			st = &stats{}
			seen[word] = st
			order = append(order, word)
		}
		st.count++
		if isMid {
			st.midSentence = true
		}
	}

	var out []string
	for _, w := range order {
		st := seen[w]
		if st.midSentence || st.count >= 2 {
			out = append(out, w)
		}
	}
	return out
}

func isMidSentence(text string, idx int) bool {
	if idx == 0 {
		return false
	}
	i := idx - 1
	// Skip opening quotes/parens
	for i >= 0 && (text[i] == '"' || text[i] == '\'' || text[i] == '(') {
		i--
	}
	// Skip horizontal whitespace
	for i >= 0 && (text[i] == ' ' || text[i] == '\t') {
		i--
	}
	if i < 0 {
		return false
	}
	switch text[i] {
	case '\n', '\r', '.', '!', '?':
		return false
	}
	return true
}

func appendCanonCandidates(root, sceneID string, candidates []string) (int, error) {
	if len(candidates) == 0 {
		return 0, nil
	}
	canonPath := filepath.Join(root, "canon.md")
	data, err := os.ReadFile(canonPath)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, nil
		}
		return 0, err
	}
	canonLower := strings.ToLower(string(data))

	var newEntries []string
	for _, c := range candidates {
		if strings.Contains(canonLower, strings.ToLower(c)) {
			continue
		}
		newEntries = append(newEntries, fmt.Sprintf("| %s | — | %s | %s | Auto-harvested candidate | [unverified %s] |", c, c, sceneID, sceneID))
	}
	if len(newEntries) == 0 {
		return 0, nil
	}

	var buf strings.Builder
	content := strings.TrimRight(string(data), "\n")
	buf.WriteString(content)
	buf.WriteString("\n")
	if !strings.Contains(content, "## Harvested Candidates") {
		buf.WriteString("\n## Harvested Candidates\n| Entity | Nicknames / Aliases | Canonical Spelling | Established In | Notes | Status |\n|---|---|---|---|---|---|")
	}
	for _, row := range newEntries {
		buf.WriteString("\n" + row)
	}
	buf.WriteString("\n")

	if err := os.WriteFile(canonPath, []byte(buf.String()), 0o644); err != nil {
		return 0, err
	}
	return len(newEntries), nil
}

func stripFrontmatter(s string) string {
	if strings.HasPrefix(s, "---\n") {
		if idx := strings.Index(s[4:], "\n---"); idx != -1 {
			return s[4+idx+4:]
		}
	}
	return s
}

func nextSceneNumber(scenesDir string) int {
	entries, err := os.ReadDir(scenesDir)
	if err != nil {
		return 1
	}
	max := 0
	for _, e := range entries {
		m := sceneFileRe.FindStringSubmatch(e.Name())
		if m != nil {
			var n int
			fmt.Sscanf(m[1], "%d", &n)
			if n > max {
				max = n
			}
		}
	}
	return max + 1
}

func countWords(s string) int {
	// Strip YAML frontmatter if present
	if strings.HasPrefix(s, "---\n") {
		if idx := strings.Index(s[4:], "\n---"); idx != -1 {
			s = s[4+idx+4:]
		}
	}
	return len(strings.Fields(s))
}
