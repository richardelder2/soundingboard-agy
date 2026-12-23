package workspace

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInitAndDoctor(t *testing.T) {
	root := t.TempDir()
	if err := Init(root); err != nil {
		t.Fatalf("Init failed: %v", err)
	}
	for _, rel := range []string{
		"canon.md",
		"threads.md",
		"preferences.md",
		".gitignore",
		"manuscript.json",
		"writers_room/inputs/README.md",
		"stages/01_onboarding/CONTEXT.md",
		"stages/04_diagnostics_edits/output/reports",
	} {
		if _, err := os.Stat(filepath.Join(root, rel)); err != nil {
			t.Errorf("expected %s to exist: %v", rel, err)
		}
	}
	if err := Doctor(root); err != nil {
		t.Fatalf("Doctor failed: %v", err)
	}
	if err := Canon(root, false); err != nil {
		t.Fatalf("Canon failed: %v", err)
	}
	if err := Threads(root); err != nil {
		t.Fatalf("Threads failed: %v", err)
	}
}

func TestGraduateHarvestAndMove(t *testing.T) {
	root := t.TempDir()
	if err := Init(root); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	draft := filepath.Join(root, "writers_room", "drafts", "draft1.md")
	content := "---\npov: Mara\n---\nMara walked into Thornwall Keep. She met Captain Veyra by the Obsidian Gate.\n"
	if err := os.WriteFile(draft, []byte(content), 0o644); err != nil {
		t.Fatalf("write draft: %v", err)
	}

	if err := Graduate(root, draft, true); err != nil {
		t.Fatalf("Graduate failed: %v", err)
	}

	if _, err := os.Stat(draft); !os.IsNotExist(err) {
		t.Errorf("expected draft to be removed with --move")
	}
	if _, err := os.Stat(filepath.Join(root, "manuscript", "scenes", "sc-0001.md")); err != nil {
		t.Errorf("expected sc-0001.md to exist: %v", err)
	}

	canonBytes, err := os.ReadFile(filepath.Join(root, "canon.md"))
	if err != nil {
		t.Fatalf("read canon.md: %v", err)
	}
	canonText := string(canonBytes)
	for _, expected := range []string{"Thornwall", "Veyra", "Obsidian", "[unverified sc-0001]"} {
		if !strings.Contains(canonText, expected) {
			t.Errorf("expected canon.md to contain %q", expected)
		}
	}

	// Second graduate with same nouns should not duplicate existing entries
	draft2 := filepath.Join(root, "writers_room", "drafts", "draft2.md")
	if err := os.WriteFile(draft2, []byte("Mara returned to Thornwall.\n"), 0o644); err != nil {
		t.Fatalf("write draft2: %v", err)
	}
	if err := Graduate(root, draft2, false); err != nil {
		t.Fatalf("Graduate 2 failed: %v", err)
	}
	canonBytes2, _ := os.ReadFile(filepath.Join(root, "canon.md"))
	if strings.Contains(string(canonBytes2), "[unverified sc-0002]") {
		t.Errorf("expected duplicate nouns to be skipped for sc-0002")
	}
}
