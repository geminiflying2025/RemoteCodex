package codex

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestListCodexWorkDirsGroupsAndSorts(t *testing.T) {
	codexHome := t.TempDir()
	sessionsDir := filepath.Join(codexHome, "sessions", "2026", "06", "20")
	if err := os.MkdirAll(sessionsDir, 0o755); err != nil {
		t.Fatalf("mkdir sessions: %v", err)
	}

	dirA := filepath.Join(t.TempDir(), "project-a")
	dirB := filepath.Join(t.TempDir(), "project-b")
	for _, dir := range []string{dirA, dirB} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatalf("mkdir work dir: %v", err)
		}
	}

	oldTime := time.Date(2026, 6, 19, 10, 0, 0, 0, time.UTC)
	newTime := time.Date(2026, 6, 20, 11, 0, 0, 0, time.UTC)
	writeCodexSessionFile(t, filepath.Join(sessionsDir, "a-1.jsonl"), "session-a-1", dirA, oldTime)
	writeCodexSessionFile(t, filepath.Join(sessionsDir, "a-2.jsonl"), "session-a-2", dirA, newTime)
	writeCodexSessionFile(t, filepath.Join(sessionsDir, "b-1.jsonl"), "session-b-1", dirB, oldTime.Add(time.Hour))

	dirs, err := listCodexWorkDirs(codexHome)
	if err != nil {
		t.Fatalf("listCodexWorkDirs error: %v", err)
	}

	if len(dirs) != 2 {
		t.Fatalf("dirs = %d, want 2: %#v", len(dirs), dirs)
	}
	if dirs[0].Path != dirA {
		t.Fatalf("first dir = %q, want %q", dirs[0].Path, dirA)
	}
	if dirs[0].SessionCount != 2 {
		t.Fatalf("dirA session count = %d, want 2", dirs[0].SessionCount)
	}
	if !dirs[0].ModifiedAt.Equal(newTime) {
		t.Fatalf("dirA modified = %v, want %v", dirs[0].ModifiedAt, newTime)
	}
	if dirs[1].Path != dirB {
		t.Fatalf("second dir = %q, want %q", dirs[1].Path, dirB)
	}
}

func writeCodexSessionFile(t *testing.T, path, id, cwd string, modTime time.Time) {
	t.Helper()
	content := fmt.Sprintf("{\"type\":\"session_meta\",\"payload\":{\"id\":%q,\"cwd\":%q}}\n", id, cwd)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write session: %v", err)
	}
	if err := os.Chtimes(path, modTime, modTime); err != nil {
		t.Fatalf("chtimes session: %v", err)
	}
}
