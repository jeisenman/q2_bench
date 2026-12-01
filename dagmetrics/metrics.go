// Package dagmetrics retains daily DAG processor observations without treating gaps as zero.
package dagmetrics

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	_ "time/tzdata"
)

// Record is one regional operational day's separate metric observations.
type Record struct {
	Date             string `json:"date"`
	Region           string `json:"region"`
	WindowStart      string `json:"window_start"`
	WindowEnd        string `json:"window_end"`
	Restarts         *int64 `json:"window_restarts"`
	ProcessingErrors *int64 `json:"dag_processing_errors"`
	RestartEvidence  string `json:"restart_evidence"`
	ErrorEvidence    string `json:"error_evidence"`
	RestartGap       string `json:"restart_gap"`
	ErrorGap         string `json:"error_gap"`
}

// Summary keeps observed totals and missing-day coverage separate.
type Summary struct {
	Region             string `json:"region"`
	Days               int64  `json:"recorded_days"`
	Restarts           *int64 `json:"observed_restart_total"`
	ProcessingErrors   *int64 `json:"observed_processing_error_total"`
	UnknownRestartDays int64  `json:"unknown_restart_days"`
	UnknownErrorDays   int64  `json:"unknown_processing_error_days"`
}

// DailyWindow returns adjacent 09:00 Eastern boundaries for a scheduled report date.
// Local calendar arithmetic keeps DST transitions nonoverlapping at 23 or 25 hours.
func DailyWindow(date string) (time.Time, time.Time, error) {
	day, err := time.Parse(time.DateOnly, date)
	if err != nil {
		return time.Time{}, time.Time{}, errors.New("date must be YYYY-MM-DD")
	}
	zone, err := time.LoadLocation("America/New_York")
	if err != nil {
		return time.Time{}, time.Time{}, errors.New("America/New_York timezone is unavailable")
	}
	end := time.Date(day.Year(), day.Month(), day.Day(), 9, 0, 0, 0, zone)
	return end.AddDate(0, 0, -1).UTC(), end.UTC(), nil
}

// Validate checks the scheduled past-day window and evidence requirements.
func (r Record) Validate() error {
	expectedStart, expectedEnd, err := DailyWindow(r.Date)
	if err != nil {
		return errors.New("date must be YYYY-MM-DD")
	}
	if r.Region != "US-01" && r.Region != "CA-02" {
		return errors.New("region must be US-01 or CA-02")
	}
	start, err := time.Parse(time.RFC3339, r.WindowStart)
	if err != nil {
		return errors.New("window_start must include an RFC3339 timezone")
	}
	end, err := time.Parse(time.RFC3339, r.WindowEnd)
	if err != nil {
		return errors.New("window_end must include an RFC3339 timezone")
	}
	if !start.Equal(expectedStart) || !end.Equal(expectedEnd) {
		return errors.New("window must end on the report date at 09:00 America/New_York and start at 09:00 on the previous local date")
	}
	for _, m := range []struct {
		name          string
		value         *int64
		evidence, gap string
	}{{"restarts", r.Restarts, r.RestartEvidence, r.RestartGap}, {"processing errors", r.ProcessingErrors, r.ErrorEvidence, r.ErrorGap}} {
		if m.value != nil && (*m.value < 0 || *m.value > 1_000_000_000) {
			return fmt.Errorf("%s must be between zero and one billion", m.name)
		}
		if m.value != nil && (!validNote(m.evidence) || m.gap != "") {
			return fmt.Errorf("known %s require an evidence reference and no evidence-gap note", m.name)
		}
		if m.value == nil && (!validNote(m.gap) || m.evidence != "") {
			return fmt.Errorf("unknown %s require an evidence-gap note and no evidence reference", m.name)
		}
	}
	return nil
}

func validNote(value string) bool {
	return strings.TrimSpace(value) == value && len(value) > 0 && len(value) <= 500 && !strings.ContainsAny(value, "\r\n\t\x00")
}

// FromClusterHealth collects only what the current health contract can prove.
// Current pod termination snapshots cannot prove full-window processor counts.
func FromClusterHealth(data []byte, date string) (Record, error) {
	var health struct {
		Region   string `json:"region"`
		Start    string `json:"restart_window_start"`
		End      string `json:"restart_window_end"`
		Observed string `json:"observed_at"`
	}
	if err := json.Unmarshal(data, &health); err != nil {
		return Record{}, errors.New("health evidence must be a JSON object")
	}
	if _, err := time.Parse(time.RFC3339, health.Observed); err != nil {
		return Record{}, errors.New("health evidence needs a valid observed_at timestamp")
	}
	record := Record{Date: date, Region: health.Region, WindowStart: health.Start, WindowEnd: health.End,
		RestartGap: "Missing complete historical DAG-processor restart counter; current pod last-termination snapshots are insufficient.",
		ErrorGap:   "Missing verified historical DAG-processing error source and full-window coverage."}
	return record, record.Validate()
}
