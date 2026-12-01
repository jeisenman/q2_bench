package main

import (
	"errors"
	"path/filepath"
	"strings"
)

type dailyRPC struct {
	*appServer
	home string
}

func (c *dailyRPC) assignLegacyChat(id, cwd string) error {
	chat, err := c.readChat(id)
	if err != nil {
		return err
	}
	if chat.Project != "" {
		return nil
	}
	if chat.Workspace != cwd || strings.TrimSpace(chat.Title) == "" {
		return errors.New("only a named chat in this checkout can be assigned to its project")
	}
	project, err := c.project(cwd)
	if err != nil {
		return err
	}
	return c.request("thread/metadata/update", map[string]any{"threadId": id, "projectId": project}, nil, nil)
}

func (c *dailyRPC) project(cwd string) (string, error) {
	var page struct {
		Data []struct {
			ID    string
			Roots []struct{ Path string }
		}
		NextCursor *string
	}
	var cursor *string
	for range 20 {
		if err := c.request("project/list", map[string]any{"limit": 100, "cursor": cursor}, &page, nil); err != nil {
			return "", err
		}
		for _, project := range page.Data {
			for _, root := range project.Roots {
				if root.Path == cwd {
					return project.ID, nil
				}
			}
		}
		if page.NextCursor == nil {
			return "", errors.New("save this qtwo_bench checkout as a Codex project before opening its daily chat")
		}
		cursor = page.NextCursor
	}
	return "", errors.New("project lookup exceeded its page limit")
}

func (c *dailyRPC) readChat(id string) (dailyChat, error) {
	var result struct {
		Thread struct {
			ID, Name, Cwd, ProjectID string
			Ephemeral                bool
		}
	}
	if err := c.request("thread/read", map[string]any{"threadId": id, "includeTurns": false}, &result, nil); err != nil {
		return dailyChat{}, errors.New("cannot read the saved daily chat; verify it in Codex before binding it")
	}
	var active struct{ Data []struct{ ID string } }
	if err := c.request("thread/list", map[string]any{"includedThreadIds": []string{id}, "archived": false, "limit": 1}, &active, nil); err != nil {
		return dailyChat{}, err
	}
	if len(active.Data) != 1 || active.Data[0].ID != id || result.Thread.ID != id || result.Thread.Ephemeral {
		return dailyChat{}, errors.New("daily chat must exist, be durable, and be unarchived")
	}
	return dailyChat{ID: id, Title: result.Thread.Name, Project: result.Thread.ProjectID, Workspace: result.Thread.Cwd}, nil
}

func (c *dailyRPC) findChat(cwd, title string) (dailyChat, bool, error) {
	var page struct {
		Data       []struct{ ID, Name string }
		NextCursor *string
	}
	if err := c.request("thread/list", map[string]any{"cwd": cwd, "searchTerm": title, "limit": 100, "archived": false}, &page, nil); err != nil {
		return dailyChat{}, false, err
	}
	if page.NextCursor != nil {
		return dailyChat{}, false, errors.New("daily chat search is incomplete; bind the intended chat explicitly")
	}
	id := ""
	for _, chat := range page.Data {
		if chat.Name == title {
			if id != "" {
				return dailyChat{}, false, errors.New("multiple daily chats have this name; bind the intended chat explicitly")
			}
			id = chat.ID
		}
	}
	if id == "" {
		return dailyChat{}, false, nil
	}
	chat, err := c.readChat(id)
	return chat, true, err
}

func (c *dailyRPC) createChat(cwd, project, title string) (dailyChat, error) {
	var result struct{ Thread struct{ ID string } }
	if err := c.request("thread/start", map[string]any{"cwd": cwd, "projectId": project, "ephemeral": false}, &result, nil); err != nil {
		return dailyChat{}, err
	}
	if result.Thread.ID == "" {
		return dailyChat{}, errors.New("Codex did not confirm daily chat creation")
	}
	if err := c.request("thread/name/set", map[string]any{"threadId": result.Thread.ID, "name": title}, nil, nil); err != nil {
		return dailyChat{}, err
	}
	date := strings.TrimPrefix(title, "qtwo_bench — ")
	link := filepath.Join(c.home, "career-competency", "daily-runs", date+".md")
	prompt := "This is the qtwo_bench daily chat for " + date + ". Career challenge and reflection runs are linked in [Daily career runs](" + link + "). The file is updated when those runs complete. Reply with that link only. Do not run tools or start other work."
	if _, err := c.runJob(result.Thread.ID, savedJob{Prompt: prompt}); err != nil {
		return dailyChat{}, errors.New("daily chat was created but its opening message did not complete; inspect it before opening again")
	}
	return c.readChat(result.Thread.ID)
}
