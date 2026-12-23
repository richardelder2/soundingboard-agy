package compile

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCompileChaptersAndFallback(t *testing.T) {
	root := t.TempDir()
	scenesDir := filepath.Join(root, "manuscript", "scenes")
	chaptersDir := filepath.Join(root, "manuscript", "chapters")
	if err := os.MkdirAll(scenesDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(chaptersDir, 0o755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(scenesDir, "sc-0001.md"), []byte("---\nid: sc-0001\n---\nFirst scene prose.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(scenesDir, "sc-0002.md"), []byte("---\nid: sc-0002\n---\nSecond scene prose.\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Fallback when no chapters exist
	outFallback := filepath.Join(root, "fallback.html")
	if err := HTML(root, outFallback); err != nil {
		t.Fatalf("fallback compile failed: %v", err)
	}
	fbData, _ := os.ReadFile(outFallback)
	if !strings.Contains(string(fbData), "First scene prose.") || !strings.Contains(string(fbData), "sc-0001") {
		t.Errorf("fallback HTML missing scene content")
	}

	// Chapter playlist mode
	ch1 := "---\nid: ch-01\nnumber: 1\ntitle: The Iron Gate\nscenes:\n  - sc-0001\n  - sc-0002\nbreak_rationale: Cut right as the gate seals.\n---\n"
	if err := os.WriteFile(filepath.Join(chaptersDir, "ch-01.md"), []byte(ch1), 0o644); err != nil {
		t.Fatal(err)
	}

	outChapters := filepath.Join(root, "chapters.html")
	if err := HTML(root, outChapters); err != nil {
		t.Fatalf("chapter compile failed: %v", err)
	}
	chData, _ := os.ReadFile(outChapters)
	htmlStr := string(chData)
	for _, want := range []string{"Chapter 1: The Iron Gate", "First scene prose.", "Second scene prose.", "Cut right as the gate seals.", "scene-break"} {
		if !strings.Contains(htmlStr, want) {
			t.Errorf("chapter HTML missing %q", want)
		}
	}
}
