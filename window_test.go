package main

import (
	"testing"

	"github.com/a27259954/chatveil/internal/config"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestWindowRect(t *testing.T) {
	def := config.Default().Window
	for _, c := range []struct{ w, h, wantW, wantH int }{
		{400, 600, 400, 600},
		{0, 0, def.Width, def.Height},
		{-10, 600, def.Width, 600},
		{400, 9000, 400, def.Height},
		{minWindowDim, maxWindowDim, minWindowDim, maxWindowDim},
	} {
		got := windowRect(config.Window{X: 5, Y: 6, Width: c.w, Height: c.h})
		if want := (application.Rect{X: 5, Y: 6, Width: c.wantW, Height: c.wantH}); got != want {
			t.Errorf("%dx%d: got %+v, want %+v", c.w, c.h, got, want)
		}
	}
}

func TestReachable(t *testing.T) {
	primary := &application.Screen{WorkArea: application.Rect{Width: 1920, Height: 1080}}
	second := &application.Screen{WorkArea: application.Rect{X: 1920, Width: 1920, Height: 1080}}
	for _, c := range []struct {
		name    string
		screens []*application.Screen
		x, y    int
		want    bool
	}{
		{"on the primary screen", []*application.Screen{primary}, 760, 240, true},
		{"on the second screen", []*application.Screen{primary, nil, second}, 2500, 200, true},
		{"second screen unplugged", []*application.Screen{primary}, 2500, 200, false},
		{"far above and left", []*application.Screen{primary}, -500, -800, false},
		{"only a sliver at the left", []*application.Screen{primary}, -390, 200, false},
		{"enough left to grab", []*application.Screen{primary}, -300, 200, true},
		{"enough above the bottom", []*application.Screen{primary}, 760, 1000, true},
		{"too far below the bottom", []*application.Screen{primary}, 760, 1040, false},
		{"empty work area", []*application.Screen{{}}, 0, 0, false},
		{"no screens", nil, 100, 100, false},
	} {
		if got := reachable(application.Rect{X: c.x, Y: c.y, Width: 400, Height: 600}, c.screens); got != c.want {
			t.Errorf("%s: got %v", c.name, got)
		}
	}
}

func TestCenterIn(t *testing.T) {
	if x, y := centerIn(application.Rect{X: 1920, Y: 40, Width: 1920, Height: 1040}, 400, 600); x != 2680 || y != 260 {
		t.Errorf("got %d, %d", x, y)
	}
}

func TestBeside(t *testing.T) {
	area := application.Rect{Width: 1920, Height: 1040}
	for _, c := range []struct {
		chat application.Rect
		x, y int
	}{
		{application.Rect{X: 60, Y: 60, Width: 400, Height: 640}, 472, 60},      // room on the right
		{application.Rect{X: 1500, Y: 60, Width: 400, Height: 640}, 708, 60},    // on the left
		{application.Rect{X: 300, Y: 900, Width: 1300, Height: 100}, 1140, 440}, // on neither side
	} {
		if x, y := beside(c.chat, area, 780, 600); x != c.x || y != c.y {
			t.Errorf("beside(%+v) = %d,%d, want %d,%d", c.chat, x, y, c.x, c.y)
		}
	}
}
