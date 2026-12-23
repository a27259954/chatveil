package fonts

import (
	"slices"
	"testing"
)

func TestFamilies(t *testing.T) {
	names := Families()
	if !slices.Contains(names, "Segoe UI") {
		t.Fatalf("%d fonts: %v", len(names), names)
	}
	t.Log(len(names), names[:min(8, len(names))])
}
