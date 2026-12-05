package prefs

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

// Prefs is the small set of choices remembered between sessions.
type Prefs struct {
	OpenAfterExport bool   `json:"openAfterExport"`
	LastOutput      string `json:"lastOutput"`
}

// Default turns the open-folder switch on.
func Default() Prefs {
	return Prefs{OpenAfterExport: true}
}

// File is the settings path under the user config directory.
func File() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "jiugongge", "settings.json"), nil
}

// Load reads prefs. A missing file returns Default and a nil error.
func Load(path string) (Prefs, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Default(), nil
		}
		return Default(), err
	}
	p := Default()
	if err := json.Unmarshal(b, &p); err != nil {
		return Default(), err
	}
	return p, nil
}

// Save writes prefs, creating the parent directory if needed.
func Save(path string, p Prefs) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	return os.WriteFile(path, b, 0o644)
}
