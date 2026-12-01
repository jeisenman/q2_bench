// Package serrconfig reads the native Codex model settings used by SERR.
package serrconfig

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
)

// Role describes a configured model and its reasoning effort.
type Role struct {
	Model           string `json:"model" toml:"model"`
	ReasoningEffort string `json:"reasoning_effort" toml:"model_reasoning_effort"`
}

// Config contains the three SERR role settings from native Codex files.
type Config struct {
	Direction Role `json:"direction"`
	Workhorse Role `json:"workhorse"`
	Courier   Role `json:"courier"`
}

// Load reads role settings without exposing unrelated native configuration.
func Load(workspace string) (Config, error) {
	var config Config
	if strings.TrimSpace(workspace) == "" {
		return config, errors.New("SERR workspace is required")
	}
	for _, item := range []struct {
		name, path string
		role       *Role
	}{
		{"direction", "config.toml", &config.Direction},
		{"workhorse", filepath.Join("agents", "workhorse.toml"), &config.Workhorse},
		{"courier", filepath.Join("agents", "courier.toml"), &config.Courier},
	} {
		if _, err := toml.DecodeFile(filepath.Join(workspace, ".codex", item.path), item.role); err != nil {
			return Config{}, fmt.Errorf("cannot read native Codex %s settings; check .codex/%s", item.name, filepath.ToSlash(item.path))
		}
		role := item.role
		if role.Model == "" || strings.TrimSpace(role.Model) != role.Model || strings.ContainsAny(role.Model, "\r\n\t ") {
			return Config{}, fmt.Errorf("native Codex %s model must be a nonempty model identifier", item.name)
		}
		switch role.ReasoningEffort {
		case "none", "minimal", "low", "medium", "high", "xhigh", "max", "ultra":
		default:
			return Config{}, fmt.Errorf("native Codex %s model_reasoning_effort is missing or unsupported", item.name)
		}
	}
	return config, nil
}
