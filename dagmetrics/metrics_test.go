package dagmetrics

import (
	"context"
	"os/exec"
	"path/filepath"
	"testing"
)

func number(v int64) *int64 { return &v }
func observation() Record {
	return Record{Date: "2026-12-01", Region: "US-01", WindowStart: "2026-11-30T14:00:00Z", WindowEnd: "2026-12-01T14:00:00Z", RestartGap: "Historical source unavailable", ErrorGap: "Historical source unavailable"}
}

func TestSaveIdempotentAndPreservesKnownEvidence(t *testing.T) {
	if _, err := exec.LookPath("sqlite3"); err != nil {
		t.Skip("sqlite3 is required")
	}
	ctx := context.Background()
	s := Store{Path: filepath.Join(t.TempDir(), "daily.sqlite3")}
	unknown := observation()
	for range 2 {
		if err := s.Save(ctx, unknown); err != nil {
			t.Fatal(err)
		}
	}
	r := unknown
	r.Restarts = number(0)
	r.RestartEvidence = "Reviewed historical processor counter, complete window"
	r.RestartGap = ""
	if err := s.Save(ctx, r); err != nil {
		t.Fatal(err)
	}
	r = unknown
	r.ProcessingErrors = number(3)
	r.ErrorEvidence = "Reviewed error counter, complete window"
	r.ErrorGap = ""
	if err := s.Save(ctx, r); err != nil {
		t.Fatal(err)
	}
	if err := s.Save(ctx, unknown); err != nil {
		t.Fatal(err)
	}
	rows, err := s.History(ctx, "US-01")
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].Restarts == nil || *rows[0].Restarts != 0 || rows[0].ProcessingErrors == nil || *rows[0].ProcessingErrors != 3 {
		t.Fatalf("known values changed or duplicated: %#v", rows)
	}
	if rows[0].RestartGap != "" || rows[0].ErrorGap != "" || rows[0].RestartEvidence == "" || rows[0].ErrorEvidence == "" {
		t.Fatal("known evidence changed")
	}
	r = rows[0]
	r.ProcessingErrors = number(2)
	if err := s.Save(ctx, r); err != nil {
		t.Fatal(err)
	}
	second := unknown
	second.Date = "2026-12-02"
	second.WindowStart = "2026-12-01T14:00:00Z"
	second.WindowEnd = "2026-12-02T14:00:00Z"
	if err := s.Save(ctx, second); err != nil {
		t.Fatal(err)
	}
	ca := unknown
	ca.Region = "CA-02"
	if err := s.Save(ctx, ca); err != nil {
		t.Fatal(err)
	}
	rows, err = s.History(ctx, "US-01")
	if err != nil {
		t.Fatal(err)
	}
	total := Totals("US-01", rows)
	if total.Days != 2 || total.Restarts == nil || *total.Restarts != 0 || total.ProcessingErrors == nil || *total.ProcessingErrors != 2 || total.UnknownRestartDays != 1 || total.UnknownErrorDays != 1 {
		t.Fatalf("bad running totals: %#v", total)
	}
}

func TestRecordValidation(t *testing.T) {
	for _, change := range []func(*Record){
		func(r *Record) { r.Date = "bad" }, func(r *Record) { r.Region = "EU" },
		func(r *Record) { r.WindowEnd = "2026-12-02T14:00:00Z" }, func(r *Record) { r.WindowStart = "2026-12-01T05:00:00" },
		func(r *Record) { r.Restarts = number(-1) }, func(r *Record) { r.Restarts = number(0) },
		func(r *Record) { r.ErrorGap = "" }, func(r *Record) { r.RestartEvidence = "unproven" },
	} {
		r := observation()
		change(&r)
		if r.Validate() == nil {
			t.Fatalf("invalid record accepted: %#v", r)
		}
	}
}

func TestHealthCollectorDoesNotRelabelBroadRestartCount(t *testing.T) {
	data := []byte(`{"region":"US-01","restart_window_start":"2026-11-30T14:00:00Z","restart_window_end":"2026-12-01T14:00:00Z","observed_at":"2026-12-02T05:03:00Z","restart_count":12,"cumulative_restart_count":45,"active_dag_count":200}`)
	r, err := FromClusterHealth(data, "2026-12-01")
	if err != nil {
		t.Fatal(err)
	}
	if r.Restarts != nil || r.ProcessingErrors != nil || r.RestartGap == "" || r.ErrorGap == "" {
		t.Fatal("health evidence was promoted to unproven counts")
	}
	for _, data := range []string{`{}`, `null`, `[]`, `{"region":"US-01","observed_at":"bad"}`} {
		if _, err := FromClusterHealth([]byte(data), "2026-12-01"); err == nil {
			t.Fatal("invalid health evidence accepted")
		}
	}
}
