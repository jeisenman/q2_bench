package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"text/tabwriter"
	"time"

	"github.com/google/uuid"
)

type dailyChat struct {
	ID        string `json:"chat"`
	Title     string `json:"title"`
	Project   string `json:"project"`
	Workspace string `json:"workspace"`
}

type dailyClient interface {
	project(string) (string, error)
	readChat(string) (dailyChat, error)
	findChat(string, string) (dailyChat, bool, error)
	createChat(string, string, string) (dailyChat, error)
}

func runDaily(home string, args []string, out io.Writer, now time.Time) error {
	if len(args) == 0 {
		return errors.New("usage: bc serr daily open|bind|table [--date YYYY-MM-DD] [--thread CHAT]")
	}
	action := args[0]
	flags := flag.NewFlagSet("daily", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	workspace := flags.String("workspace", "", "qtwo_bench checkout")
	bin := flags.String("codex", "codex", "Codex executable")
	date := flags.String("date", "", "Eastern calendar date")
	thread := flags.String("thread", "", "existing project chat")
	if err := flags.Parse(args[1:]); err != nil {
		return errors.New("invalid daily chat options")
	}
	if flags.NArg() != 0 || !slices.Contains([]string{"open", "bind", "table"}, action) {
		return errors.New("usage: bc serr daily open|bind|table")
	}
	zone, err := time.LoadLocation("America/New_York")
	if err != nil {
		return err
	}
	if *date == "" {
		*date = now.In(zone).Format(time.DateOnly)
	}
	if _, err := time.Parse(time.DateOnly, *date); err != nil {
		return errors.New("date must use YYYY-MM-DD")
	}
	if action == "bind" {
		if _, err := uuid.Parse(*thread); err != nil {
			return errors.New("bind requires --thread with a valid chat ID")
		}
	} else if *thread != "" {
		return errors.New("--thread is only valid for bind")
	}
	dir := filepath.Join(home, "serr", "daily-chats")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return errors.New("cannot create the daily chat directory")
	}
	lock, err := os.OpenFile(filepath.Join(dir, "registry.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return errors.New("another daily chat command is active; wait for it to finish")
	}
	defer syscall.Flock(int(lock.Fd()), syscall.LOCK_UN)
	registry, err := loadDailyRegistry(dir)
	if err != nil {
		return err
	}
	if action == "table" {
		return dailyTable(out, registry)
	}
	if saved, exists := registry[*date]; action == "bind" && exists && saved.ID != *thread {
		return errors.New("this date already has a different daily chat")
	}
	cwd, err := filepath.EvalSymlinks(*workspace)
	if err != nil || !filepath.IsAbs(cwd) || filepath.Base(cwd) != "qtwo_bench" {
		return errors.New("workspace must be the absolute qtwo_bench checkout path")
	}
	if info, err := os.Stat(filepath.Join(cwd, "go.mod")); err != nil || info.IsDir() {
		return errors.New("workspace must contain go.mod")
	}
	day, err := time.ParseInLocation(time.DateOnly, *date, zone)
	if err != nil {
		return errors.New("date must use YYYY-MM-DD")
	}
	if err := refreshCareerLinks(home, cwd, day); err != nil {
		return errors.New("cannot prepare the daily career run links; check local Codex scheduler history")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	client, err := startAppServer(ctx, *bin)
	if err != nil {
		return err
	}
	defer client.close()
	rpc := &dailyRPC{appServer: client, home: home}
	if action == "bind" {
		if err := rpc.assignLegacyChat(*thread, cwd); err != nil {
			return err
		}
	}
	chat, err := selectDailyChat(rpc, registry, *date, cwd, *thread)
	if err != nil {
		return err
	}
	registry[*date] = chat
	if err := saveDailyRegistry(dir, registry); err != nil {
		return err
	}
	if action == "bind" {
		_, err = fmt.Fprintf(out, "Bound %s: %s\n", *date, chat.Title)
		return err
	}
	if err := exec.CommandContext(ctx, "open", "codex://threads/"+chat.ID).Run(); err != nil {
		return errors.New("cannot open the validated daily chat in Codex")
	}
	_, err = fmt.Fprintf(out, "Opened %s: %s\n", *date, chat.Title)
	return err
}

func selectDailyChat(client dailyClient, registry map[string]dailyChat, date, cwd, bind string) (dailyChat, error) {
	project, err := client.project(cwd)
	if err != nil {
		return dailyChat{}, err
	}
	validate := func(chat dailyChat) (dailyChat, error) {
		if _, err := uuid.Parse(chat.ID); err != nil {
			return dailyChat{}, errors.New("daily chat has an invalid identity")
		}
		if chat.Project != project || chat.Workspace != cwd || strings.TrimSpace(chat.Title) == "" {
			return dailyChat{}, errors.New("daily chat must be named and belong to this qtwo_bench project and checkout")
		}
		return chat, nil
	}
	if saved, ok := registry[date]; ok {
		if bind != "" && bind != saved.ID {
			return dailyChat{}, errors.New("this date already has a different daily chat")
		}
		if saved.Workspace != cwd || saved.Project != project {
			return dailyChat{}, errors.New("saved daily chat belongs to another project or checkout")
		}
		chat, err := client.readChat(saved.ID)
		if err != nil {
			return dailyChat{}, err
		}
		return validate(chat)
	}
	if bind != "" {
		chat, err := client.readChat(bind)
		if err != nil {
			return dailyChat{}, err
		}
		return validate(chat)
	}
	title := "qtwo_bench — " + date
	chat, found, err := client.findChat(cwd, title)
	if err != nil {
		return dailyChat{}, err
	}
	if !found {
		chat, err = client.createChat(cwd, project, title)
		if err != nil {
			return dailyChat{}, err
		}
	}
	return validate(chat)
}

func dailyTable(out io.Writer, registry map[string]dailyChat) error {
	dates := make([]string, 0, len(registry))
	for date := range registry {
		dates = append(dates, date)
	}
	slices.Sort(dates)
	writer := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	fmt.Fprintln(writer, "DATE (EASTERN)\tPROJECT\tCHAT\tSTATUS")
	for _, date := range dates {
		chat := registry[date]
		fmt.Fprintf(writer, "%s\tqtwo_bench\t%s\tSaved; checked on open\n", date, chat.Title)
	}
	return writer.Flush()
}
