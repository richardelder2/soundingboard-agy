package audit

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

var (
	aiTellTerms = []string{
		"delve", "tapestry", "testament", "palpable", "cacophony", "symphony",
		"kaleidoscope", "labyrinth", "ministrations", "orbs", "unspoken",
		"etched", "resonated", "ozone", "electricity",
		"let out a breath", "didn't realize", "shivers down",
		"heart hammered", "stomach dropped", "knuckles turned white",
		"eyes widened", "breath hitched", "silence stretched",
	}

	embodiedTerms = []string{
		"heart", "breath", "chest", "stomach", "throat", "pulse",
		"jaw", "knuckles", "fists", "tears", "shiver", "tremble", "sweat",
	}

	triadRe    = regexp.MustCompile(`\b[a-zA-Z]+,\s+[a-zA-Z]+,\s+and\s+[a-zA-Z]+\b`)
	sentenceRe = regexp.MustCompile(`[.!?]+(?:\s+|$)`)
)

// SceneReport holds deterministic diagnostic metrics for a single scene.
type SceneReport struct {
	Path            string
	Words           int
	EmDashes        int
	EmDashPer1k     float64
	Triads          int
	TriadPer1k      float64
	EmbodiedCount   int
	EmbodiedPer1k   float64
	SentenceCount   int
	SentenceStdDev  float64
	AITellHits      []string
	Advisories      []string
}

// Run executes deterministic checks on manuscript/scenes (strictly skipping writers_room/ unless targeted).
func Run(root, target string) error {
	if target != "" {
		rep, err := analyzeScene(target)
		if err != nil {
			return err
		}
		printSceneReport(rep)
		fmt.Printf("Audited %s: %d advisory notes.\n", target, len(rep.Advisories))
		return nil
	}

	scenesDir := filepath.Join(root, "manuscript", "scenes")
	entries, err := os.ReadDir(scenesDir)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Println("No manuscript/scenes/ found yet. (writers_room/ is immunity-shielded.)")
			return nil
		}
		return err
	}

	var names []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".md") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)

	var reports []SceneReport
	totalAdvisories := 0
	for _, name := range names {
		p := filepath.Join(scenesDir, name)
		rep, err := analyzeScene(p)
		if err != nil {
			return err
		}
		printSceneReport(rep)
		reports = append(reports, rep)
		totalAdvisories += len(rep.Advisories)
	}

	if err := writeWorkspaceReport(root, reports, totalAdvisories); err != nil {
		return err
	}

	fmt.Printf("Audit complete: %d scenes checked, %d advisory notes.\n", len(reports), totalAdvisories)
	return nil
}

func analyzeScene(path string) (SceneReport, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return SceneReport{}, err
	}
	raw := string(data)
	rep := SceneReport{Path: path}

	if !strings.HasPrefix(raw, "---\n") {
		rep.Advisories = append(rep.Advisories, "missing YAML frontmatter")
	}
	if strings.Contains(raw, "[unverified") {
		rep.Advisories = append(rep.Advisories, "contains [unverified] lore tag")
	}

	prose := stripFrontmatter(raw)
	words := strings.Fields(prose)
	rep.Words = len(words)
	lowerProse := strings.ToLower(prose)

	for _, term := range aiTellTerms {
		if strings.Contains(lowerProse, term) {
			rep.AITellHits = append(rep.AITellHits, term)
		}
	}
	if len(rep.AITellHits) > 0 {
		rep.Advisories = append(rep.Advisories, fmt.Sprintf("AI-tell lexical hits (%d): %s", len(rep.AITellHits), strings.Join(rep.AITellHits, ", ")))
	}

	rep.EmDashes = strings.Count(prose, "—") + strings.Count(prose, "--")
	rep.Triads = len(triadRe.FindAllString(prose, -1))
	for _, w := range words {
		clean := strings.Trim(strings.ToLower(w), ".,!?;:\"'()[]—-")
		for _, et := range embodiedTerms {
			if clean == et {
				rep.EmbodiedCount++
				break
			}
		}
	}

	if rep.Words > 0 {
		scale := 1000.0 / float64(rep.Words)
		rep.EmDashPer1k = float64(rep.EmDashes) * scale
		rep.TriadPer1k = float64(rep.Triads) * scale
		rep.EmbodiedPer1k = float64(rep.EmbodiedCount) * scale
	}

	if rep.EmDashPer1k > 8.0 && rep.EmDashes >= 3 {
		rep.Advisories = append(rep.Advisories, fmt.Sprintf("high em-dash rate (%.1f/1k words, %d total)", rep.EmDashPer1k, rep.EmDashes))
	}
	if rep.TriadPer1k > 5.0 && rep.Triads >= 2 {
		rep.Advisories = append(rep.Advisories, fmt.Sprintf("triad stacking (%.1f/1k words, %d total)", rep.TriadPer1k, rep.Triads))
	}
	if rep.EmbodiedPer1k > 12.0 && rep.EmbodiedCount >= 4 {
		rep.Advisories = append(rep.Advisories, fmt.Sprintf("high embodied-emotion density (%.1f/1k words)", rep.EmbodiedPer1k))
	}

	rep.SentenceCount, rep.SentenceStdDev = sentenceRhythmStdDev(prose)
	if rep.SentenceCount >= 8 && rep.SentenceStdDev < 4.5 {
		rep.Advisories = append(rep.Advisories, fmt.Sprintf("low sentence rhythm variance (stdev %.2f across %d sentences)", rep.SentenceStdDev, rep.SentenceCount))
	}

	return rep, nil
}

