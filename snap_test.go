package main

import (
	"testing"

	"golang.org/x/sys/windows"
)

func TestSnap(t *testing.T) {
	// A full HD screen, and another overlay at 500–900 × 300–500.
	xs := []line{{at: 0}, {at: 1920}, {960, true}, {at: 500}, {at: 900}}
	ys := []line{{at: 0}, {at: 1080}, {540, true}, {at: 300}, {at: 500}}
	box := windows.Rect{Left: 100, Top: 100, Right: 400, Bottom: 250}
	for name, c := range map[string]struct {
		dx, dy int32
		edge   int // 0: move
		want   windows.Rect
	}{
		"screen corner":      {-92, -95, 0, windows.Rect{Left: 0, Top: 0, Right: 300, Bottom: 150}},
		"beyond the edge":    {-108, 20, 0, windows.Rect{Left: 0, Top: 120, Right: 300, Bottom: 270}},
		"comes loose":        {-80, 20, 0, windows.Rect{Left: 20, Top: 120, Right: 320, Bottom: 270}},
		"next to another":    {95, 205, 0, windows.Rect{Left: 200, Top: 300, Right: 500, Bottom: 450}},
		"can overlap":        {450, 250, 0, windows.Rect{Left: 550, Top: 350, Right: 850, Bottom: 500}},
		"center":             {715, 5, 0, windows.Rect{Left: 810, Top: 105, Right: 1110, Bottom: 255}},
		"resize to another":  {95, 45, 8, windows.Rect{Left: 100, Top: 100, Right: 500, Bottom: 300}},
		"resize one edge":    {-93, 50, 1, windows.Rect{Left: 0, Top: 100, Right: 400, Bottom: 250}},
		"resize not to zero": {-900, 0, 2, windows.Rect{Left: 100, Top: 100, Right: 200, Bottom: 250}},
	} {
		got := snapMove(box, c.dx, c.dy, xs, ys, 12)
		if c.edge != 0 {
			got = snapSize(box, c.dx, c.dy, c.edge, xs, ys, 12)
		}
		if got != c.want {
			t.Errorf("%s: got %+v, want %+v", name, got, c.want)
		}
	}
}
