package main

import (
	"bytes"
	"testing"
)

func TestRunNowUsesSavedSettingsInOrder(t *testing.T) {
	jobs := [2]savedJob{
		{Name: "Challenge", Prompt: "Saved morning prompt", Model: "model-a", Effort: "low"},
		{Name: "Reflection", Prompt: "Saved afternoon prompt", Model: "model-b", Effort: "medium"},
	}
	var out bytes.Buffer
	index := 0
	replies := [2]string{"Today, I challenge you to improve on Problem Solving.", "How did you improve on Problem Solving today?"}
	if err := deliverCareerJobs(&out, "", jobs, func(_ string, job savedJob) (string, error) {
		if job != jobs[index] {
			t.Fatal("schedule order or saved settings changed")
		}
		reply := replies[index]
		index++
		return reply, nil
	}); err != nil {
		t.Fatal(err)
	}
	if got, want := out.String(), "Today, I challenge you to improve on Problem Solving.\nHow did you improve on Problem Solving today?\n"; got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

func TestRunNowRejectsInvalidReplies(t *testing.T) {
	for _, reply := range []string{
		"How did you improve on Engineering Execution today?",
		"How did you improve on Problem Solving today?\nExtra text.",
	} {
		var out bytes.Buffer
		jobs := [2]savedJob{{Name: "Challenge"}, {Name: "Reflection"}}
		err := deliverCareerJobs(&out, "chat", jobs, func(_ string, job savedJob) (string, error) {
			if job.Name == "Challenge" {
				return "Today, I challenge you to improve on Problem Solving.", nil
			}
			return reply, nil
		})
		if err == nil || out.Len() != 0 {
			t.Fatalf("reply %q produced output %q and error %v", reply, out.String(), err)
		}
	}
}
