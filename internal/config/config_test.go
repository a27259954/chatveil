package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadKeepsOldSettingsAndFillsNewOnes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	old := `{"channel":"foo","fontSize":20,"textColor":"red;}","language":"xx","outlineWidth":99,"window":{"width":602,"height":1034}}`
	if err := os.WriteFile(path, []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	c := Load(path)
	if c.Channel != "foo" || c.FontSize != 20 || c.Window.Width != 602 {
		t.Fatalf("old values lost: %+v", c)
	}
	if !c.ShowName || !c.ShowBadges || c.BgColor != Default().BgColor || c.Language != "auto" {
		t.Fatalf("new fields not defaulted: %+v", c)
	}
	if c.TextColor != Default().TextColor || c.OutlineWidth != 3 {
		t.Fatalf("bad values not normalized: %+v", c)
	}
	if err := Save(path, c); err != nil || Load(path) != c {
		t.Fatalf("round trip failed: %v", err)
	}
}

func TestLoadCorrupted(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	_ = os.WriteFile(path, []byte("{oops"), 0o600)
	if Load(path) != Default() {
		t.Fatal("expected defaults")
	}
	if _, err := os.Stat(path + ".corrupted"); err != nil {
		t.Fatal("no backup")
	}
}
