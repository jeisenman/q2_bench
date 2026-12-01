package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const dailyTestID = "00000000-0000-4000-8000-000000000001"

type fakeDaily struct {
	chat    dailyChat
	found   bool
	err     error
	creates int
	reads   int
}

func (f *fakeDaily) project(string) (string, error)                   { return "project", nil }
func (f *fakeDaily) readChat(string) (dailyChat, error)               { f.reads++; return f.chat, f.err }
func (f *fakeDaily) findChat(string, string) (dailyChat, bool, error) { return f.chat, f.found, f.err }
func (f *fakeDaily) createChat(cwd, project, title string) (dailyChat, error) {
	f.creates++
	f.chat = dailyChat{dailyTestID, title, project, cwd}
	return f.chat, f.err
}

func TestDailyCreateReuseAndBind(t *testing.T) {
	for _, mode := range []string{"create", "find", "bind", "saved"} {
		t.Run(mode, func(t *testing.T) {
			cwd := "/work/qtwo_bench"
			date := "2026-12-01"
			client := &fakeDaily{chat: dailyChat{dailyTestID, "Existing chat", "project", cwd}, found: mode == "find"}
			registry := map[string]dailyChat{}
			bind := ""
			if mode == "bind" {
				bind = dailyTestID
			}
			if mode == "saved" {
				registry[date] = client.chat
			}
			chat, err := selectDailyChat(client, registry, date, cwd, bind)
			if err != nil {
				t.Fatal(err)
			}
			if chat.ID != dailyTestID {
				t.Fatal("wrong chat")
			}
			want := 0
			if mode == "create" {
				want = 1
			}
			if client.creates != want {
				t.Fatalf("creates=%d, want %d", client.creates, want)
			}
		})
	}
}

func TestDailyStopsOnInvalidSavedChat(t *testing.T) {
	for _, mode := range []string{"missing", "project", "workspace", "unnamed", "conflict"} {
		t.Run(mode, func(t *testing.T) {
			chat := dailyChat{dailyTestID, "Saved", "project", "/work/qtwo_bench"}
			client := &fakeDaily{chat: chat}
			bind := ""
			switch mode {
			case "missing":
				client.err = errors.New("missing")
			case "project":
				client.chat.Project = "other"
			case "workspace":
				client.chat.Workspace = "/other"
			case "unnamed":
				client.chat.Title = ""
			case "conflict":
				bind = "00000000-0000-4000-8000-000000000002"
			}
			_, err := selectDailyChat(client, map[string]dailyChat{"2026-12-01": chat}, "2026-12-01", chat.Workspace, bind)
			if err == nil || client.creates != 0 {
				t.Fatal("invalid saved chat must stop without creation")
			}
		})
	}
}

func TestDailyRegistryAndTable(t *testing.T) {
	dir := t.TempDir()
	registry, err := loadDailyRegistry(dir)
	if err != nil || len(registry) != 0 {
		t.Fatal("missing registry")
	}
	registry["2026-12-01"] = dailyChat{dailyTestID, "Existing chat", "project", "/work/qtwo_bench"}
	if err := saveDailyRegistry(dir, registry); err != nil {
		t.Fatal(err)
	}
	saved, err := loadDailyRegistry(dir)
	if err != nil || saved["2026-12-01"] != registry["2026-12-01"] {
		t.Fatal("registry round trip failed")
	}
	info, err := os.Stat(filepath.Join(dir, "registry.json"))
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatal("registry must be private")
	}
	var out bytes.Buffer
	if err := dailyTable(&out, saved); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Existing chat") || strings.Contains(out.String(), dailyTestID) {
		t.Fatal("table must show titles without internal identities")
	}
	if err := os.WriteFile(filepath.Join(dir, "registry.json"), []byte(`{"version":2,"chats":{}}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadDailyRegistry(dir); err == nil {
		t.Fatal("unsupported registry version accepted")
	}
}

func TestDailyRejectsOptionsBeforeConnecting(t *testing.T) {
	for _, args := range [][]string{{}, {"bad"}, {"bind", "--thread", "invalid"}, {"open", "--date", "2026-02-30"}, {"open", "--thread", dailyTestID}, {"table", "extra"}} {
		if err := runDaily(t.TempDir(), args, &bytes.Buffer{}, time.Now()); err == nil {
			t.Fatalf("accepted %v", args)
		}
	}
}

func TestDailyLauncherRoutesBareAndPreservesArguments(t *testing.T) {
	dir := t.TempDir()
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\"\n"
	for _, name := range []string{"go", "codex-test"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(script), 0700); err != nil {
			t.Fatal(err)
		}
	}
	for _, test := range []struct {
		args []string
		want string
	}{
		{nil, "daily\nopen\n--workspace\n"},
		{[]string{"serr", "daily", "table"}, "daily\ntable\n--workspace\n"},
		{[]string{"app-server"}, serrPluginConfig + "\napp-server\n"},
	} {
		args := append([]string{"../../plugins/serr/start-codex", filepath.Join(dir, "codex-test")}, test.args...)
		command := exec.Command("bash", args...)
		command.Env = append(os.Environ(), "PATH="+dir+":"+os.Getenv("PATH"))
		output, err := command.CombinedOutput()
		if err != nil || !strings.Contains(string(output), test.want) {
			t.Fatalf("launcher arguments %v: %s, %v", test.args, output, err)
		}
	}
}
