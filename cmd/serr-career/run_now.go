package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
)

const serrPluginConfig = `plugins."serr@qtwo-bench".enabled=true`

var careerJobIDs = [...]string{"daily-data-engineering-competency-focus", "4-30-pm-competency-reflection"}

type savedJob struct {
	ID     string `toml:"id"`
	Name   string `toml:"name"`
	Kind   string `toml:"kind"`
	Status string `toml:"status"`
	Prompt string `toml:"prompt"`
	Model  string `toml:"model"`
	Effort string `toml:"reasoning_effort"`
}

func loadCareerJobs(home string) ([2]savedJob, error) {
	var jobs [2]savedJob
	for index, id := range careerJobIDs {
		job := &jobs[index]
		path := filepath.Join(home, "automations", id, "automation.toml")
		if _, err := toml.DecodeFile(path, job); err != nil {
			return jobs, fmt.Errorf("cannot read saved job %s", id)
		}
		if job.ID != id || job.Kind != "cron" || job.Status != "ACTIVE" || job.Name == "" ||
			strings.TrimSpace(job.Prompt) == "" || job.Model == "" || job.Effort == "" {
			return jobs, fmt.Errorf("saved job %s must be an active Codex schedule with a prompt and model settings", id)
		}
	}
	return jobs, nil
}

func runNow(home string, args []string, out io.Writer) error {
	flags := flag.NewFlagSet("run-now", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	timeout := flags.Duration("timeout", 10*time.Minute, "maximum time for the two native schedule runs")
	verifyOnly := flags.Bool("verify-only", false, "verify today's existing native runs without dispatch")
	selected := flags.String("job", "", "run only challenge or reflect for manual recovery")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 || *timeout <= 0 || *timeout > 30*time.Minute || (*selected != "" && *selected != "challenge" && *selected != "reflect") {
		return errors.New("usage: bc serr run-now [--timeout <duration up to 30m>]")
	}
	jobs, err := loadCareerJobs(home)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()
	client, err := newNativeScheduler(ctx, home)
	if err != nil {
		return err
	}
	if *verifyOnly {
		return deliverCareerJobs(out, "", jobs, client.verifyJob)
	}
	if *selected != "" {
		index := 0
		if *selected == "reflect" {
			index = 1
		}
		reply, err := client.runJob("", jobs[index])
		if err != nil {
			return err
		}
		for _, name := range competencies {
			expected := "Today, I challenge you to improve on " + name + "."
			if index == 1 {
				expected = "How did you improve on " + name + " today?"
			}
			if reply == expected {
				_, err := fmt.Fprintln(out, reply)
				return err
			}
		}
		return errors.New("native schedule reply did not match the exact competency sentence")
	}
	for _, job := range jobs {
		if _, err := client.schedule(job); err != nil {
			return err
		}
	}
	return deliverCareerJobs(out, "", jobs, client.runJob)
}

func deliverCareerJobs(out io.Writer, thread string, jobs [2]savedJob, runJob func(string, savedJob) (string, error)) error {
	var replies [2]string
	for index, job := range jobs {
		reply, err := runJob(thread, job)
		if err != nil {
			return fmt.Errorf("%s: %w", job.Name, err)
		}
		replies[index] = reply
	}
	for _, name := range competencies {
		if replies == [2]string{"Today, I challenge you to improve on " + name + ".", "How did you improve on " + name + " today?"} {
			_, err := fmt.Fprintln(out, replies[0]+"\n"+replies[1])
			return err
		}
	}
	return errors.New("career replies must each be one line and use the same listed competency")
}
