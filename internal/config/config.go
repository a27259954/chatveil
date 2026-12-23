// Package config reads and writes %APPDATA%/chatveil/config.json.
package config

import (
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"

	"github.com/a27259954/chatveil/internal/lang"
)

type Window struct {
	X      int `json:"x"`
	Y      int `json:"y"`
	Width  int `json:"width"`
	Height int `json:"height"`
}

type Config struct {
	Channel  string `json:"channel"`
	Hotkey   string `json:"hotkey"`
	Language string `json:"language"` // lang.Auto or a supported language

	// Look
	FontFamily   string  `json:"fontFamily"` // empty: system default
	FontSize     int     `json:"fontSize"`
	TextColor    string  `json:"textColor"`
	BgColor      string  `json:"bgColor"`
	OutlineColor string  `json:"outlineColor"`
	OutlineWidth float64 `json:"outlineWidth"`
	Spacing      int     `json:"spacing"`

	// Messages
	AnimatedEmotes bool `json:"animatedEmotes"`
	ShowTimestamps bool `json:"showTimestamps"`
	ShowBadges     bool `json:"showBadges"`

	Opacity int `json:"opacity"` // background strength in click-through mode, in percent

	// Top bar, in both normal and click-through mode
	ShowName    bool `json:"showName"`
	ShowViewers bool `json:"showViewers"`
	ShowUptime  bool `json:"showUptime"`
	ShowSources bool `json:"showSources"`

	Window Window `json:"window"`
}

func Default() Config {
	return Config{
		Hotkey:         "ctrl+shift+f8",
		Language:       lang.Auto,
		FontSize:       20,
		TextColor:      "#ededf0",
		BgColor:        "#141418",
		OutlineColor:   "#000000",
		OutlineWidth:   1,
		Spacing:        2,
		Opacity:        40,
		ShowTimestamps: true,
		AnimatedEmotes: true,
		ShowBadges:     true,
		ShowName:       true,
		ShowViewers:    true,
		ShowUptime:     true,
		ShowSources:    true,
		Window:         Window{Width: 400, Height: 640},
	}
}

func Path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "chatveil", "config.json"), nil
}

// Load falls back to the defaults if the file is missing or damaged. A damaged
// file is kept as a backup.
func Load(path string) Config {
	cfg := Default()
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return cfg
	}
	if err == nil {
		err = json.Unmarshal(raw, &cfg)
	}
	if err != nil {
		slog.Warn("config unreadable, using defaults", "error", err)
		_ = os.WriteFile(path+".corrupted", raw, 0o600)
		return Default()
	}
	return cfg.Normalized()
}

var validColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// Normalized replaces malformed values and clamps the ones out of range.
func (c Config) Normalized() Config {
	def := Default()
	for _, p := range []struct {
		value    *string
		fallback string
	}{{&c.TextColor, def.TextColor}, {&c.BgColor, def.BgColor}, {&c.OutlineColor, def.OutlineColor}} {
		if !validColor.MatchString(*p.value) {
			*p.value = p.fallback
		}
	}
	if !lang.Valid(c.Language) {
		c.Language = def.Language
	}
	c.OutlineWidth = min(max(c.OutlineWidth, 0), 3)
	c.Spacing = min(max(c.Spacing, 0), 16)
	c.FontSize = min(max(c.FontSize, 10), 40)
	c.Opacity = min(max(c.Opacity, 0), 100)
	return c
}

// Save writes a temporary file first, so an interruption cannot damage the
// existing settings.
func Save(path string, cfg Config) error {
	raw, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
