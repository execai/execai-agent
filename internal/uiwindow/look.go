package uiwindow

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Look — how the panel looks: the last choice made in any of its windows.
// Every folder has a window profile of its own, and with it a browser
// storage of its own, so this file is what carries the choice to the window
// of another folder. "" — not chosen. Like the rest of the ui folder it is
// this computer's only.
type Look struct {
	Skin  string `json:"skin,omitempty"`
	Theme string `json:"theme,omitempty"`
	Side  string `json:"side,omitempty"` // the sidebar: "on", "off"
}

func lookFile(configDir string) string { return filepath.Join(configDir, "ui", "look.json") }

// LoadLook — the zero Look when nothing was chosen or the file is broken.
func LoadLook(configDir string) Look {
	var l Look
	data, err := os.ReadFile(lookFile(configDir))
	if err != nil || json.Unmarshal(data, &l) != nil {
		return Look{}
	}
	return l
}

// SaveLook replaces the choice.
func SaveLook(configDir string, l Look) error {
	if err := os.MkdirAll(filepath.Join(configDir, "ui"), 0o700); err != nil {
		return err
	}
	data, err := json.Marshal(l)
	if err != nil {
		return err
	}
	return writeAtomic(lookFile(configDir), data, 0o600)
}
