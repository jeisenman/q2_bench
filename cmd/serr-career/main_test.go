package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCareerUsesSameEasternDay(t *testing.T) {
	root := t.TempDir()
	// It is already December 2 in UTC, but still December 1 in New York.
	now := time.Date(2026, 12, 2, 2, 0, 0, 0, time.UTC)
	challenge := runMessage(t, root, "challenge", now)
	state := filepath.Join(root, "career-competency", "daily-choices", "2026-12-01.txt")
	choice, err := readChoice(state)
	if err != nil {
		t.Fatal(err)
	}
	if want := "Today, I challenge you to improve on " + choice + ".\n"; challenge != want {
		t.Fatalf("challenge = %q, want %q", challenge, want)
	}
	if again := runMessage(t, root, "challenge", now); again != challenge {
		t.Fatalf("second challenge = %q, want %q", again, challenge)
	}
	if got, want := runMessage(t, root, "reflect", now), "How did you improve on "+choice+" today?\n"; got != want {
		t.Fatalf("reflection = %q, want %q", got, want)
	}
	if got := runMessage(t, root, "reflect", now.Add(24*time.Hour)); got != missingChoice+"\n" {
		t.Fatalf("next day's reflection = %q", got)
	}
}

func TestCareerHandlesInvalidChoice(t *testing.T) {
	root := t.TempDir()
	now := time.Date(2026, 12, 1, 14, 0, 0, 0, time.UTC)
	path := filepath.Join(root, "career-competency", "daily-choices", "2026-12-01.txt")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("Unlisted competency\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := runMessage(t, root, "reflect", now); got != missingChoice+"\n" {
		t.Fatalf("reflection = %q", got)
	}
	var out bytes.Buffer
	if err := run(&out, root, "challenge", now); err == nil || !strings.Contains(err.Error(), "invalid") || out.Len() != 0 {
		t.Fatalf("challenge output = %q, error = %v", out.String(), err)
	}
}

func runMessage(t *testing.T, root, action string, now time.Time) string {
	t.Helper()
	var out bytes.Buffer
	if err := run(&out, root, action, now); err != nil {
		t.Fatal(err)
	}
	return out.String()
}
