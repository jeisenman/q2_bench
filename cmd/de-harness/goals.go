package main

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
	"unicode"
)

const goalSchema = `
CREATE TABLE IF NOT EXISTS daily_goals (
	day TEXT PRIMARY KEY,
	goal TEXT NOT NULL
) WITHOUT ROWID;
`

type dailyGoal struct {
	Day  string `json:"day"`
	Goal string `json:"goal"`
}

type goalDB struct {
	path string
}

func (db goalDB) run(ctx context.Context, statement string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	executable, err := exec.LookPath("sqlite3")
	if err != nil {
		return nil, errors.New("sqlite3 is unavailable")
	}
	path, err := filepath.Abs(db.path)
	if err != nil {
		return nil, errors.New("invalid daily goal database path")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, errors.New("cannot create the daily goal database directory")
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDONLY, 0600)
	if err != nil {
		return nil, errors.New("cannot open the daily goal database")
	}
	if err := file.Close(); err != nil {
		return nil, errors.New("cannot close the daily goal database")
	}
	command := exec.CommandContext(ctx, executable, "-batch", "-bail", "-init", os.DevNull, "-json", "-cmd", ".timeout 1000", path)
	command.Stdin = strings.NewReader(goalSchema + statement)
	command.Stderr = io.Discard
	output, err := command.Output()
	if err != nil {
		return nil, errors.New("daily goal database query failed")
	}
	return output, nil
}

func (db goalDB) save(ctx context.Context, day time.Time, value string) error {
	value = strings.TrimSpace(value)
	if !validGoal(value) {
		return errors.New("goal must be one line of 1 to 500 characters")
	}
	// Hex literals keep user text out of the SQL grammar.
	literal := "CAST(X'" + hex.EncodeToString([]byte(value)) + "' AS TEXT)"
	_, err := db.run(ctx, fmt.Sprintf(`
INSERT INTO daily_goals (day, goal) VALUES ('%s', %s)
ON CONFLICT(day) DO UPDATE SET goal = excluded.goal;
`, day.Format(time.DateOnly), literal))
	return err
}

func validGoal(value string) bool {
	count := 0
	for _, character := range value {
		if unicode.IsControl(character) || unicode.Is(unicode.Cf, character) ||
			unicode.Is(unicode.Zl, character) || unicode.Is(unicode.Zp, character) {
			return false
		}
		count++
	}
	return count > 0 && count <= 500
}

func (db goalDB) read(ctx context.Context, day time.Time, prior bool) ([]dailyGoal, error) {
	const today = "SELECT day, goal FROM daily_goals WHERE day = '%s';"
	const history = "SELECT day, goal FROM daily_goals WHERE day < '%s' ORDER BY day DESC LIMIT 5;"
	query := today
	if prior {
		query = history
	}
	output, err := db.run(ctx, fmt.Sprintf(query, day.Format(time.DateOnly)))
	if err != nil || len(output) == 0 {
		return nil, err
	}
	var rows []dailyGoal
	if err := json.Unmarshal(output, &rows); err != nil {
		return nil, errors.New("daily goal database returned unreadable results")
	}
	for _, row := range rows {
		if _, err := time.Parse(time.DateOnly, row.Day); err != nil || !validGoal(row.Goal) {
			return nil, errors.New("daily goal database contains an invalid record")
		}
	}
	return rows, nil
}

func logGoals(ctx context.Context, out io.Writer, db goalDB, day time.Time) []string {
	today, err := db.read(ctx, day, false)
	if err != nil {
		fmt.Fprintf(out, "[x] Daily goal: %s\n", err)
		return []string{"[x] Daily goal", "[ ] Prior goals", "[ ] Prioritize"}
	}
	if len(today) > 0 {
		fmt.Fprintf(out, "[✓] Daily goal: %s\n[✓] Priority: %s\n", today[0].Day, today[0].Goal)
		return []string{"[✓] Daily goal", "[✓] Prioritize"}
	}

	fmt.Fprintf(out, "[ ] Daily goal: none for %s\n", day.Format(time.DateOnly))
	prior, err := db.read(ctx, day, true)
	if err != nil {
		fmt.Fprintf(out, "[x] Prior goals: %s\n", err)
		return []string{"[ ] Daily goal", "[x] Prior goals", "[ ] Prioritize"}
	}
	if len(prior) == 0 {
		fmt.Fprintln(out, "[✓] Prior goals: no earlier goals found")
		fmt.Fprintln(out, "[ ] Prioritize: choose one goal for today")
		return []string{"[ ] Daily goal", "[✓] Prior goals", "[ ] Prioritize"}
	}
	fmt.Fprintln(out, "[✓] Prior goals (most recent first)")
	for _, goal := range prior {
		fmt.Fprintf(out, "    %s  %s\n", goal.Day, goal.Goal)
	}
	fmt.Fprintf(out, "[✓] Suggested priority: revisit %s\n", prior[0].Goal)
	return []string{"[ ] Daily goal", "[✓] Prior goals", "[✓] Suggest priority"}
}
