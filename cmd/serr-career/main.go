// Command serr-career prints the daily SERR career challenge or reflection.
package main

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"log"
	"math/big"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	_ "time/tzdata"
)

var competencies = []string{
	"Design and Architecture",
	"Communication & Collaboration",
	"Software Quality & Testing",
	"Learn & Grow",
	"Product Knowledge & Business Acumen",
	"Engineering Execution",
	"Problem Solving",
}

const missingChoice = "No career competency was saved this morning."

func main() {
	log.SetFlags(0)
	root := os.Getenv("CODEX_HOME")
	if root == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			log.Fatal("serr-career: cannot find the Codex configuration directory")
		}
		root = filepath.Join(home, ".codex")
	}
	if len(os.Args) == 2 && os.Args[1] == "run-links" {
		cwd, err := os.Getwd()
		if err == nil {
			err = refreshCareerLinks(root, cwd, time.Now())
		}
		if err != nil {
			log.Fatal(err)
		}
		return
	}
	if len(os.Args) >= 2 && os.Args[1] == "run-now" {
		if err := runNow(root, os.Args[2:], os.Stdout); err != nil {
			log.Fatalf("serr-career: %v", err)
		}
		return
	}
	if len(os.Args) >= 2 && os.Args[1] == "daily" {
		if err := runDaily(root, os.Args[2:], os.Stdout, time.Now()); err != nil {
			log.Fatalf("serr-career: %v", err)
		}
		return
	}
	if len(os.Args) != 2 || (os.Args[1] != "challenge" && os.Args[1] != "reflect") {
		log.Fatal("usage: serr-career challenge|reflect|run-now|daily")
	}
	if err := run(os.Stdout, root, os.Args[1], time.Now()); err != nil {
		log.Fatalf("serr-career: %v", err)
	}
}

func run(out io.Writer, root, action string, now time.Time) error {
	zone, err := time.LoadLocation("America/New_York")
	if err != nil {
		return fmt.Errorf("load the Eastern time zone: %w", err)
	}
	path := filepath.Join(root, "career-competency", "daily-choices", now.In(zone).Format(time.DateOnly)+".txt")
	choice, err := readChoice(path)
	if action == "reflect" {
		if err != nil {
			_, err = fmt.Fprintln(out, missingChoice)
			return err
		}
		_, err = fmt.Fprintf(out, "How did you improve on %s today?\n", choice)
		return err
	}
	if errors.Is(err, os.ErrNotExist) {
		choice, err = createChoice(path)
	}
	if err != nil {
		return fmt.Errorf("load or save today's competency: %w", err)
	}
	_, err = fmt.Fprintf(out, "Today, I challenge you to improve on %s.\n", choice)
	return err
}

func readChoice(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	choice := strings.TrimSuffix(string(data), "\n")
	if !slices.Contains(competencies, choice) {
		return "", errors.New("saved competency is invalid")
	}
	return choice, nil
}

func createChoice(path string) (string, error) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	index, err := rand.Int(rand.Reader, big.NewInt(int64(len(competencies))))
	if err != nil {
		return "", err
	}
	file, err := os.CreateTemp(dir, ".choice-*")
	if err != nil {
		return "", err
	}
	defer os.Remove(file.Name())
	_, writeErr := fmt.Fprintln(file, competencies[index.Int64()])
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return "", err
	}
	// Publish a complete choice and preserve the winner if two runs overlap.
	if err := os.Link(file.Name(), path); err != nil && !errors.Is(err, os.ErrExist) {
		return "", err
	}
	return readChoice(path)
}
