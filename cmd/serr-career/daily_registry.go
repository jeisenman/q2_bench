package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

type dailyRegistry struct {
	Version int                  `json:"version"`
	Chats   map[string]dailyChat `json:"chats"`
}

func loadDailyRegistry(dir string) (map[string]dailyChat, error) {
	data, err := os.ReadFile(filepath.Join(dir, "registry.json"))
	if errors.Is(err, os.ErrNotExist) {
		return make(map[string]dailyChat), nil
	}
	if err != nil {
		return nil, errors.New("cannot read daily chat registry")
	}
	var saved dailyRegistry
	if json.Unmarshal(data, &saved) != nil || saved.Version != 1 || saved.Chats == nil {
		return nil, errors.New("daily chat registry is invalid; restore its saved copy")
	}
	for date, chat := range saved.Chats {
		if _, err := time.Parse(time.DateOnly, date); err != nil || chat.ID == "" || chat.Title == "" || chat.Project == "" || !filepath.IsAbs(chat.Workspace) {
			return nil, errors.New("daily chat registry contains an invalid entry")
		}
	}
	return saved.Chats, nil
}

func saveDailyRegistry(dir string, chats map[string]dailyChat) error {
	data, err := json.MarshalIndent(dailyRegistry{Version: 1, Chats: chats}, "", "  ")
	if err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".registry-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, writeErr := file.Write(append(data, '\n'))
	syncErr := file.Sync()
	if err := errors.Join(writeErr, syncErr, file.Close()); err != nil {
		return err
	}
	return os.Rename(file.Name(), filepath.Join(dir, "registry.json"))
}
