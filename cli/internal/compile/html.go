package compile

import (
	"fmt"
	"html"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type chapterPlaylist struct {
	ID             string
	Number         string
	Title          string
	Scenes         []string
	BreakRationale string
}

// HTML compiles manuscript/chapters/ch-*.md playlists (or falls back to manuscript/scenes/*.md)
// into a clean, print-ready HTML file for PDF/hardcopy proofing.
func HTML(root, outPath string) error {
	chaptersDir := filepath.Join(root, "manuscript", "chapters")
	chEntries, chErr := os.ReadDir(chaptersDir)
	var chFiles []string
	if chErr == nil {
		for _, e := range chEntries {
			if !e.IsDir() && strings.HasSuffix(e.Name(), ".md") {
				chFiles = append(chFiles, e.Name())
			}
		}
		sort.Strings(chFiles)
	}

	var body strings.Builder
	var summary string

	if len(chFiles) > 0 {
		totalScenes := 0
		for _, chName := range chFiles {
			raw, err := os.ReadFile(filepath.Join(chaptersDir, chName))
			if err != nil {
				return err
			}
			ch := parseChapterPlaylist(string(raw), strings.TrimSuffix(chName, ".md"))
			heading := formatChapterHeading(ch)

			body.WriteString("<section class=\"chapter\">\n")
			body.WriteString(fmt.Sprintf("  <h1 class=\"chapter-heading\">%s</h1>\n", html.EscapeString(heading)))

			for idx, scID := range ch.Scenes {
				scFile := scID
				if !strings.HasSuffix(scFile, ".md") {
					scFile += ".md"
				}
				scRaw, err := os.ReadFile(filepath.Join(root, "manuscript", "scenes", scFile))
				if err != nil {
					return fmt.Errorf("chapter %s references missing scene %s: %w", chName, scFile, err)
				}
				if idx > 0 {
					body.WriteString("  <hr class=\"scene-break\">\n")
				}
				writeSceneParagraphs(&body, stripFrontmatter(string(scRaw)))
				totalScenes++
			}

			if ch.BreakRationale != "" {
				body.WriteString(fmt.Sprintf("  <aside class=\"break-rationale\"><strong>Break Rationale:</strong> %s</aside>\n", html.EscapeString(ch.BreakRationale)))
			}
			body.WriteString("</section>\n")
		}
		summary = fmt.Sprintf("Compiled %d chapters (%d scenes) -> %s", len(chFiles), totalScenes, outPath)
	} else {
		scenesDir := filepath.Join(root, "manuscript", "scenes")
		entries, err := os.ReadDir(scenesDir)
		if err != nil {
			return fmt.Errorf("read %s: %w", scenesDir, err)
		}

		var files []string
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(e.Name(), ".md") {
				files = append(files, e.Name())
			}
		}
		sort.Strings(files)

		for _, name := range files {
			raw, err := os.ReadFile(filepath.Join(scenesDir, name))
			if err != nil {
				return err
			}
			body.WriteString("<section class=\"scene\">\n")
			body.WriteString(fmt.Sprintf("  <h2 class=\"scene-id\">%s</h2>\n", html.EscapeString(strings.TrimSuffix(name, ".md"))))
			writeSceneParagraphs(&body, stripFrontmatter(string(raw)))
			body.WriteString("</section>\n")
		}
		summary = fmt.Sprintf("Compiled %d scenes -> %s", len(files), outPath)
	}

	doc := fmt.Sprintf(`<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <title>Manuscript Proof</title>
  <style>
    @page { margin: 1in; }
    body { font-family: Georgia, serif; line-height: 1.65; max-width: 68ch; margin: 2rem auto; color: #111; }
    .chapter, .scene { margin-bottom: 3rem; page-break-after: always; }
    .chapter-heading { font-size: 1.4rem; letter-spacing: 0.04em; margin-bottom: 1.5rem; border-bottom: 1px solid #ddd; padding-bottom: 0.4rem; }
    .scene-id { font-size: 0.85rem; text-transform: uppercase; letter-spacing: 0.08em; color: #666; }
    .scene-break { border: 0; text-align: center; margin: 1.5rem 0; }
    .scene-break::before { content: "* * *"; color: #666; letter-spacing: 0.4em; }
    .break-rationale { margin-top: 2rem; padding: 0.75rem 1rem; background: #f7f7f7; border-left: 3px solid #999; font-size: 0.85rem; color: #444; }
    p { text-indent: 1.5em; margin: 0 0 0.75em; }
  </style>
</head>
<body>
%s</body>
</html>
`, body.String())

	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(outPath, []byte(doc), 0o644); err != nil {
		return err
	}
	fmt.Println(summary)
	return nil
}

func writeSceneParagraphs(b *strings.Builder, prose string) {
	for _, para := range strings.Split(strings.TrimSpace(prose), "\n\n") {
		p := strings.TrimSpace(para)
		if p == "" {
			continue
		}
		b.WriteString("  <p>" + html.EscapeString(p) + "</p>\n")
	}
}

func formatChapterHeading(ch chapterPlaylist) string {
	label := ch.ID
	if ch.Number != "" {
		label = "Chapter " + ch.Number
	}
	if ch.Title != "" && ch.Title != "[Chapter Title]" {
		if label != "" {
			return label + ": " + ch.Title
		}
		return ch.Title
	}
	return label
}

func parseChapterPlaylist(raw, fallbackID string) chapterPlaylist {
	ch := chapterPlaylist{ID: fallbackID}
	if !strings.HasPrefix(raw, "---\n") {
		return ch
	}
	end := strings.Index(raw[4:], "\n---")
	if end == -1 {
		return ch
	}
	fm := raw[4 : 4+end]
	inScenes := false
	for _, line := range strings.Split(fm, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if strings.HasPrefix(trimmed, "- ") && inScenes {
			sc := strings.TrimSpace(strings.TrimPrefix(trimmed, "- "))
			sc = strings.Trim(sc, `"'`)
			if sc != "" {
				ch.Scenes = append(ch.Scenes, sc)
			}
			continue
		}
		inScenes = false
		colon := strings.Index(trimmed, ":")
		if colon == -1 {
			continue
		}
		key := strings.TrimSpace(trimmed[:colon])
		val := strings.TrimSpace(trimmed[colon+1:])
		val = strings.Trim(val, `"'`)
		switch key {
		case "id":
			if val != "" {
				ch.ID = val
			}
		case "number":
			ch.Number = val
		case "title":
			ch.Title = val
		case "break_rationale":
			ch.BreakRationale = val
		case "scenes":
			inScenes = true
		}
	}
	return ch
}

func stripFrontmatter(s string) string {
	if strings.HasPrefix(s, "---\n") {
		if idx := strings.Index(s[4:], "\n---"); idx != -1 {
			return s[4+idx+4:]
		}
	}
	return s
}
