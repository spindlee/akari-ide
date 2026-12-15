package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

type UserSettings struct {
	Theme      string          `json:"theme"`
	FontSize   int             `json:"fontSize"`
	WordWrap   bool            `json:"wordWrap"`
	Minimap    bool            `json:"minimap"`
	AutoSave   bool            `json:"autoSave"`
	Extensions map[string]bool `json:"extensions"`
}

func defaultSettings() UserSettings {
	return UserSettings{
		Theme: "dark", FontSize: 14, WordWrap: false,
		Minimap: true, Extensions: map[string]bool{},
	}
}

func settingsPath() (string, error) {
	config, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(config, "akari-ide", "settings.json"), nil
}

func (a *App) GetSettings() (UserSettings, error) {
	path, err := settingsPath()
	if err != nil {
		return UserSettings{}, err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return defaultSettings(), nil
	}
	if err != nil {
		return UserSettings{}, err
	}
	settings := defaultSettings()
	if err := json.Unmarshal(data, &settings); err != nil {
		return UserSettings{}, err
	}
	if settings.Theme != "dark" && settings.Theme != "light" {
		settings.Theme = "dark"
	}
	if settings.FontSize < 10 || settings.FontSize > 32 {
		settings.FontSize = 14
	}
	if settings.Extensions == nil {
		settings.Extensions = map[string]bool{}
	}
	return settings, nil
}

func (a *App) SaveSettings(settings UserSettings) error {
	if settings.Theme != "dark" && settings.Theme != "light" {
		return errors.New("theme must be dark or light")
	}
	if settings.FontSize < 10 || settings.FontSize > 32 {
		return errors.New("font size must be between 10 and 32")
	}
	if settings.Extensions == nil {
		settings.Extensions = map[string]bool{}
	}
	path, err := settingsPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}
