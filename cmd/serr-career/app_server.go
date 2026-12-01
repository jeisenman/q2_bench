package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
)

type rpcMessage struct {
	ID     int             `json:"id,omitempty"`
	Method string          `json:"method,omitempty"`
	Params json.RawMessage `json:"params,omitempty"`
	Result json.RawMessage `json:"result,omitempty"`
	Error  json.RawMessage `json:"error,omitempty"`
}

type appServer struct {
	command *exec.Cmd
	input   io.WriteCloser
	output  *bufio.Scanner
	nextID  int
}

func startAppServer(ctx context.Context, binary string) (*appServer, error) {
	command := exec.CommandContext(ctx, binary, "-c", serrPluginConfig, "app-server", "--stdio")
	stdin, err := command.StdinPipe()
	if err != nil {
		return nil, errors.New("cannot open Codex app-server input")
	}
	stdout, err := command.StdoutPipe()
	if err != nil {
		_ = stdin.Close()
		return nil, errors.New("cannot open Codex app-server output")
	}
	if err := command.Start(); err != nil {
		_ = stdin.Close()
		_ = stdout.Close()
		return nil, errors.New("cannot start Codex app-server")
	}
	client := &appServer{command: command, input: stdin, output: bufio.NewScanner(stdout)}
	client.output.Buffer(make([]byte, 4096), 8<<20)
	if err := client.request("initialize", map[string]any{
		"clientInfo":   map[string]string{"name": "qtwo-bench-serr", "version": "1.0.0"},
		"capabilities": map[string]bool{"experimentalApi": true},
	}, nil, nil); err != nil {
		client.close()
		return nil, err
	}
	if err := client.send(rpcMessage{Method: "initialized"}); err != nil {
		client.close()
		return nil, err
	}
	return client, nil
}

func (c *appServer) close() {
	_ = c.input.Close()
	_ = c.command.Process.Kill()
	_ = c.command.Wait()
}

func (c *appServer) send(message rpcMessage) error {
	if err := json.NewEncoder(c.input).Encode(message); err != nil {
		return errors.New("cannot write to Codex app-server")
	}
	return nil
}

func (c *appServer) receive() (rpcMessage, error) {
	var message rpcMessage
	if !c.output.Scan() {
		return message, errors.New("Codex app-server stopped responding")
	}
	if err := json.Unmarshal(c.output.Bytes(), &message); err != nil {
		return message, errors.New("Codex app-server returned an invalid message")
	}
	if message.ID != 0 && message.Method != "" {
		return message, errors.New("Codex app-server requires an interactive action")
	}
	return message, nil
}

func (c *appServer) request(method string, params any, result any, notify func(rpcMessage)) error {
	payload, err := json.Marshal(params)
	if err != nil {
		return err
	}
	c.nextID++
	if err := c.send(rpcMessage{ID: c.nextID, Method: method, Params: payload}); err != nil {
		return err
	}
	for {
		message, err := c.receive()
		if err != nil {
			return err
		}
		if message.ID == c.nextID {
			if len(message.Error) != 0 && string(message.Error) != "null" {
				var detail struct{ Message string }
				if method == "thread/resume" && json.Unmarshal(message.Error, &detail) == nil && strings.Contains(detail.Message, "already has an active writer") {
					return errors.New("another Codex client owns this chat; use the desktop bridge for an open desktop chat")
				}
				return fmt.Errorf("Codex app-server rejected %s", method)
			}
			if result != nil && json.Unmarshal(message.Result, result) != nil {
				return fmt.Errorf("Codex app-server returned an invalid result for %s", method)
			}
			return nil
		}
		if notify != nil {
			notify(message)
		}
	}
}

func (c *appServer) resume(thread string) error {
	var result struct {
		Thread struct {
			ID     string
			Status struct{ Type string }
		}
	}
	if err := c.request("thread/resume", map[string]any{"threadId": thread, "excludeTurns": true}, &result, nil); err != nil {
		return err
	}
	if result.Thread.ID != thread || result.Thread.Status.Type != "idle" {
		return errors.New("the requested Codex chat must be idle before starting the jobs")
	}
	return nil
}

type turnProgress struct {
	status  string
	replies []string
}

func (c *appServer) runJob(thread string, job savedJob) (string, error) {
	turns := make(map[string]*turnProgress)
	notify := func(message rpcMessage) { recordTurnProgress(turns, thread, message) }
	var result struct{ Turn struct{ ID string } }
	params := map[string]any{
		"threadId": thread,
		"input":    []map[string]any{{"type": "text", "text": job.Prompt, "text_elements": []any{}}},
	}
	if job.Model != "" {
		params["model"] = job.Model
	}
	if job.Effort != "" {
		params["effort"] = job.Effort
	}
	if err := c.request("turn/start", params, &result, notify); err != nil {
		return "", err
	}
	if result.Turn.ID == "" {
		return "", errors.New("Codex app-server did not confirm the job started")
	}
	for {
		progress := turns[result.Turn.ID]
		if progress != nil && progress.status != "" {
			if progress.status == "completed" && len(progress.replies) == 1 {
				return progress.replies[0], nil
			}
			return "", errors.New("the job did not complete with one final reply")
		}
		message, err := c.receive()
		if err != nil {
			return "", err
		}
		notify(message)
	}
}

func recordTurnProgress(turns map[string]*turnProgress, thread string, message rpcMessage) {
	if message.Method != "item/completed" && message.Method != "turn/completed" {
		return
	}
	var event struct {
		ThreadID string
		TurnID   string
		Turn     struct{ ID, Status string }
		Item     struct{ Type, Text, Phase string }
	}
	if json.Unmarshal(message.Params, &event) != nil || event.ThreadID != thread {
		return
	}
	id := event.TurnID
	if message.Method == "turn/completed" {
		id = event.Turn.ID
	}
	if turns[id] == nil {
		turns[id] = &turnProgress{}
	}
	if message.Method == "turn/completed" {
		turns[id].status = event.Turn.Status
	}
	if event.Item.Type == "agentMessage" && (event.Item.Phase == "final_answer" || event.Item.Phase == "finalAnswer" || event.Item.Phase == "") {
		turns[id].replies = append(turns[id].replies, event.Item.Text)
	}
}
