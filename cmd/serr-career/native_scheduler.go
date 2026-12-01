package main

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// nativeScheduler wakes existing schedules; the desktop owns execution and history.
type nativeScheduler struct {
	ctx            context.Context
	home, database string
	query          func(string, string, any) error
	interval       time.Duration
}

type nativeSchedule struct {
	ID, Name, Prompt, Status, Kind, Model, Effort, Target, Project, Environment string
	Next, Nominal, Last                                                         *int64
	Updated                                                                     int64
}

type nativeRun struct {
	Thread  string `json:"thread"`
	Status  string `json:"status"`
	Created int64  `json:"created"`
	Cwd     string `json:"cwd"`
}

func newNativeScheduler(ctx context.Context, home string) (*nativeScheduler, error) {
	n := &nativeScheduler{ctx: ctx, home: home, database: filepath.Join(home, "sqlite", "codex.db"), interval: time.Second}
	if _, err := os.Stat(n.database); err != nil {
		return nil, errors.New("the native Codex schedule database is unavailable; open the desktop app")
	}
	if _, err := exec.LookPath("sqlite3"); err != nil {
		return nil, errors.New("native schedule checks require sqlite3 on PATH")
	}
	n.query = n.sqlite
	for table, required := range map[string]map[string]string{
		"automations":     {"id": "TEXT", "name": "TEXT", "prompt": "TEXT", "kind": "TEXT", "status": "TEXT", "model": "TEXT", "reasoning_effort": "TEXT", "target_type": "TEXT", "project_id": "TEXT", "execution_environment": "TEXT", "rrule": "TEXT", "next_run_at": "INTEGER", "next_run_nominal_at": "INTEGER", "last_run_at": "INTEGER", "updated_at": "INTEGER"},
		"automation_runs": {"thread_id": "TEXT", "automation_id": "TEXT", "status": "TEXT", "created_at": "INTEGER", "source_cwd": "TEXT"},
	} {
		var columns []struct {
			Name string `json:"name"`
			Type string `json:"type"`
		}
		if err := n.query(n.database, "PRAGMA table_info("+table+");", &columns); err != nil {
			return nil, err
		}
		for _, c := range columns {
			if required[c.Name] == c.Type {
				delete(required, c.Name)
			}
		}
		if len(required) != 0 {
			return nil, errors.New("unsupported native schedule schema; no schedules were changed")
		}
	}
	return n, nil
}

func (n *nativeScheduler) sqlite(database, query string, target any) error {
	args := []string{"-batch", "-bail", "-json", "-cmd", ".timeout 3000", database, query}
	output, err := exec.CommandContext(n.ctx, "sqlite3", args...).Output()
	if err != nil {
		return errors.New("cannot access the native schedule database")
	}
	if target != nil && len(bytes.TrimSpace(output)) == 0 {
		output = []byte("[]")
	}
	if target != nil && json.Unmarshal(output, target) != nil {
		return errors.New("native schedule database returned an invalid result")
	}
	return nil
}

// sqlText encodes values as SQLite text without interpolation or shell evaluation.
func sqlText(value string) string {
	return "CAST(X'" + hex.EncodeToString([]byte(value)) + "' AS TEXT)"
}
func sqlNumber(value *int64) string {
	if value == nil {
		return "NULL"
	}
	return fmt.Sprint(*value)
}

func (n *nativeScheduler) schedule(job savedJob) (nativeSchedule, error) {
	var rows []nativeSchedule
	query := "SELECT id,name,prompt,status,kind,model,reasoning_effort AS effort,target_type AS target,project_id AS project,execution_environment AS environment,next_run_at AS next,next_run_nominal_at AS nominal,last_run_at AS last,updated_at AS updated FROM automations WHERE id=" + sqlText(job.ID)
	if err := n.query(n.database, query, &rows); err != nil {
		return nativeSchedule{}, err
	}
	if len(rows) != 1 {
		return nativeSchedule{}, errors.New("the saved schedule is missing from the native scheduler")
	}
	s := rows[0]
	if s.ID != job.ID || s.Name != job.Name || s.Prompt != job.Prompt || s.Status != "ACTIVE" || s.Kind != "cron" || s.Model != job.Model || s.Effort != job.Effort || s.Target != "project" || s.Project == "" || s.Environment != "local" {
		return s, errors.New("the native schedule must match the saved settings and target a local project")
	}
	if s.Next == nil || *s.Next <= time.Now().UnixMilli() {
		return s, errors.New("the schedule is already due or has no future occurrence; wait for the desktop scheduler")
	}
	return s, nil
}

func (n *nativeScheduler) runs(id string) ([]nativeRun, error) {
	var rows []nativeRun
	err := n.query(n.database, "SELECT thread_id AS thread,status,created_at AS created,source_cwd AS cwd FROM automation_runs WHERE automation_id="+sqlText(id), &rows)
	return rows, err
}

