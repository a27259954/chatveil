package lang

import "testing"

func TestMatch(t *testing.T) {
	for tag, want := range map[string]string{
		"": "en", "en-US": "en", "fr-FR": "en",
		"zh-TW": "zh-TW", "zh-Hant-HK": "zh-TW", "zh-HK": "zh-TW",
		"zh-CN": "zh-CN", "zh-Hans-SG": "zh-CN", "zh": "zh-CN",
		"es-419": "es", "ja-JP": "ja", "ko": "ko",
	} {
		if got := match(tag); got != want {
			t.Errorf("match(%q) = %q, want %q", tag, got, want)
		}
	}
}

func TestSupportedLanguages(t *testing.T) {
	for _, l := range supported {
		if Resolve(l) != l || !Valid(l) || TrayLabels(l) == (Tray{}) {
			t.Errorf("%s is not fully supported", l)
		}
	}
	if !Valid(Auto) || Valid("fr") || !Valid(Resolve(Auto)) {
		t.Error("unexpected validity")
	}
}
