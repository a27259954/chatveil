package config

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestLoadKeepsOldSettingsAndFillsNewOnes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	old := `{"channel":"foo","fontSize":20,"textColor":"red;}","language":"xx","outlineWidth":99,"shadow":999,"shadowColor":"red","window":{"width":602,"height":1034}}`
	if err := os.WriteFile(path, []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	c := Load(path)
	if c.Channel != "foo" || c.FontSize != 20 || c.Window.Width != 602 {
		t.Fatalf("old values lost: %+v", c)
	}
	if !c.ShowName || !c.ShowBadges || c.BgColor != Default().BgColor || c.OutlineOpacity != 100 || c.Language != "auto" {
		t.Fatalf("new fields not defaulted: %+v", c)
	}
	if c.TextColor != Default().TextColor || c.OutlineWidth != 3 || c.Shadow != 100 || c.ShadowColor != "#000000" {
		t.Fatalf("bad values not normalized: %+v", c)
	}
	if err := Save(path, c); err != nil || !reflect.DeepEqual(Load(path), c) {
		t.Fatalf("round trip failed: %v", err)
	}
}

func TestLoadCorrupted(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	_ = os.WriteFile(path, []byte("{oops"), 0o600)
	if !reflect.DeepEqual(Load(path), Default()) {
		t.Fatal("expected defaults")
	}
	if _, err := os.Stat(path + ".corrupted"); err != nil {
		t.Fatal("no backup")
	}
}

func TestOverlaysNormalized(t *testing.T) {
	c := Default()
	c.Overlays = []Overlay{
		{ID: "a", URL: "https://www.example.com/alerts?token=secret", Volume: 300, PageWidth: 5},
		{ID: "a", URL: "https://example.com/same-id"},
		{ID: "b", URL: "javascript:alert(1)"},
		{ID: "c", URL: "file:///C:/x"},
	}
	got := c.Normalized().Overlays
	if len(got) != 1 {
		t.Fatalf("got %d overlays: %+v", len(got), got)
	}
	if o := got[0]; o.Volume != 100 || o.PageWidth != 200 || o.Window.Width == 0 || o.Name() != "example.com" {
		t.Fatalf("not normalized: %+v", o)
	}
	if (Config{}).Normalized().Overlays == nil {
		t.Fatal("the list must not be nil")
	}
}
