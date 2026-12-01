// The daily index links only to runs recorded by the native scheduler.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
)

func refreshCareerLinks(home, project string, now time.Time) error {
	zone, err := time.LoadLocation("America/New_York")
	if err != nil {
		return err
	}
	local := now.In(zone)
	day := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, zone)
	dir := filepath.Join(home, "career-competency", "daily-runs")
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	history := filepath.Join(home, "sqlite", "codex.db")
	query := fmt.Sprintf("SELECT thread_id,automation_id FROM automation_runs WHERE source_cwd='%s' AND automation_id IN ('daily-data-engineering-competency-focus','4-30-pm-competency-reflection') AND created_at >= %d AND created_at < %d ORDER BY created_at,thread_id", strings.ReplaceAll(project, "'", "''"), day.UnixMilli(), day.AddDate(0, 0, 1).UnixMilli())
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	data, err := exec.CommandContext(ctx, "sqlite3", "-readonly", "-cmd", ".timeout 2500", "-json", history, query).Output()
	if err != nil {
		return fmt.Errorf("cannot read Codex scheduler history: %w", err)
	}
	var rows []struct {
		Thread string `json:"thread_id"`
		Job    string `json:"automation_id"`
	}
	if len(bytes.TrimSpace(data)) > 0 {
		if err = json.Unmarshal(data, &rows); err != nil {
			return err
		}
	}
	var body strings.Builder
	fmt.Fprintf(&body, "# Career runs for %s\n\n| Job | Native run chat |\n| --- | --- |\n", day.Format(time.DateOnly))
	for _, row := range rows {
		if _, err := uuid.Parse(row.Thread); err != nil {
			return fmt.Errorf("scheduler returned an invalid chat reference")
		}
		label := "Career challenge"
		if row.Job == "4-30-pm-competency-reflection" {
			label = "Career reflection"
		}
		fmt.Fprintf(&body, "| %s | [Open chat](codex://threads/%s) |\n", label, row.Thread)
	}
	if len(rows) == 0 {
		body.WriteString("| Daily career jobs | Awaiting native runs |\n")
	}
	f, err := os.CreateTemp(dir, ".links-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.WriteString(body.String()); err != nil {
		_ = f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), filepath.Join(dir, day.Format(time.DateOnly)+".md"))
}
