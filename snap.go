package main

import (
	"sync/atomic"
	"unsafe"

	"golang.org/x/sys/windows"
)

// snapper makes overlay windows stick to the edges and the center of the
// screen, and to the edges of each other, while the user drags them.
type snapper struct {
	overlays atomic.Pointer[[]uintptr] // window handles
	chat     atomic.Uintptr

	// Where the drag began. Only used on the main thread.
	from   windows.Rect
	cursor point
}

type point struct{ X, Y int32 }

const snapDistance = 12 // at 100 % scaling

var (
	getCursorPos     = user32.NewProc("GetCursorPos")
	getWindowRect    = user32.NewProc("GetWindowRect")
	isWindowVisible  = user32.NewProc("IsWindowVisible")
	getDpiForWindow  = user32.NewProc("GetDpiForWindow")
	monitorFromPoint = user32.NewProc("MonitorFromPoint")
	getMonitorInfo   = user32.NewProc("GetMonitorInfoW")
)

// intercept sees every window message before Wails does.
func (s *snapper) intercept(hwnd uintptr, msg uint32, wParam, lParam uintptr) (uintptr, bool) {
	const enterSizeMove, moving, sizing = 0x231, 0x216, 0x214
	if (msg != enterSizeMove && msg != moving && msg != sizing) || !s.isOverlay(hwnd) {
		return 0, false
	}
	var now point
	_, _, _ = getCursorPos.Call(uintptr(unsafe.Pointer(&now)))
	if msg == enterSizeMove {
		s.from, _ = rectOf(hwnd)
		s.cursor = now
		return 0, false
	}

	// Windows proposes a position relative to the last one. Starting from where
	// the drag began instead lets the window come loose again.
	dx, dy := now.X-s.cursor.X, now.Y-s.cursor.Y
	xs, ys := s.lines(hwnd, now)
	dpi, _, _ := getDpiForWindow.Call(hwnd)
	near := int32(snapDistance * max(dpi, 96) / 96)
	proposed := *(**windows.Rect)(unsafe.Pointer(&lParam))
	if msg == moving {
		// The size changes on the way to a screen with another scaling.
		s.from.Right = s.from.Left + proposed.Right - proposed.Left
		s.from.Bottom = s.from.Top + proposed.Bottom - proposed.Top
		*proposed = snapMove(s.from, dx, dy, xs, ys, near)
	} else {
		*proposed = snapSize(s.from, dx, dy, int(wParam), xs, ys, near)
	}
	return 1, true
}

func (s *snapper) isOverlay(hwnd uintptr) bool {
	if list := s.overlays.Load(); list != nil {
		for _, h := range *list {
			if h == hwnd {
				return true
			}
		}
	}
	return false
}

// line is a position to snap to. Only the middle of a window snaps to a center
// line, and only its edges to the others.
type line struct {
	at     int32
	center bool
}

// lines collects what hwnd can snap to: the screen under the cursor and the
// other windows.
func (s *snapper) lines(hwnd uintptr, cursor point) (xs, ys []line) {
	add := func(r windows.Rect) {
		xs = append(xs, line{at: r.Left}, line{at: r.Right})
		ys = append(ys, line{at: r.Top}, line{at: r.Bottom})
	}
	info := struct {
		size          uint32
		monitor, work windows.Rect
		flags         uint32
	}{}
	info.size = uint32(unsafe.Sizeof(info))
	const nearest = 2
	monitor, _, _ := monitorFromPoint.Call(*(*uintptr)(unsafe.Pointer(&cursor)), nearest)
	if ok, _, _ := getMonitorInfo.Call(monitor, uintptr(unsafe.Pointer(&info))); ok != 0 {
		m := info.monitor
		add(m)
		add(info.work) // without the taskbar
		xs = append(xs, line{(m.Left + m.Right) / 2, true})
		ys = append(ys, line{(m.Top + m.Bottom) / 2, true})
	}
	others := append([]uintptr{s.chat.Load()}, *s.overlays.Load()...)
	for _, h := range others {
		if visible, _, _ := isWindowVisible.Call(h); h == hwnd || visible == 0 {
			continue
		}
		if r, ok := rectOf(h); ok {
			add(r)
		}
	}
	return xs, ys
}

func rectOf(hwnd uintptr) (r windows.Rect, ok bool) {
	res, _, _ := getWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	return r, res != 0
}

func snapMove(r windows.Rect, dx, dy int32, xs, ys []line, near int32) windows.Rect {
	dx += pull(r.Left+dx, r.Right+dx, xs, near)
	dy += pull(r.Top+dy, r.Bottom+dy, ys, near)
	return windows.Rect{Left: r.Left + dx, Top: r.Top + dy, Right: r.Right + dx, Bottom: r.Bottom + dy}
}

// pull returns how far a window has to move so that it touches the nearest line.
func pull(low, high int32, lines []line, near int32) int32 {
	best, found := near+1, int32(0)
	try := func(d int32) {
		if max(d, -d) < best {
			best, found = max(d, -d), d
		}
	}
	for _, l := range lines {
		if l.center {
			try(l.at - (low+high)/2)
		} else {
			try(l.at - low)
			try(l.at - high)
		}
	}
	return found
}

// snapSize moves the dragged edges, given as in WM_SIZING.
func snapSize(r windows.Rect, dx, dy int32, edge int, xs, ys []line, near int32) windows.Rect {
	drag := func(at int32, lines []line) int32 {
		var edges []line
		for _, l := range lines {
			if !l.center {
				edges = append(edges, l)
			}
		}
		return at + pull(at, at, edges, near)
	}
	switch edge { // left, top left, bottom left; right, top right, bottom right
	case 1, 4, 7:
		r.Left = min(drag(r.Left+dx, xs), r.Right-minWindowDim)
	case 2, 5, 8:
		r.Right = max(drag(r.Right+dx, xs), r.Left+minWindowDim)
	}
	switch edge { // top, top left, top right; bottom, bottom left, bottom right
	case 3, 4, 5:
		r.Top = min(drag(r.Top+dy, ys), r.Bottom-minWindowDim/2)
	case 6, 7, 8:
		r.Bottom = max(drag(r.Bottom+dy, ys), r.Top+minWindowDim/2)
	}
	return r
}
