package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDailyRunLinksUseNativeProjectHistory(t *testing.T) {
	home := t.TempDir()
	dbDir := filepath.Join(home, "sqlite")
	if err := os.Mkdir(dbDir, 0700); err != nil {
		t.Fatal(err)
	}
	const chat = "11111111-1111-4111-8111-111111111111"
	const sql = "CREATE TABLE automation_runs(thread_id,automation_id,source_cwd,created_at); INSERT INTO automation_runs VALUES('" + chat + "','daily-data-engineering-competency-focus','/repo',1796140800000),('invalid','4-30-pm-competency-reflection','/other',1796140800000),('invalid','4-30-pm-competency-reflection','/repo',1700000000000);"
	if err := exec.Command("sqlite3", filepath.Join(dbDir, "codex.db"), sql).Run(); err != nil {
		t.Fatal(err)
	}
	now := time.UnixMilli(1796140800000)
	if err := refreshCareerLinks(home, "/repo", now); err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(filepath.Join(home, "career-competency", "daily-runs", "2026-12-01.md"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(body), "codex://threads/") != 1 || !strings.Contains(string(body), "codex://threads/"+chat) {
		t.Fatalf("unexpected links: %s", body)
	}
}
