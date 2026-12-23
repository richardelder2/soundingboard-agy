package hooks

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/richardelder2/soundingboard-agy/cli/internal/workspace"
)

// ToolCall represents the tool invocation metadata passed by Antigravity hooks.
type ToolCall struct {
	ID   string         `json:"id"`
	Name string         `json:"name"`
	Args map[string]any `json:"args"`
}

// Payload represents the camelCase JSON payload sent on stdin to lifecycle hooks.
type Payload struct {
	ConversationID string    `json:"conversationId"`
	WorkspacePaths []string  `json:"workspacePaths"`
	CWD            string    `json:"cwd"`
	HookEventName  string    `json:"hookEventName"`
	ToolCall       *ToolCall `json:"toolCall,omitempty"`
	Error          string    `json:"error,omitempty"`
}

// SessionStart handles the SessionStart lifecycle event.
// Stays completely dormant outside Soundingboard workspaces.
func SessionStart(in io.Reader, out io.Writer) error {
	p, ok := readPayload(in)
	if !ok {
		return writeJSON(out, map[string]any{})
	}
	root := findWorkspace(p)
	if root == "" {
		return writeJSON(out, map[string]any{})
	}

	scenes, words := readManuscriptStats(root)
	unverified := countUnverifiedCanon(root)
	mode := readWorkingMode(root)

	sysMsg := fmt.Sprintf(
		"[Soundingboard workspace active] %d scenes, %d words, mode=%s, %d unverified canon notes. "+
			"Speak in plain writer English, hide internal plumbing names unless asked, and follow the earned ceremony tiers.",
		scenes, words, mode, unverified,
	)
	var userMsg string
	if scenes == 0 {
		userMsg = fmt.Sprintf("**Soundingboard ready:** Fresh workspace (%s mode). Drop rough notes in your draft folder anytime, or tell me where you want to start.", mode)
	} else {
		userMsg = fmt.Sprintf("**Soundingboard ready:** %d scenes, %d words (%s mode). What are we working on today?", scenes, words, mode)
	}

	resp := map[string]any{
		"injectSteps": []map[string]any{
			{
				"systemMessage": map[string]any{
					"systemMessage": sysMsg,
					"metadata": map[string]any{
						"user_markdown": userMsg,
					},
				},
			},
		},
	}
	return writeJSON(out, resp)
}

// PreToolUse enforces the immutable writers_room/inputs/ vault and Solo Mode red-pen protection.
func PreToolUse(in io.Reader, out io.Writer) error {
	p, ok := readPayload(in)
	if !ok {
		return writeJSON(out, map[string]any{"decision": "allow"})
	}
	target := extractTargetPath(p)
	if target == "" {
		return writeJSON(out, map[string]any{"decision": "allow"})
	}

	root := findWorkspaceForPath(p, target)
	if root == "" {
		return writeJSON(out, map[string]any{"decision": "allow"})
	}

	rel := relSlashPath(root, target)
	if rel == "" {
		return writeJSON(out, map[string]any{"decision": "allow"})
	}

	// Immutable original-drafts vault: never allow agent writes/edits inside writers_room/inputs/
	if strings.HasPrefix(rel, "writers_room/inputs/") || rel == "writers_room/inputs" {
		return writeJSON(out, map[string]any{
			"decision": "deny",
			"reason":   "writers_room/inputs/ is your protected original-drafts vault. Copy the file into writers_room/drafts/ before editing.",
		})
	}

	// Solo Mode red-pen guarantee: always ask before modifying canonical scenes in manuscript/scenes/
	if strings.HasPrefix(rel, "manuscript/scenes/") && readWorkingMode(root) == "solo" {
		return writeJSON(out, map[string]any{
			"decision": "force_ask",
			"reason":   "You are in Solo Mode, so Soundingboard asks before editing a scene in your manuscript. Approve to apply this edit, or decline to keep notes in chat.",
		})
	}

	return writeJSON(out, map[string]any{"decision": "allow"})
}

// PostToolUse silently keeps manuscript.json in sync when scenes change.
// Always outputs {} so tool results are never overwritten.
func PostToolUse(in io.Reader, out io.Writer) error {
	p, ok := readPayload(in)
	if ok && p.Error == "" {
		target := extractTargetPath(p)
		if target != "" {
			root := findWorkspaceForPath(p, target)
			if root != "" {
				rel := relSlashPath(root, target)
				if strings.HasPrefix(rel, "manuscript/scenes/") {
					_ = workspace.Reindex(root)
				}
			}
		}
	}
	return writeJSON(out, map[string]any{})
}

