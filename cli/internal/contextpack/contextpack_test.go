package contextpack

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/richardelder2/soundingboard-agy/cli/internal/workspace"
)

func TestParseArgsSplitsModeAndTarget(t *testing.T) {
	mode, target := ParseArgs([]string{"blind-reader", "sc-0001"})
	if mode != "blind-reader" || target != "sc-0001" {
		t.Fatalf("got mode=%q target=%q", mode, target)
	}

	mode, target = ParseArgs([]string{"dna", "Mara", "Vance"})
	if mode != "dna" || target != "Mara Vance" {
		t.Fatalf("got mode=%q target=%q", mode, target)
	}

	mode, target = ParseArgs([]string{"sc-0002"})
	if mode != "general" || target != "sc-0002" {
		t.Fatalf("got mode=%q target=%q", mode, target)
	}
}

func TestFormatMatchesSceneAndRespectsImmunityShield(t *testing.T) {
	dir := t.TempDir()
	if err := workspace.Init(dir); err != nil {
		t.Fatalf("Init: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "manuscript", "scenes", "sc-0001.md"), []byte("Mara stood by the lighthouse."), 0o644); err != nil {
		t.Fatalf("write scene: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "writers_room", "drafts", "secret.md"), []byte("Mara secret draft."), 0o644); err != nil {
		t.Fatalf("write draft: %v", err)
	}
	if err := workspace.Reindex(dir); err != nil {
		t.Fatalf("Reindex: %v", err)
	}

	// Matches by filename when mode verb is present
	pkt, err := Format(dir, "blind-reader", "sc-0001")
	if err != nil {
		t.Fatalf("Format: %v", err)
	}
	if !strings.Contains(pkt, "mode: blind-reader, target: sc-0001") {
		t.Fatalf("missing header: %s", pkt)
	}
	if !strings.Contains(pkt, "Mara stood by the lighthouse.") {
		t.Fatalf("expected sc-0001 content in packet: %s", pkt)
	}

	// Matches by content in manuscript/scenes/ while ignoring writers_room/drafts/
	pkt2, err := Format(dir, "dna", "Mara")
	if err != nil {
		t.Fatalf("Format dna: %v", err)
	}
	if !strings.Contains(pkt2, "sc-0001.md") {
		t.Fatalf("expected content match on sc-0001: %s", pkt2)
	}
	if strings.Contains(pkt2, "secret draft") {
		t.Fatalf("writers_room/drafts/ leaked into context packet!")
	}

	// Explicitly naming a writers_room file loads it
	pkt3, err := Format(dir, "debrief", "writers_room/drafts/secret.md")
	if err != nil {
		t.Fatalf("Format explicit: %v", err)
	}
	if !strings.Contains(pkt3, "Mara secret draft.") {
		t.Fatalf("expected explicitly named draft in packet: %s", pkt3)
	}
}
