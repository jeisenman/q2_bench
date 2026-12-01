package main

import (
	"bytes"
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jeisenman/q2_bench/dagmetrics"
)

func TestCollectAndShowCLI(t *testing.T) {
	db := filepath.Join(t.TempDir(), "metrics.sqlite3")
	health := `{"region":"CA-02","restart_window_start":"2026-11-30T14:00:00Z","restart_window_end":"2026-12-01T14:00:00Z","observed_at":"2026-12-02T05:01:00Z","restart_count":0}`
	var output bytes.Buffer
	for range 2 {
		if err := execute(context.Background(), []string{"collect-health", "--db", db, "--date", "2026-12-01"}, strings.NewReader(health), &output); err != nil {
			t.Fatal(err)
		}
		output.Reset()
	}
	if err := execute(context.Background(), []string{"show", "--db", db, "--region", "CA-02"}, nil, &output); err != nil {
		t.Fatal(err)
	}
	var result struct {
		Records []dagmetrics.Record `json:"records"`
		Totals  dagmetrics.Summary  `json:"totals"`
	}
	if err := json.Unmarshal(output.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if len(result.Records) != 1 || result.Records[0].Restarts != nil || result.Totals.UnknownRestartDays != 1 {
		t.Fatal("CLI relabeled unknown as zero or duplicated a day")
	}
}

func TestCLIRejectsInvalidInputs(t *testing.T) {
	for _, args := range [][]string{nil, {"unknown"}, {"show", "--region", "EU"}, {"record"}, {"collect-health", "--date", "2026-12-01"}} {
		if err := execute(context.Background(), args, strings.NewReader(`{}`), &bytes.Buffer{}); err == nil {
			t.Fatalf("invalid request accepted: %v", args)
		}
	}
}