func readPayload(in io.Reader) (Payload, bool) {
	data, err := io.ReadAll(io.LimitReader(in, 1<<20))
	if err != nil || len(strings.TrimSpace(string(data))) == 0 {
		return Payload{}, false
	}
	var p Payload
	if err := json.Unmarshal(data, &p); err != nil {
		return Payload{}, false
	}
	return p, true
}

func writeJSON(out io.Writer, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "%s\n", data)
	return err
}

func isSoundingboardWorkspace(dir string) bool {
	if dir == "" {
		return false
	}
	if fileExists(filepath.Join(dir, "preferences.md")) || fileExists(filepath.Join(dir, "manuscript.json")) {
		return true
	}
	return dirExists(filepath.Join(dir, "manuscript")) && dirExists(filepath.Join(dir, "writers_room"))
}

func findWorkspace(p Payload) string {
	if isSoundingboardWorkspace(p.CWD) {
		return p.CWD
	}
	for _, ws := range p.WorkspacePaths {
		if isSoundingboardWorkspace(ws) {
			return ws
		}
	}
	return ""
}

func findWorkspaceForPath(p Payload, target string) string {
	if root := findWorkspace(p); root != "" && relSlashPath(root, target) != "" {
		return root
	}
	// Fall back to walking up from the target file if CWD/workspacePaths didn't match.
	dir := filepath.Dir(target)
	for i := 0; i < 8; i++ {
		if isSoundingboardWorkspace(dir) {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return ""
}

func extractTargetPath(p Payload) string {
	if p.ToolCall == nil || p.ToolCall.Args == nil {
		return ""
	}
	for _, key := range []string{"Path", "path", "TargetFile"} {
		if v, ok := p.ToolCall.Args[key].(string); ok && strings.TrimSpace(v) != "" {
			if !filepath.IsAbs(v) && p.CWD != "" {
				return filepath.Join(p.CWD, v)
			}
			return v
		}
	}
	return ""
}

func relSlashPath(root, target string) string {
	absRoot, err1 := filepath.Abs(root)
	absTarget, err2 := filepath.Abs(target)
	if err1 != nil || err2 != nil {
		return ""
	}
	rel, err := filepath.Rel(absRoot, absTarget)
	if err != nil {
		return ""
	}
	rel = filepath.ToSlash(filepath.Clean(rel))
	if rel == ".." || strings.HasPrefix(rel, "../") {
		return ""
	}
	return strings.ToLower(rel)
}

func readManuscriptStats(root string) (scenes int, words int) {
	data, err := os.ReadFile(filepath.Join(root, "manuscript.json"))
	if err != nil {
		return 0, 0
	}
	var m workspace.Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return 0, 0
	}
	scenes = len(m.Scenes)
	for _, s := range m.Scenes {
		words += s.Words
	}
	return scenes, words
}

func countUnverifiedCanon(root string) int {
	data, err := os.ReadFile(filepath.Join(root, "canon.md"))
	if err != nil {
		return 0
	}
	count := 0
	for _, line := range strings.Split(string(data), "\n") {
		if strings.Contains(line, "[unverified") && !strings.Contains(line, "[unverified sc-NNNN]") {
			count++
		}
	}
	return count
}

func readWorkingMode(root string) string {
	data, err := os.ReadFile(filepath.Join(root, "preferences.md"))
	if err != nil {
		return "solo"
	}
	for _, line := range strings.Split(string(data), "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "working_mode:") {
			val := strings.TrimSpace(strings.TrimPrefix(trimmed, "working_mode:"))
			if idx := strings.Index(val, "#"); idx != -1 {
				val = strings.TrimSpace(val[:idx])
			}
			val = strings.Trim(val, `"'`)
			val = strings.ToLower(val)
			if val == "solo" || val == "hybrid" || val == "generative" {
				return val
			}
		}
	}
	return "solo"
}

func fileExists(p string) bool {
	info, err := os.Stat(p)
	return err == nil && !info.IsDir()
}

func dirExists(p string) bool {
	info, err := os.Stat(p)
	return err == nil && info.IsDir()
}
