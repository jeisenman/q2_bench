package serrconfig

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".codex", "agents"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"config.toml", "agents/workhorse.toml", "agents/courier.toml"} {
		if err := os.WriteFile(filepath.Join(root, ".codex", file), []byte("model = 'test-model'\nmodel_reasoning_effort = 'high'\nsecret = 'do-not-expose'\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestLoadNativeRoleSettings(t *testing.T) {
	root := fixture(t)
	config, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	want := Role{Model: "test-model", ReasoningEffort: "high"}
	if config.Direction != want || config.Workhorse != want || config.Courier != want {
		t.Fatalf("unexpected config %#v", config)
	}
	if err := os.WriteFile(filepath.Join(root, ".codex", "agents", "courier.toml"), []byte("model='changed'\nmodel_reasoning_effort='low'"), 0600); err != nil {
		t.Fatal(err)
	}
	updated, err := Load(root)
	if err != nil || updated.Courier.Model != "changed" || updated.Direction != want {
		t.Fatalf("settings were not read afresh: %#v %v", updated, err)
	}
}

func TestLoadFailsClosed(t *testing.T) {
	for _, test := range []struct{ name, data string }{
		{"invalid TOML", "model = 'unfinished"},
		{"missing model", "model_reasoning_effort = 'low'"},
		{"missing effort", "model = 'test'"},
		{"unknown effort", "model = 'test'\nmodel_reasoning_effort='secret-unsupported'"},
		{"invalid model", "model = 'contains spaces'\nmodel_reasoning_effort='low'"},
	} {
		t.Run(test.name, func(t *testing.T) {
			root := fixture(t)
			if err := os.WriteFile(filepath.Join(root, ".codex", "agents", "courier.toml"), []byte(test.data), 0600); err != nil {
				t.Fatal(err)
			}
			config, err := Load(root)
			if err == nil || config != (Config{}) {
				t.Fatalf("invalid settings were accepted: %#v", config)
			}
			if strings.Contains(err.Error(), "secret-") {
				t.Fatal("configuration value leaked in error")
			}
		})
	}
	if _, err := Load(""); err == nil {
		t.Fatal("empty workspace was accepted")
	}
	if _, err := Load(t.TempDir()); err == nil {
		t.Fatal("missing settings were accepted")
	}
}
