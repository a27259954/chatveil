// Package config reads and writes %APPDATA%/chatveil/config.json.
package config

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/a27259954/chatveil/internal/lang"
)

type Window struct {
	X      int `json:"x"`
	Y      int `json:"y"`
	Width  int `json:"width"`
	Height int `json:"height"`
}

// Overlay is a web page shown on top of the game, such as an alert box. Its URL
// usually contains a secret, so it must not appear in logs.
type Overlay struct {
	ID        string `json:"id"`
	Label     string `json:"label"` // chosen by the user; may be empty
	URL       string `json:"url"`
	On        bool   `json:"on"`
	Volume    int    `json:"volume"`    // in percent
	PageWidth int    `json:"pageWidth"` // the page is scaled from this to the window; 0: not scaled
	Window    Window `json:"window"`
}

// Name returns the label or else the host, which are safe to show.
func (o Overlay) Name() string {
	if o.Label != "" {
		return o.Label
	}
	u, err := url.Parse(o.URL)
	if err != nil {
		return ""
	}
	return strings.TrimPrefix(u.Hostname(), "www.")
}

type Config struct {
	Channel  string `json:"channel"`
	Hotkey   string `json:"hotkey"`
	Language string `json:"language"` // lang.Auto or a supported language

	// Look
	FontFamily     string  `json:"fontFamily"` // empty: system default
	FontSize       int     `json:"fontSize"`
	TextColor      string  `json:"textColor"`
	BgColor        string  `json:"bgColor"`
	OutlineColor   string  `json:"outlineColor"`
	OutlineWidth   float64 `json:"outlineWidth"`
	OutlineOpacity int     `json:"outlineOpacity"` // in percent
	ShadowColor    string  `json:"shadowColor"`
	Shadow         int     `json:"shadow"` // in percent; 0: none
	Spacing        int     `json:"spacing"`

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

	Overlays        []Overlay `json:"overlays"`        // front to back
	HideFromCapture bool      `json:"hideFromCapture"` // applies to the overlays

	Window Window `json:"window"`
}

// Overlay returns the overlay with this ID, or nil.
func (c *Config) Overlay(id string) *Overlay {
	for i := range c.Overlays {
		if c.Overlays[i].ID == id {
			return &c.Overlays[i]
		}
	}
	return nil
}

func Default() Config {
	return Config{
		Hotkey:          "ctrl+shift+f8",
		Language:        lang.Auto,
		FontSize:        18,
		TextColor:       "#ededf0",
		BgColor:         "#141418",
		OutlineColor:    "#000000",
		OutlineWidth:    1,
		OutlineOpacity:  100,
		ShadowColor:     "#000000",
		Spacing:         2,
		Opacity:         25,
		ShowTimestamps:  true,
		AnimatedEmotes:  true,
		ShowBadges:      true,
		ShowName:        true,
		ShowViewers:     true,
		ShowUptime:      true,
		ShowSources:     true,
		Overlays:        []Overlay{},
		HideFromCapture: true,
		Window:          Window{Width: 400, Height: 640},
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
	}{{&c.TextColor, def.TextColor}, {&c.BgColor, def.BgColor}, {&c.OutlineColor, def.OutlineColor}, {&c.ShadowColor, def.ShadowColor}} {
		if !validColor.MatchString(*p.value) {
			*p.value = p.fallback
		}
	}
	if !lang.Valid(c.Language) {
		c.Language = def.Language
	}
	c.OutlineWidth = min(max(c.OutlineWidth, 0), 3)
	c.OutlineOpacity = min(max(c.OutlineOpacity, 0), 100)
	c.Shadow = min(max(c.Shadow, 0), 100)
	c.Spacing = min(max(c.Spacing, 0), 16)
	c.FontSize = min(max(c.FontSize, 10), 40)
	c.Opacity = min(max(c.Opacity, 0), 100)
	c.Overlays = normalizedOverlays(c.Overlays)
	return c
}

func normalizedOverlays(list []Overlay) []Overlay {
	out := []Overlay{} // never nil, as the frontend expects a list
	seen := map[string]bool{}
	for _, o := range list {
		u, err := url.Parse(o.URL)
		if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || o.ID == "" || seen[o.ID] {
			continue
		}
		seen[o.ID] = true
		o.Volume = min(max(o.Volume, 0), 100)
		if o.PageWidth != 0 {
			o.PageWidth = min(max(o.PageWidth, 200), 4000)
		}
		if o.Window.Width < 100 || o.Window.Height < 50 || o.Window.Width > 8000 || o.Window.Height > 8000 {
			o.Window = Window{Width: 800, Height: 450}
		}
		out = append(out, o)
	}
	return out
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
