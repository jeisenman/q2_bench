package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/jeisenman/q2_bench/serrconfig"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestModelConfigTool(t *testing.T) {
	workspace := t.TempDir()
	if err := os.MkdirAll(filepath.Join(workspace, ".codex", "agents"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"config.toml", "agents/workhorse.toml", "agents/courier.toml"} {
		if err := os.WriteFile(filepath.Join(workspace, ".codex", file), []byte("model='test-model'\nmodel_reasoning_effort='high'\nsecret='do-not-expose'"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	ctx := context.Background()
	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	serverSession, err := modelServer(workspace).Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer serverSession.Close()
	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil)
	session, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	listed, err := session.ListTools(ctx, nil)
	if err != nil || len(listed.Tools) != 1 || listed.Tools[0].Name != "get_model_config" || !listed.Tools[0].Annotations.ReadOnlyHint {
		t.Fatalf("unexpected tools: %#v %v", listed, err)
	}
	result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "get_model_config", Arguments: map[string]any{}})
	if err != nil || result.IsError {
		t.Fatalf("call failed: %#v %v", result, err)
	}
	payload, err := json.Marshal(result.StructuredContent)
	if err != nil {
		t.Fatal(err)
	}
	var config serrconfig.Config
	if err := json.Unmarshal(payload, &config); err != nil {
		t.Fatal(err)
	}
	if config.Direction.Model != "test-model" || config.Courier.ReasoningEffort != "high" {
		t.Fatalf("unexpected result: %s", payload)
	}
	if err := os.Remove(filepath.Join(workspace, ".codex", "agents", "courier.toml")); err != nil {
		t.Fatal(err)
	}
	failed, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "get_model_config", Arguments: map[string]any{}})
	if err != nil || !failed.IsError {
		t.Fatal("missing role config did not fail closed")
	}
}
