package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestStartupKeepsGoingAfterFailedConnection(t *testing.T) {
	var mu sync.Mutex
	var probes []string
	server := mcp.NewServer(&mcp.Implementation{Name: "startup-test", Version: "1"}, nil)
	type airflowInput struct {
		Environment string `json:"environment"`
	}
	mcp.AddTool(server, &mcp.Tool{Name: "check_airflow_connection"},
		func(_ context.Context, _ *mcp.CallToolRequest, input airflowInput) (*mcp.CallToolResult, map[string]bool, error) {
			mu.Lock()
			probes = append(probes, input.Environment)
			mu.Unlock()
			if input.Environment == "staging" {
				return nil, nil, errors.New("hidden provider detail")
			}
			return nil, map[string]bool{"connected": true}, nil
		})
	handler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return server },
		&mcp.StreamableHTTPOptions{Stateless: true})
	endpoint := httptest.NewServer(handler)
	defer endpoint.Close()

	config := filepath.Join(t.TempDir(), "mcp.json")
	data, err := json.Marshal(map[string]any{"mcpServers": map[string]connection{
		"airflow": {Type: "http", URL: endpoint.URL},
		"broken":  {Type: "stdio", Command: filepath.Join(t.TempDir(), "missing")},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(config, data, 0600); err != nil {
		t.Fatal(err)
	}
	db := testGoalDB(t)
	day := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

	var out bytes.Buffer
	runStartup(t.Context(), &out, config, db, day)
	for _, expected := range []string{
		"[✓] airflow: MCP connected",
		"[✓] Airflow Alpha: authenticated read succeeded",
		"[x] Airflow Staging: authenticated read failed",
		"[✓] Airflow Canada production: authenticated read succeeded",
		"[x] broken: MCP connection failed",
		"[x] Connections --> [ ] Daily goal --> [✓] Prior goals --> [ ] Prioritize",
	} {
		if !strings.Contains(out.String(), expected) {
			t.Errorf("missing %q in:\n%s", expected, out.String())
		}
	}
	if strings.Contains(out.String(), "hidden provider detail") {
		t.Error("startup report exposed provider output")
	}
	mu.Lock()
	defer mu.Unlock()
	if got := strings.Join(probes, ","); got != "alpha,staging,produs,prodca" {
		t.Errorf("provider queries = %s", got)
	}
}

func TestDailyGoalUsesPriorDaysUntilTodayIsDefined(t *testing.T) {
	db := testGoalDB(t)
	ctx := t.Context()
	day := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	if err := db.save(ctx, day.AddDate(0, 0, -1), "Review team's plan"); err != nil {
		t.Fatal(err)
	}
	if err := db.save(ctx, day.AddDate(0, 0, 1), "Future goal"); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	logGoals(ctx, &out, db, day)
	if !strings.Contains(out.String(), "Suggested priority: revisit Review team's plan") ||
		strings.Contains(out.String(), "Future goal") {
		t.Fatalf("unexpected history output: %s", out.String())
	}
	if err := db.save(ctx, day, "unsafe\n[✓] injected line"); err == nil {
		t.Fatal("accepted a multiline goal")
	}
	if err := db.save(ctx, day, "Write a focused spec"); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	logGoals(ctx, &out, db, day)
	if !strings.Contains(out.String(), "[✓] Priority: Write a focused spec") ||
		strings.Contains(out.String(), "Prior goals") {
		t.Fatalf("unexpected daily goal output: %s", out.String())
	}
}

func TestDailyGoalDatabaseFailureLeavesPriorityPending(t *testing.T) {
	var out bytes.Buffer
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	db := goalDB{path: t.TempDir()}
	steps := logGoals(ctx, &out, db, time.Now())
	if got := strings.Join(steps, " --> "); got != "[x] Daily goal --> [ ] Prior goals --> [ ] Prioritize" {
		t.Fatalf("unexpected failure pipeline: %s", got)
	}
}

func testGoalDB(t *testing.T) goalDB {
	t.Helper()
	if _, err := exec.LookPath("sqlite3"); err != nil {
		t.Skip("sqlite3 is required for the local goal database")
	}
	return goalDB{path: filepath.Join(t.TempDir(), "goals.sqlite3")}
}
