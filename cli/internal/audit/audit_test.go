package audit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAuditSkipsWritersRoomAndWritesReport(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "writers_room", "drafts"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "manuscript", "scenes"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "stages", "04_diagnostics_edits"), 0o755); err != nil {
		t.Fatal(err)
	}

	// writers_room draft with slop should be ignored when running workspace audit
	if err := os.WriteFile(filepath.Join(root, "writers_room", "drafts", "raw.md"), []byte("A tapestry of delve."), 0o644); err != nil {
		t.Fatal(err)
	}

	sceneText := "---\nid: sc-0001\n---\nShe saw the tapestry—and felt a palpable symphony—while her heart hammered—all at once.\n"
	if err := os.WriteFile(filepath.Join(root, "manuscript", "scenes", "sc-0001.md"), []byte(sceneText), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := Run(root, ""); err != nil {
		t.Fatalf("Audit Run failed: %v", err)
	}

	reportPath := filepath.Join(root, "stages", "04_diagnostics_edits", "output", "reports", "audit_latest.md")
	data, err := os.ReadFile(reportPath)
	if err != nil {
		t.Fatalf("expected audit_latest.md at %s: %v", reportPath, err)
	}
	report := string(data)
	if !strings.Contains(report, "sc-0001.md") || !strings.Contains(report, "AI-tell") {
		t.Errorf("unexpected report content:\n%s", report)
	}
	if strings.Contains(report, "raw.md") {
		t.Errorf("report should not include writers_room/drafts/raw.md")
	}
}
