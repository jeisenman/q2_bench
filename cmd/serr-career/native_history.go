package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// completedReply reads only the real rollout associated with native run history.
func (n *nativeScheduler) completedReply(thread string) (string, bool, error) {
	var rows []struct {
		Path string `json:"path"`
	}
	if err := n.query(filepath.Join(n.home, "state_5.sqlite"), "SELECT rollout_path AS path FROM threads WHERE id="+sqlText(thread), &rows); err != nil {
		return "", false, err
	}
	if len(rows) == 0 {
		return "", false, nil
	}
	if len(rows) != 1 || rows[0].Path == "" {
		return "", false, errors.New("native run has no unique saved chat history")
	}
	path, err := filepath.Abs(rows[0].Path)
	if err != nil {
		return "", false, errors.New("native run history path is invalid")
	}
	rel, err := filepath.Rel(n.home, path)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false, errors.New("native run history is outside the Codex configuration directory")
	}
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", false, nil
	}
	if err != nil {
		return "", false, errors.New("cannot read native run chat history")
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 4096), 8<<20)
	return readCompletedReply(scanner)
}

func readCompletedReply(scanner *bufio.Scanner) (string, bool, error) {
	var reply string
	completed := false
	for scanner.Scan() {
		var record struct {
			Type    string `json:"type"`
			Payload struct {
				Type    string `json:"type"`
				Last    string `json:"last_agent_message"`
				Role    string `json:"role"`
				Phase   string `json:"phase"`
				Content []struct {
					Type string `json:"type"`
					Text string `json:"text"`
				} `json:"content"`
			} `json:"payload"`
		}
		if json.Unmarshal(scanner.Bytes(), &record) != nil {
			continue
		} // A writer can leave the last line incomplete.
		p := record.Payload
		if record.Type == "event_msg" {
			switch p.Type {
			case "task_started":
				completed = false
				reply = ""
			case "task_complete":
				completed = true
				if p.Last != "" {
					reply = p.Last
				}
			case "turn_aborted":
				return "", false, errors.New("native schedule run was interrupted")
			}
		}
		if record.Type == "response_item" && p.Type == "message" && p.Role == "assistant" && p.Phase == "final_answer" {
			var parts []string
			for _, part := range p.Content {
				if part.Type == "output_text" {
					parts = append(parts, part.Text)
				}
			}
			reply = strings.Join(parts, "")
		}
	}
	if scanner.Err() != nil {
		return "", false, errors.New("cannot read complete native run history")
	}
	if completed && reply == "" {
		return "", false, errors.New("native schedule completed without a final reply")
	}
	if completed {
		return nativeVisibleReply(reply), true, nil
	}
	return reply, completed, nil
}

var nativeInboxFooter = regexp.MustCompile(`\n\n::inbox-item\{title="(?:[^"\\\r\n]|\\.)*" summary="(?:[^"\\\r\n]|\\.)*"\}$`)

// nativeVisibleReply omits only the observed native inbox metadata footer.
func nativeVisibleReply(reply string) string { return nativeInboxFooter.ReplaceAllString(reply, "") }

func (n *nativeScheduler) verifyJob(_ string, job savedJob) (string, error) {
	s, err := n.schedule(job)
	if err != nil {
		return "", err
	}
	rows, err := n.runs(job.ID)
	if err != nil {
		return "", err
	}
	var latest nativeRun
	for _, row := range rows {
		if row.Created > latest.Created {
			latest = row
		}
	}
	zone, err := time.LoadLocation("America/New_York")
	if err != nil {
		return "", err
	}
	if latest.Thread == "" || time.UnixMilli(latest.Created).In(zone).Format(time.DateOnly) != time.Now().In(zone).Format(time.DateOnly) {
		return "", errors.New("no native schedule run exists for today")
	}
	if latest.Status != "PENDING_REVIEW" && latest.Status != "ACCEPTED" && latest.Status != "ARCHIVED" {
		return "", errors.New("today's native schedule run is not complete")
	}
	if err := n.verifyRunProject(latest, s.Project); err != nil {
		return "", err
	}
	reply, complete, err := n.completedReply(latest.Thread)
	if err != nil {
		return "", err
	}
	if !complete {
		return "", errors.New("today's native schedule run has no confirmed final reply")
	}
	return reply, nil
}

func (n *nativeScheduler) verifyRunProject(run nativeRun, project string) error {
	data, err := os.ReadFile(filepath.Join(n.home, ".codex-global-state.json"))
	if err != nil {
		return errors.New("cannot verify the native run's project membership")
	}
	var state struct {
		Projects map[string]struct {
			Roots []string `json:"rootPaths"`
		} `json:"local-projects"`
		Assignments map[string]struct {
			Kind    string `json:"projectKind"`
			Project string `json:"projectId"`
		} `json:"thread-project-assignments"`
	}
	if json.Unmarshal(data, &state) != nil {
		return errors.New("native project metadata is invalid")
	}
	assignment := state.Assignments[run.Thread]
	if assignment.Project != "" && (assignment.Kind != "local" || assignment.Project != project) {
		return errors.New("native run was not assigned to the schedule's project")
	}
	found := false
	for _, root := range state.Projects[project].Roots {
		if root == run.Cwd {
			found = true
		}
	}
	if !found {
		return errors.New("native run history does not match a project root")
	}
	var rows []struct {
		Cwd string `json:"cwd"`
	}
	if err := n.query(filepath.Join(n.home, "state_5.sqlite"), "SELECT cwd FROM threads WHERE id="+sqlText(run.Thread), &rows); err != nil {
		return err
	}
	if len(rows) != 1 || rows[0].Cwd != run.Cwd {
		return errors.New("native run's saved chat has a different working directory")
	}
	return nil
}
