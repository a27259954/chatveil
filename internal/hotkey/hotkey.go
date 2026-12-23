// Package hotkey registers the global click-through shortcut.
package hotkey

import (
	"fmt"
	"strconv"
	"strings"

	"golang.design/x/hotkey"
)

var registered *hotkey.Hotkey

// Register replaces the current shortcut. An empty combo only removes it.
func Register(combo string, onPress func()) error {
	if registered != nil {
		_ = registered.Unregister()
		registered = nil
	}
	if combo == "" {
		return nil
	}
	mods, key, err := parse(combo)
	if err != nil {
		return err
	}
	hk := hotkey.New(mods, key)
	if err := hk.Register(); err != nil {
		return err
	}
	registered = hk
	go func() {
		for range hk.Keydown() {
			onPress()
		}
	}()
	return nil
}

var modifiers = map[string]hotkey.Modifier{
	"ctrl": hotkey.ModCtrl, "shift": hotkey.ModShift, "alt": hotkey.ModAlt,
}

// parse reads combos as the settings page records them: "ctrl+shift+f8".
func parse(combo string) ([]hotkey.Modifier, hotkey.Key, error) {
	parts := strings.Split(strings.ToLower(combo), "+")
	var mods []hotkey.Modifier
	for _, name := range parts[:len(parts)-1] {
		mod, ok := modifiers[name]
		if !ok {
			return nil, 0, fmt.Errorf("unknown modifier in %q", combo)
		}
		mods = append(mods, mod)
	}
	key := virtualKey(parts[len(parts)-1])
	if key == 0 || len(mods) == 0 {
		return nil, 0, fmt.Errorf("unsupported hotkey %q", combo)
	}
	return mods, key, nil
}

// virtualKey maps a lower-case KeyboardEvent.code, without its "key" or
// "digit" prefix, to a Windows virtual-key code. It returns 0 if unknown.
func virtualKey(name string) hotkey.Key {
	if len(name) == 1 && (name >= "a" && name <= "z" || name >= "0" && name <= "9") {
		return hotkey.Key(strings.ToUpper(name)[0])
	}
	if number, ok := strings.CutPrefix(name, "f"); ok {
		if n, err := strconv.Atoi(number); err == nil && n >= 1 && n <= 24 {
			return hotkey.Key(0x70 + n - 1)
		}
	}
	return namedKeys[name]
}

var namedKeys = map[string]hotkey.Key{
	"enter": 0x0D, "space": 0x20, "pageup": 0x21, "pagedown": 0x22, "end": 0x23, "home": 0x24,
	"arrowleft": 0x25, "arrowup": 0x26, "arrowright": 0x27, "arrowdown": 0x28, "insert": 0x2D, "delete": 0x2E,
	"numpad0": 0x60, "numpad1": 0x61, "numpad2": 0x62, "numpad3": 0x63, "numpad4": 0x64,
	"numpad5": 0x65, "numpad6": 0x66, "numpad7": 0x67, "numpad8": 0x68, "numpad9": 0x69,
	"numpadmultiply": 0x6A, "numpadadd": 0x6B, "numpadsubtract": 0x6D, "numpaddecimal": 0x6E, "numpaddivide": 0x6F,
	"semicolon": 0xBA, "equal": 0xBB, "comma": 0xBC, "minus": 0xBD, "period": 0xBE, "slash": 0xBF, "backquote": 0xC0,
	"bracketleft": 0xDB, "backslash": 0xDC, "bracketright": 0xDD, "quote": 0xDE,
}
