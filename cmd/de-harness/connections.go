package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"sync"
	"syscall"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type connection struct {
	Type    string            `json:"type"`
	Command string            `json:"command"`
	Args    []string          `json:"args"`
	Env     map[string]string `json:"env"`
	URL     string            `json:"url"`
}

type connectionCheck struct {
	name   string
	status string
	detail string
}

var connectionName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_. -]{0,79}$`)

func checkConnections(ctx context.Context, path string) ([]connectionCheck, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, errors.New("cannot open the MCP configuration")
	}
	defer file.Close()
	var config struct {
		Servers map[string]json.RawMessage `json:"mcpServers"`
	}
	decoder := json.NewDecoder(io.LimitReader(file, 1<<20))
	if err := decoder.Decode(&config); err != nil || len(config.Servers) == 0 {
		return nil, errors.New("no valid MCP connections configured")
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return nil, errors.New("invalid MCP configuration")
	}
	names := make([]string, 0, len(config.Servers))
	for name := range config.Servers {
		names = append(names, name)
	}
	slices.Sort(names)

	batches := make([][]connectionCheck, len(names))
	const maxParallel = 4
	slots := make(chan struct{}, maxParallel)
	var wait sync.WaitGroup
	for index, name := range names {
		wait.Go(func() {
			select {
			case slots <- struct{}{}:
				defer func() { <-slots }()
			case <-ctx.Done():
				batches[index] = []connectionCheck{{displayName(name), "[x]", "check canceled"}}
				return
			}
			batches[index] = checkConnection(ctx, name, config.Servers[name])
		})
	}
	wait.Wait()
	return slices.Concat(batches...), nil
}

func displayName(name string) string {
	if !connectionName.MatchString(name) {
		return "Invalid connection name"
	}
	return name
}

func checkConnection(parent context.Context, name string, raw json.RawMessage) []connectionCheck {
	result := connectionCheck{displayName(name), "[x]", "invalid connection configuration"}
	var target connection
	if !connectionName.MatchString(name) || json.Unmarshal(raw, &target) != nil {
		return []connectionCheck{result}
	}
	ctx, cancel := context.WithTimeout(parent, 22*time.Second)
	defer cancel()

	transport := target.transport(ctx)
	if transport == nil {
		return []connectionCheck{result}
	}
	client := mcp.NewClient(&mcp.Implementation{Name: "de-harness", Version: "1.0.0"}, nil)
	session, err := client.Connect(ctx, transport, nil)
	if err != nil {
		result.detail = probeFailure(ctx, "MCP connection failed")
		return []connectionCheck{result}
	}
	defer session.Close()
	tools, err := session.ListTools(ctx, nil)
	if err != nil {
		result.detail = probeFailure(ctx, "MCP tool listing failed")
		return []connectionCheck{result}
	}
	probes := providerProbes(name)
	detail := "MCP connected; provider access unverified"
	if len(probes) != 0 {
		detail = "MCP connected"
	}
	checks := []connectionCheck{{name, "[✓]", detail}}
	for _, probe := range probes {
		checks = append(checks, runProviderProbe(ctx, session, tools.Tools, probe))
	}
	return checks
}

func probeFailure(ctx context.Context, message string) string {
	switch ctx.Err() {
	case context.DeadlineExceeded:
		return "MCP check timed out"
	case context.Canceled:
		return "check canceled"
	default:
		return message
	}
}

func (target connection) transport(ctx context.Context) mcp.Transport {
	switch target.Type {
	case "", "stdio":
		if target.Command == "" || target.URL != "" {
			return nil
		}
		command := exec.CommandContext(ctx, target.Command, target.Args...)
		command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
		command.Cancel = func() error {
			err := syscall.Kill(-command.Process.Pid, syscall.SIGKILL)
			if errors.Is(err, syscall.ESRCH) {
				return os.ErrProcessDone
			}
			return err
		}
		command.Env = command.Environ()
		for key, value := range target.Env {
			command.Env = append(command.Env, key+"="+value)
		}
		command.Stderr = io.Discard
		return &mcp.CommandTransport{Command: command, TerminateDuration: 300 * time.Millisecond}
	case "http", "streamable-http":
		endpoint, err := url.Parse(target.URL)
		if err != nil || endpoint.Hostname() == "" || endpoint.User != nil ||
			(endpoint.Scheme != "http" && endpoint.Scheme != "https") || target.Command != "" {
			return nil
		}
		return &mcp.StreamableClientTransport{
			Endpoint: endpoint.String(), MaxRetries: -1, DisableStandaloneSSE: true,
			HTTPClient: &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			}},
		}
	default:
		return nil
	}
}

func logConnections(ctx context.Context, out io.Writer, path string) string {
	checks, err := checkConnections(ctx, path)
	if err != nil {
		fmt.Fprintf(out, "[x] Connections: %s\n", err)
		return "[x] Connections"
	}
	stage := "[✓] Connections"
	for _, check := range checks {
		fmt.Fprintf(out, "%s %s: %s\n", check.status, check.name, check.detail)
		if check.status == "[x]" {
			stage = "[x] Connections"
		}
	}
	return stage
}
