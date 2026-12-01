package main

import (
	"bufio"
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestNativeRunRequiresActiveProjectSettings(t *testing.T) {
	future := time.Now().Add(time.Hour).UnixMilli()
	job := savedJob{ID: "test", Name: "Challenge", Prompt: "Saved prompt", Model: "model", Effort: "low"}
	valid := nativeSchedule{ID: job.ID, Name: job.Name, Prompt: job.Prompt, Status: "ACTIVE", Kind: "cron", Model: job.Model, Effort: job.Effort, Target: "project", Project: "project", Environment: "local", Next: &future}
	for _, scenario := range []struct {
		name      string
		change    func(*nativeSchedule)
		wantError bool
	}{
		{"valid", func(*nativeSchedule) {}, false},
		{"paused", func(s *nativeSchedule) { s.Status = "PAUSED" }, true},
		{"changed prompt", func(s *nativeSchedule) { s.Prompt = "Different" }, true},
		{"projectless", func(s *nativeSchedule) { s.Target = "projectless" }, true},
		{"no due time", func(s *nativeSchedule) { s.Next = nil }, true},
		{"already due", func(s *nativeSchedule) { zero := int64(0); s.Next = &zero }, true},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			row := valid
			scenario.change(&row)
			n := nativeScheduler{query: func(_, query string, out any) error {
				data, _ := json.Marshal([]nativeSchedule{row})
				return json.Unmarshal(data, out)
			}}
			_, err := n.schedule(job)
			if (err != nil) != scenario.wantError {
				t.Fatalf("error=%v", err)
			}
		})
	}
}

func TestNativeRunDoesNotWakeDuringActiveExecution(t *testing.T) {
	future := time.Now().Add(time.Hour).UnixMilli()
	job := savedJob{ID: "test", Name: "Challenge", Prompt: "Saved", Model: "model", Effort: "low"}
	n := nativeScheduler{ctx: context.Background(), query: func(_, q string, out any) error {
		var data []byte
		switch {
		case strings.HasPrefix(q, "SELECT id,"):
			data, _ = json.Marshal([]nativeSchedule{{ID: job.ID, Name: job.Name, Prompt: job.Prompt, Model: job.Model, Effort: job.Effort, Status: "ACTIVE", Kind: "cron", Target: "project", Project: "project", Environment: "local", Next: &future}})
		case strings.HasPrefix(q, "SELECT thread_id"):
			data = []byte(`[{"thread":"existing","status":"IN_PROGRESS"}]`)
		default:
			t.Fatal("must not write a schedule while a run is active")
		}
		return json.Unmarshal(data, out)
	}}
	if _, err := n.runJob("", job); err == nil {
		t.Fatal("active run was accepted")
	}
}

func TestNativeHistoryRequiresCompletedFinalReply(t *testing.T) {
	for _, scenario := range []struct {
		name, history, want string
		complete, fail      bool
	}{
		{"final before completion", `{"type":"response_item","payload":{"type":"message","role":"assistant","phase":"final_answer","content":[{"type":"output_text","text":"Exact reply"}]}}`, "Exact reply", false, false},
		{"real completion", `{"type":"event_msg","payload":{"type":"task_complete","last_agent_message":"Exact reply"}}`, "Exact reply", true, false},
		{"commentary only", `{"type":"response_item","payload":{"type":"message","role":"assistant","phase":"commentary","content":[{"type":"output_text","text":"Working"}]}}`, "", false, false},
		{"aborted", `{"type":"event_msg","payload":{"type":"turn_aborted"}}`, "", false, true},
		{"no final", `{"type":"event_msg","payload":{"type":"task_complete"}}`, "", false, true},
		{"partial line", `{"type":"event_msg","payload":`, "", false, false},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			reply, complete, err := readCompletedReply(bufio.NewScanner(strings.NewReader(scenario.history)))
			if reply != scenario.want || complete != scenario.complete || (err != nil) != scenario.fail {
				t.Fatalf("reply=%q complete=%v error=%v", reply, complete, err)
			}
		})
	}
}

func TestSQLTextCannotChangeStatement(t *testing.T) {
	encoded := sqlText("'; DROP TABLE automations; --")
	if strings.Contains(encoded, "DROP") || strings.Count(encoded, "'") != 2 {
		t.Fatalf("unsafe text encoding %q", encoded)
	}
}

func TestNativeVisibleReplyOmitsOnlyExactInboxFooter(t *testing.T) {
	sentence := "Today, I challenge you to improve on Problem Solving."
	footer := "\n\n::inbox-item{title=\"Challenge ready\" summary=\"Focus on the challenge\"}"
	if got := nativeVisibleReply(sentence + footer); got != sentence {
		t.Fatalf("visible reply=%q", got)
	}
	for _, extra := range []string{"\nExtra prose", footer + "\nExtra prose", "\n\n::unknown{title=\"test\"}", "\n\n::inbox-item{title=\"Only title\"}"} {
		if got := nativeVisibleReply(sentence + extra); got == sentence {
			t.Fatal("unexpected content was hidden")
		}
	}
}
