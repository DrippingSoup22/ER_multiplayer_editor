package ui

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
)

// Settings is what the player can adjust, kept as JSON in the user's config
// folder. It is written the moment a setting changes: there is no Save button
// on the Settings page.
type Settings struct {
	Theme      string `json:"theme"`       // a key of themeKeys
	Font       string `json:"font"`        // a key of fontKeys
	FullScreen bool   `json:"full_screen"` // the window fills the screen
}

func defaultSettings() Settings {
	return Settings{Theme: "spirit", Font: "lora", FullScreen: true}
}

// normalize replaces an unknown value, from an older build or a hand edit, by
// its default.
func (s Settings) normalize() Settings {
	if !slices.Contains(themeKeys, s.Theme) {
		s.Theme = defaultSettings().Theme
	}
	if !slices.Contains(fontKeys, s.Font) {
		s.Font = defaultSettings().Font
	}
	return s
}

// configPath is the settings file: <user config dir>/er_multiplayer_editor/config.json.
func configPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "er_multiplayer_editor", "config.json"), nil
}

// loadSettings reads the settings, starting from the defaults, so a field the
// file lacks keeps its default. A missing or broken file gives the defaults.
func loadSettings() Settings {
	path, err := configPath()
	if err != nil {
		return defaultSettings()
	}
	body, err := os.ReadFile(path)
	if err != nil {
		return defaultSettings()
	}
	s := defaultSettings()
	if err := json.Unmarshal(body, &s); err != nil {
		return defaultSettings()
	}
	return s.normalize()
}

// save writes the settings through a temporary file, so an interrupted write
// leaves the previous ones.
func (s Settings) save() error {
	path, err := configPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	body, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(body, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