func (n *nativeScheduler) runJob(_ string, job savedJob) (string, error) {
	schedule, err := n.schedule(job)
	if err != nil {
		return "", err
	}
	before, err := n.runs(job.ID)
	if err != nil {
		return "", err
	}
	known := make(map[string]bool, len(before))
	for _, r := range before {
		if r.Status == "IN_PROGRESS" {
			return "", errors.New("a native run is already in progress")
		}
		known[r.Thread] = true
	}
	wake := time.Now().UnixMilli()
	// Clearing the transient nominal value prevents the scheduler from skipping the
	// saved future occurrence when it consumes this immediate wake-up.
	query := "BEGIN IMMEDIATE; UPDATE automations SET next_run_at=" + fmt.Sprint(wake) + ",next_run_nominal_at=NULL WHERE id=" + sqlText(job.ID) + " AND status='ACTIVE' AND next_run_at=" + sqlNumber(schedule.Next) + " AND next_run_nominal_at IS " + sqlNumber(schedule.Nominal) + " AND last_run_at IS " + sqlNumber(schedule.Last) + " AND prompt=" + sqlText(schedule.Prompt) + " AND project_id=" + sqlText(schedule.Project) + " AND updated_at=" + fmt.Sprint(schedule.Updated) + " AND NOT EXISTS (SELECT 1 FROM automation_runs WHERE automation_id=" + sqlText(job.ID) + " AND status='IN_PROGRESS'); SELECT changes() AS changed; COMMIT;"
	var changed []struct{ Changed int }
	if err = n.query(n.database, query, &changed); err != nil {
		return "", err
	}
	if len(changed) != 1 || changed[0].Changed != 1 {
		return "", errors.New("the native schedule changed before it could be triggered")
	}
	restored := false
	defer func() {
		if !restored {
			n.restorePending(job.ID, wake, schedule)
		}
	}()
	for {
		rows, err := n.runs(job.ID)
		if err != nil {
			return "", err
		}
		var fresh []nativeRun
		for _, r := range rows {
			if !known[r.Thread] {
				fresh = append(fresh, r)
			}
		}
		if len(fresh) > 1 {
			return "", errors.New("more than one native run appeared; inspect the schedule history")
		}
		if len(fresh) == 1 {
			if !restored {
				if err := n.restoreConsumed(job.ID, wake, schedule); err != nil {
					return "", err
				}
				restored = true
			}
			if err := n.verifyRunProject(fresh[0], schedule.Project); err != nil {
				return "", err
			}
			switch fresh[0].Status {
			case "IN_PROGRESS":
			case "PENDING_REVIEW", "ACCEPTED", "ARCHIVED":
				reply, done, err := n.completedReply(fresh[0].Thread)
				if err != nil {
					return "", err
				}
				if done {
					return reply, nil
				}
			default:
				return "", errors.New("native schedule returned an unsupported run status")
			}
		}
		select {
		case <-n.ctx.Done():
			return "", errors.New("native schedule completion timed out; inspect its history before running again")
		case <-time.After(n.interval):
		}
	}
}

func (n *nativeScheduler) restoreConsumed(id string, wake int64, s nativeSchedule) error {
	query := "UPDATE automations SET next_run_at=" + sqlNumber(s.Next) + ",next_run_nominal_at=" + sqlNumber(s.Nominal) + " WHERE id=" + sqlText(id) + " AND last_run_at>=" + fmt.Sprint(wake) + " AND updated_at=" + fmt.Sprint(s.Updated) + " AND status='ACTIVE' AND prompt=" + sqlText(s.Prompt) + " AND project_id=" + sqlText(s.Project) + "; SELECT changes() AS changed;"
	var changed []struct{ Changed int }
	if err := n.query(n.database, query, &changed); err != nil {
		return err
	}
	if len(changed) != 1 || changed[0].Changed != 1 {
		return errors.New("cannot confirm the schedule's next occurrence was preserved")
	}
	return nil
}

func (n *nativeScheduler) restorePending(id string, wake int64, s nativeSchedule) {
	// Cleanup uses a separate bounded context if the completion deadline expired.
	original := n.ctx
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	n.ctx = ctx
	defer func() { n.ctx = original }()
	_ = n.query(n.database, "UPDATE automations SET next_run_at="+sqlNumber(s.Next)+",next_run_nominal_at="+sqlNumber(s.Nominal)+" WHERE id="+sqlText(id)+" AND next_run_at="+fmt.Sprint(wake)+" AND next_run_nominal_at IS NULL AND last_run_at IS "+sqlNumber(s.Last), nil)
}
