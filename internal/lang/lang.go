// Package lang resolves the UI language and holds the few strings that Go
// renders itself (the tray menu). Everything else is translated in the
// frontend (frontend/src/lib/i18n/locales.js).
package lang

import (
	"slices"
	"strings"

	"golang.org/x/sys/windows"
)

// Auto follows the Windows display language.
const Auto = "auto"

var supported = []string{"en", "zh-CN", "zh-TW", "es", "ja", "ko"}

// Valid reports whether l can be stored as the language setting.
func Valid(l string) bool { return l == Auto || slices.Contains(supported, l) }

// Resolve turns the language setting into a supported language.
func Resolve(setting string) string {
	if setting != Auto {
		return match(setting)
	}
	if l, err := windows.GetUserPreferredUILanguages(windows.MUI_LANGUAGE_NAME); err == nil && len(l) > 0 {
		return match(l[0])
	}
	return "en"
}

// match maps a BCP 47 tag (zh-Hant-HK, es-419, …) to a supported language,
// falling back to English.
func match(tag string) string {
	base, region, _ := strings.Cut(strings.ToLower(tag), "-")
	switch base {
	case "zh":
		for _, traditional := range []string{"hant", "tw", "hk", "mo"} {
			if strings.Contains(region, traditional) {
				return "zh-TW"
			}
		}
		return "zh-CN"
	case "es", "ja", "ko":
		return base
	}
	return "en"
}

// Tray holds the tray menu labels.
type Tray struct{ Toggle, ClickThrough, Center, Settings, Quit string }

var tray = map[string]Tray{
	"en":    {"Show / hide", "Toggle click-through", "Center on screen", "Settings", "Quit"},
	"zh-CN": {"显示 / 隐藏", "切换鼠标穿透", "移到屏幕中央", "设置", "退出"},
	"zh-TW": {"顯示 / 隱藏", "切換滑鼠穿透", "移到螢幕中央", "設定", "結束"},
	"es":    {"Mostrar / ocultar", "Activar o desactivar clic a través", "Centrar en la pantalla", "Ajustes", "Salir"},
	"ja":    {"表示 / 非表示", "クリック透過の切り替え", "画面中央に移動", "設定", "終了"},
	"ko":    {"표시 / 숨기기", "클릭 통과 전환", "화면 가운데로 이동", "설정", "종료"},
}

// TrayLabels returns the tray menu labels for a resolved language.
func TrayLabels(l string) Tray { return tray[l] }