func sentenceRhythmStdDev(prose string) (int, float64) {
	parts := sentenceRe.Split(strings.TrimSpace(prose), -1)
	var lengths []float64
	for _, p := range parts {
		wc := len(strings.Fields(p))
		if wc > 0 {
			lengths = append(lengths, float64(wc))
		}
	}
	n := len(lengths)
	if n == 0 {
		return 0, 0
	}
	var sum float64
	for _, l := range lengths {
		sum += l
	}
	mean := sum / float64(n)
	var sqDiff float64
	for _, l := range lengths {
		d := l - mean
		sqDiff += d * d
	}
	return n, math.Sqrt(sqDiff / float64(n))
}

func printSceneReport(rep SceneReport) {
	for _, adv := range rep.Advisories {
		fmt.Printf("[advisory] %s: %s\n", rep.Path, adv)
	}
}

func writeWorkspaceReport(root string, reports []SceneReport, totalAdvisories int) error {
	stageDir := filepath.Join(root, "stages", "04_diagnostics_edits")
	_, stageErr := os.Stat(stageDir)
	_, manifestErr := os.Stat(filepath.Join(root, "manuscript.json"))
	if os.IsNotExist(stageErr) && os.IsNotExist(manifestErr) {
		return nil
	}

	reportsDir := filepath.Join(stageDir, "output", "reports")
	if err := os.MkdirAll(reportsDir, 0o755); err != nil {
		return err
	}

	var b strings.Builder
	b.WriteString("# Soundingboard Mechanical Audit Report\n\n")
	b.WriteString(fmt.Sprintf("- **Generated:** %s\n", time.Now().Format(time.RFC3339)))
	b.WriteString(fmt.Sprintf("- **Scenes Checked:** %d\n", len(reports)))
	b.WriteString(fmt.Sprintf("- **Advisory Notes:** %d\n\n", totalAdvisories))
	b.WriteString("| Scene | Words | Em-Dashes/1k | Triads/1k | Embodied/1k | Sent StdDev | Advisories |\n")
	b.WriteString("|---|---|---|---|---|---|---|\n")
	for _, r := range reports {
		advText := "Clean"
		if len(r.Advisories) > 0 {
			advText = strings.Join(r.Advisories, "; ")
		}
		b.WriteString(fmt.Sprintf("| %s | %d | %.1f | %.1f | %.1f | %.2f | %s |\n",
			filepath.Base(r.Path), r.Words, r.EmDashPer1k, r.TriadPer1k, r.EmbodiedPer1k, r.SentenceStdDev, advText))
	}

	return os.WriteFile(filepath.Join(reportsDir, "audit_latest.md"), []byte(b.String()), 0o644)
}

func stripFrontmatter(s string) string {
	if strings.HasPrefix(s, "---\n") {
		if idx := strings.Index(s[4:], "\n---"); idx != -1 {
			return s[4+idx+4:]
		}
	}
	return s
}
