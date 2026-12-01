package dagmetrics

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

func TestDailyWindowDSTHasNoOverlap(t *testing.T) {
	for _, tc := range []struct {
		date  string
		hours float64
	}{{"2026-03-08", 23}, {"2026-11-01", 25}, {"2026-12-01", 24}} {
		start, end, err := DailyWindow(tc.date)
		if err != nil {
			t.Fatal(err)
		}
		if end.Sub(start).Hours() != tc.hours {
			t.Fatalf("%s duration=%v", tc.date, end.Sub(start))
		}
		tomorrow := end.In(mustEastern(t)).AddDate(0, 0, 1).Format(time.DateOnly)
		next, _, err := DailyWindow(tomorrow)
		if err != nil || !next.Equal(end) {
			t.Fatal("daily boundaries overlap or leave a gap")
		}
	}
}
func mustEastern(t *testing.T) *time.Location {
	t.Helper()
	zone, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	return zone
}

func TestProcessorSnapshotExcludesSidecarsAndHistoricalTotals(t *testing.T) {
	data := []byte(`{"items":[{"metadata":{"name":"processor-pod","labels":{"component":"dag-processor","release":"airflow"}},"spec":{"containers":[{"name":"dag-processor"},{"name":"dag-sync"}]},"status":{"containerStatuses":[{"name":"dag-processor","restartCount":12,"lastState":{"terminated":{"startedAt":"2026-12-01T05:00:00Z","finishedAt":"2026-12-01T05:01:00Z","reason":"Error"}},"state":{"running":{"startedAt":"2026-12-01T05:01:10Z"}}},{"name":"dag-sync","restartCount":999}]}}]}`)
	snapshot, err := ParseSnapshot(data, "US-01", "2026-12-01", time.Date(2026, 12, 1, 16, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.CurrentPodRestarts == nil || *snapshot.CurrentPodRestarts != 12 || snapshot.RetainedWindowMinimum != 1 || len(snapshot.Containers) != 1 {
		t.Fatalf("wrong processor snapshot: %#v", snapshot)
	}
	store := Store{Path: filepath.Join(t.TempDir(), "metrics.sqlite3")}
	ctx := context.Background()
	if err := store.SaveSnapshot(ctx, snapshot); err != nil {
		t.Fatal(err)
	}
	rows, err := store.History(ctx, "US-01")
	if err != nil || len(rows) != 0 {
		t.Fatal("snapshot was added to historical daily totals")
	}
	loaded, err := store.ReadSnapshot(ctx, "US-01", "2026-12-01")
	if err != nil || loaded == nil || loaded.CurrentPodRestarts == nil || *loaded.CurrentPodRestarts != 12 {
		t.Fatalf("snapshot not retained: %#v %v", loaded, err)
	}
	empty, err := ParseSnapshot([]byte(`{"items":[]}`), "CA-02", "2026-12-01", time.Now())
	if err != nil || empty.CurrentPodRestarts != nil {
		t.Fatal("missing processor pods were counted as zero")
	}
	if other, err := ParseSnapshot([]byte(`{"items":[{"metadata":{"name":"other","labels":{"component":"scheduler"}}}]}`), "US-01", "2026-12-01", time.Now()); err != nil || other.CurrentPodRestarts != nil {
		t.Fatal("unverified pod identity accepted")
	}
}
