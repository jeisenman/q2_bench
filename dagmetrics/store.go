package dagmetrics

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const schema = `CREATE TABLE IF NOT EXISTS dag_processor_daily (
 date TEXT NOT NULL, region TEXT NOT NULL CHECK(region IN ('US-01','CA-02')),
 window_start TEXT NOT NULL, window_end TEXT NOT NULL,
 window_restarts INTEGER CHECK(window_restarts>=0), dag_processing_errors INTEGER CHECK(dag_processing_errors>=0),
 restart_evidence TEXT NOT NULL, error_evidence TEXT NOT NULL, restart_gap TEXT NOT NULL, error_gap TEXT NOT NULL,
 PRIMARY KEY(date,region)
) WITHOUT ROWID;`

// Store addresses one local SQLite database owned by this collector.
type Store struct{ Path string }

func (s Store) run(ctx context.Context, query string, write bool) ([]byte, error) {
	if strings.TrimSpace(s.Path) == "" {
		return nil, errors.New("metrics database path is required")
	}
	path, err := filepath.Abs(s.Path)
	if err != nil {
		return nil, errors.New("metrics database path is invalid")
	}
	if write {
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			return nil, errors.New("cannot create the metrics database directory")
		}
		f, err := os.OpenFile(path, os.O_CREATE|os.O_RDONLY, 0600)
		if err != nil {
			return nil, errors.New("cannot open the metrics database")
		}
		if err := f.Close(); err != nil {
			return nil, err
		}
	} else if _, err := os.Stat(path); err != nil {
		return nil, errors.New("metrics database does not exist; collect a daily observation first")
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	args := []string{"-batch", "-bail", "-init", os.DevNull, "-json", "-cmd", ".timeout 2000"}
	if !write {
		args = append(args, "-readonly")
	}
	args = append(args, path)
	cmd := exec.CommandContext(ctx, "sqlite3", args...)
	cmd.Stdin = strings.NewReader(query)
	cmd.Stderr = io.Discard
	out, err := cmd.Output()
	if err != nil {
		return nil, errors.New("metrics SQLite operation failed; check sqlite3 availability and database access")
	}
	return out, nil
}

func textSQL(v string) string { return "CAST(X'" + hex.EncodeToString([]byte(v)) + "' AS TEXT)" }
func countSQL(v *int64) string {
	if v == nil {
		return "NULL"
	}
	return fmt.Sprint(*v)
}

// Save upserts one day. A missing observation never replaces known evidence.
// New verified values replace earlier values, so corrections do not double count.
func (s Store) Save(ctx context.Context, r Record) error {
	if err := r.Validate(); err != nil {
		return err
	}
	start, _ := time.Parse(time.RFC3339, r.WindowStart)
	end, _ := time.Parse(time.RFC3339, r.WindowEnd)
	values := []string{textSQL(r.Date), textSQL(r.Region), textSQL(start.UTC().Format(time.RFC3339)), textSQL(end.UTC().Format(time.RFC3339)), countSQL(r.Restarts), countSQL(r.ProcessingErrors), textSQL(r.RestartEvidence), textSQL(r.ErrorEvidence), textSQL(r.RestartGap), textSQL(r.ErrorGap)}
	query := schema + `BEGIN IMMEDIATE; INSERT INTO dag_processor_daily VALUES (` + strings.Join(values, ",") + `)
ON CONFLICT(date,region) DO UPDATE SET
 window_restarts=COALESCE(excluded.window_restarts,window_restarts),
 dag_processing_errors=COALESCE(excluded.dag_processing_errors,dag_processing_errors),
 restart_evidence=CASE WHEN excluded.window_restarts IS NOT NULL THEN excluded.restart_evidence ELSE restart_evidence END,
 error_evidence=CASE WHEN excluded.dag_processing_errors IS NOT NULL THEN excluded.error_evidence ELSE error_evidence END,
 restart_gap=CASE WHEN excluded.window_restarts IS NOT NULL THEN '' WHEN window_restarts IS NOT NULL THEN '' ELSE excluded.restart_gap END,
 error_gap=CASE WHEN excluded.dag_processing_errors IS NOT NULL THEN '' WHEN dag_processing_errors IS NOT NULL THEN '' ELSE excluded.error_gap END;
COMMIT;`
	_, err := s.run(ctx, query, true)
	return err
}

// History returns regional records in operational-date order.
func (s Store) History(ctx context.Context, region string) ([]Record, error) {
	if region != "US-01" && region != "CA-02" {
		return nil, errors.New("region must be US-01 or CA-02")
	}
	out, err := s.run(ctx, `SELECT * FROM dag_processor_daily WHERE region=`+textSQL(region)+` ORDER BY date;`, false)
	if err != nil {
		return nil, err
	}
	rows := []Record{}
	if len(strings.TrimSpace(string(out))) == 0 {
		return rows, nil
	}
	if err := json.Unmarshal(out, &rows); err != nil {
		return nil, errors.New("metrics history is invalid")
	}
	for _, r := range rows {
		if err := r.Validate(); err != nil {
			return nil, errors.New("metrics history contains an invalid observation")
		}
	}
	return rows, nil
}

// Totals sums known regional observations without treating unknown days as zero.
func Totals(region string, records []Record) Summary {
	total := Summary{Region: region}
	for _, r := range records {
		if r.Region != region {
			continue
		}
		total.Days++
		if r.Restarts == nil {
			total.UnknownRestartDays++
		} else {
			if total.Restarts == nil {
				total.Restarts = new(int64)
			}
			*total.Restarts += *r.Restarts
		}
		if r.ProcessingErrors == nil {
			total.UnknownErrorDays++
		} else {
			if total.ProcessingErrors == nil {
				total.ProcessingErrors = new(int64)
			}
			*total.ProcessingErrors += *r.ProcessingErrors
		}
	}
	return total
}
