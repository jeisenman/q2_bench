package main

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jeisenman/q2_bench/serrconfig"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// TestInstalledPluginTransport checks the installed manifest and a fresh launcher.
func TestInstalledPluginTransport(t *testing.T) {
	plugin := os.Getenv("SERR_INSTALLED_PLUGIN_ROOT")
	if plugin == "" {
		t.Skip("set SERR_INSTALLED_PLUGIN_ROOT to check a local Codex plugin installation")
	}
	data, err := os.ReadFile(filepath.Join(plugin, "mcp.json"))
	if err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		Servers map[string]struct {
			Command string            `json:"command"`
			Args    []string          `json:"args"`
			Env     map[string]string `json:"env"`
		} `json:"mcpServers"`
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatal(err)
	}
	transport, ok := manifest.Servers["serr"]
	if !ok {
		t.Fatal("installed plugin has no SERR MCP declaration")
	}
	args := make([]string, len(transport.Args))
	for i, arg := range transport.Args {
		args[i] = strings.ReplaceAll(arg, "${PLUGIN_ROOT}", plugin)
	}
	rootData, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		t.Fatal(err)
	}
	root := strings.TrimSpace(string(rootData))
	command := exec.Command(transport.Command, args...)
	command.Dir = root
	command.Env = os.Environ()
	for key, value := range transport.Env {
		command.Env = append(command.Env, key+"="+value)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	client := mcp.NewClient(&mcp.Implementation{Name: "installed-test", Version: "1"}, nil)
	session, err := client.Connect(ctx, &mcp.CommandTransport{Command: command}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "get_model_config", Arguments: map[string]any{}})
	if err != nil || result.IsError {
		t.Fatalf("installed lookup failed: %#v %v", result, err)
	}
	encoded, err := json.Marshal(result.StructuredContent)
	if err != nil {
		t.Fatal(err)
	}
	var actual serrconfig.Config
	if err := json.Unmarshal(encoded, &actual); err != nil {
		t.Fatal(err)
	}
	expected, err := serrconfig.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(actual, expected) {
		t.Fatal("installed plugin returned settings that differ from native files")
	}
	t.Logf("Fresh installed launcher returned direction=%s/%s, workhorse=%s/%s, courier=%s/%s", actual.Direction.Model, actual.Direction.ReasoningEffort, actual.Workhorse.Model, actual.Workhorse.ReasoningEffort, actual.Courier.Model, actual.Courier.ReasoningEffort)
}

func TestLauncherRejectsUnrelatedCheckout(t *testing.T) {
	rootData, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		t.Fatal(err)
	}
	launcher := filepath.Join(strings.TrimSpace(string(rootData)), "plugins", "serr", "launch-mcp")
	unrelated := t.TempDir()
	if out, err := exec.Command("git", "-C", unrelated, "init", "--quiet").CombinedOutput(); err != nil {
		t.Fatalf("init: %s", out)
	}
	if err := os.WriteFile(filepath.Join(unrelated, "go.mod"), []byte("module example.com/unrelated\n\ngo 1.25\n"), 0600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", launcher)
	cmd.Dir = unrelated
	output, err := cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(output), "requires the qtwo_bench Go module") {
		t.Fatalf("unrelated checkout accepted: %s %v", output, err)
	}
}
