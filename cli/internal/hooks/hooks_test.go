package hooks

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/richardelder2/soundingboard-agy/cli/internal/workspace"
)

func TestSessionStartDormantOutsideWorkspace(t *testing.T) {
	dir := t.TempDir()
	in := strings.NewReader(`{"cwd":"` + filepath.ToSlash(dir) + `","hookEventName":"SessionStart"}`)
	var out bytes.Buffer
	if err := SessionStart(in, &out); err != nil {
		t.Fatalf("SessionStart error: %v", err)
	}
	if strings.TrimSpace(out.String()) != "{}" {
		t.Fatalf("expected {}, got %q", out.String())
	}
}

func TestSessionStartActiveWorkspace(t *testing.T) {
	dir := t.TempDir()
	if err := workspace.Init(dir); err != nil {
		t.Fatalf("Init error: %v", err)
	}
	scene := filepath.Join(dir, "manuscript", "scenes", "sc-0001.md")
	if err := os.WriteFile(scene, []byte("Mara walked to the pier.\n"), 0o644); err != nil {
		t.Fatalf("write scene: %v", err)
	}
	if err := workspace.Reindex(dir); err != nil {
		t.Fatalf("reindex: %v", err)
	}

	in := strings.NewReader(`{"cwd":"` + filepath.ToSlash(dir) + `","hookEventName":"SessionStart"}`)
	var out bytes.Buffer
	if err := SessionStart(in, &out); err != nil {
		t.Fatalf("SessionStart error: %v", err)
	}
	var resp map[string]any
	if err := json.Unmarshal(out.Bytes(), &resp); err != nil {
		t.Fatalf("invalid JSON %q: %v", out.String(), err)
	}
	steps, ok := resp["injectSteps"].([]any)
	if !ok || len(steps) != 1 {
		t.Fatalf("expected 1 injectStep, got %v", resp)
	}
	if !strings.Contains(out.String(), "1 scenes") {
		t.Fatalf("expected scene count in output, got %s", out.String())
	}
}

func TestPreToolUseGuards(t *testing.T) {
	dir := t.TempDir()
	if err := workspace.Init(dir); err != nil {
		t.Fatalf("Init error: %v", err)
	}

	cases := []struct {
		name     string
		relPath  string
		expected string
	}{
		{"blocks writers_room/inputs", "writers_room/inputs/raw.md", "deny"},
		{"allows writers_room/drafts", "writers_room/drafts/draft.md", "allow"},
		{"asks for manuscript/scenes in solo mode", "manuscript/scenes/sc-0001.md", "force_ask"},
		{"allows notes", "writers_room/notes/idea.md", "allow"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			target := filepath.ToSlash(filepath.Join(dir, tc.relPath))
			payload := `{"cwd":"` + filepath.ToSlash(dir) + `","toolCall":{"name":"write_file","args":{"Path":"` + target + `"}}}`
			var out bytes.Buffer
			if err := PreToolUse(strings.NewReader(payload), &out); err != nil {
				t.Fatalf("PreToolUse error: %v", err)
			}
			var resp map[string]any
			if err := json.Unmarshal(out.Bytes(), &resp); err != nil {
				t.Fatalf("invalid JSON %q: %v", out.String(), err)
			}
			if resp["decision"] != tc.expected {
				t.Fatalf("expected decision %q, got %q (%s)", tc.expected, resp["decision"], out.String())
			}
		})
	}
}

func TestPreToolUseAllowsHybridModeSceneEdit(t *testing.T) {
	dir := t.TempDir()
	if err := workspace.Init(dir); err != nil {
		t.Fatalf("Init error: %v", err)
	}
	prefs := filepath.Join(dir, "preferences.md")
	data, err := os.ReadFile(prefs)
	if err != nil {
		t.Fatalf("read prefs: %v", err)
	}
	updated := strings.Replace(string(data), `working_mode: "solo"`, `working_mode: "hybrid"`, 1)
	if err := os.WriteFile(prefs, []byte(updated), 0o644); err != nil {
		t.Fatalf("write prefs: %v", err)
	}

	target := filepath.ToSlash(filepath.Join(dir, "manuscript", "scenes", "sc-0001.md"))
	payload := `{"cwd":"` + filepath.ToSlash(dir) + `","toolCall":{"name":"edit_file","args":{"Path":"` + target + `"}}}`
	var out bytes.Buffer
	if err := PreToolUse(strings.NewReader(payload), &out); err != nil {
		t.Fatalf("PreToolUse error: %v", err)
	}
	var resp map[string]any
	if err := json.Unmarshal(out.Bytes(), &resp); err != nil {
		t.Fatalf("invalid JSON %q: %v", out.String(), err)
	}
	if resp["decision"] != "allow" {
		t.Fatalf("expected allow in hybrid mode, got %v", resp)
	}
}

func TestPostToolUseReindexesSceneSilently(t *testing.T) {
	dir := t.TempDir()
	if err := workspace.Init(dir); err != nil {
		t.Fatalf("Init error: %v", err)
	}
	scene := filepath.Join(dir, "manuscript", "scenes", "sc-0001.md")
	if err := os.WriteFile(scene, []byte("One two three four five.\n"), 0o644); err != nil {
		t.Fatalf("write scene: %v", err)
	}

	payload := `{"cwd":"` + filepath.ToSlash(dir) + `","toolCall":{"name":"write_file","args":{"Path":"` + filepath.ToSlash(scene) + `"}}}`
	var out bytes.Buffer
	if err := PostToolUse(strings.NewReader(payload), &out); err != nil {
		t.Fatalf("PostToolUse error: %v", err)
	}
	if strings.TrimSpace(out.String()) != "{}" {
		t.Fatalf("expected {}, got %q", out.String())
	}

	data, err := os.ReadFile(filepath.Join(dir, "manuscript.json"))
	if err != nil {
		t.Fatalf("read manifest: %v", err)
	}
	var m workspace.Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatalf("unmarshal manifest: %v", err)
	}
	if len(m.Scenes) != 1 || m.Scenes[0].Words != 5 {
		t.Fatalf("expected 1 scene with 5 words after PostToolUse reindex, got %+v", m.Scenes)
	}
}
