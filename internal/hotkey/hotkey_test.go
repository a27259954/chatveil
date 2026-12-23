package hotkey

import (
	"testing"

	"golang.design/x/hotkey"
)

func TestParse(t *testing.T) {
	for combo, want := range map[string]hotkey.Key{
		"ctrl+shift+f8": hotkey.KeyF8, "alt+a": hotkey.KeyA, "ctrl+0": hotkey.Key0,
		"ctrl+numpad9": 0x69, "ctrl+arrowup": hotkey.KeyUp, "ctrl+backquote": 0xC0,
		// Without a modifier the key would be taken from every other program.
		"f8": 0, "ctrl": 0, "ctrl+": 0, "ctrl+f25": 0, "hyper+a": 0, "": 0,
	} {
		mods, key, err := parse(combo)
		if key != want || (err == nil) != (want != 0) || (err == nil && len(mods) == 0) {
			t.Errorf("parse(%q) = %v, %#x, %v", combo, mods, key, err)
		}
	}
}
