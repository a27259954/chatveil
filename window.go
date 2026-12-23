package main

import (
	"sync"

	"github.com/a27259954/chatveil/internal/config"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// ToggleVanish switches between the normal window and the see-through overlay
// that lets the mouse reach whatever is behind it.
func (a *App) ToggleVanish() {
	a.mu.Lock()
	a.vanished = !a.vanished
	v := a.vanished
	a.mu.Unlock()
	a.win.SetIgnoreMouseEvents(v)
	a.emit("vanish", v)
}

func (a *App) ToggleWindow() {
	if a.win.IsVisible() && !a.win.IsMinimised() {
		a.HideWindow()
	} else {
		a.ShowWindow()
	}
}

func (a *App) HideWindow() {
	a.setHidden(true)
	a.win.Hide()
}

func (a *App) ShowWindow() {
	a.win.Show()
	if a.win.IsMinimised() {
		a.win.UnMinimise()
	}
	a.setHidden(false)
}

func (a *App) setHidden(h bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.hidden = h
	a.emit("hidden", h)
	a.scheduleFlush()
}

func (a *App) CenterWindow() {
	w, h := a.win.Size()
	if p := a.app.Screen.GetPrimary(); p != nil {
		a.win.SetPosition(centerIn(p.WorkArea, w, h))
	}
	a.ShowWindow()
}

// attach wires up the window once it has been created.
func (a *App) attach(app *application.App, win *application.WebviewWindow) {
	a.app, a.win = app, win
	a.addOverlays()
	var once sync.Once
	win.OnWindowEvent(events.Common.WindowRuntimeReady, func(*application.WindowEvent) {
		once.Do(func() {
			a.placeWindow()
			a.overlays.apply(a.cfg.Overlays, a.cfg.HideFromCapture)
		})
	})
	go func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.registerHotkey()
		if a.cfg.Channel != "" {
			a.start()
		}
	}()
}

// placeWindow restores the last position, or centers the window if that spot
// is no longer on any screen, and then keeps track of it.
func (a *App) placeWindow() {
	last := windowRect(a.cfg.Window)
	a.win.SetSize(last.Width, last.Height)
	if (last.X == 0 && last.Y == 0) || !reachable(last, a.app.Screen.GetAll()) {
		a.CenterWindow()
	} else {
		a.win.SetPosition(last.X, last.Y)
		a.win.Show()
	}

	record := func(*application.WindowEvent) {
		if a.win.IsMinimised() {
			return
		}
		x, y := a.win.Position()
		w, h := a.win.Size()
		a.mu.Lock()
		a.cfg.Window = config.Window{X: x, Y: y, Width: w, Height: h}
		a.mu.Unlock()
	}
	a.win.OnWindowEvent(events.Common.WindowDidMove, record)
	a.win.OnWindowEvent(events.Common.WindowDidResize, record)
}

const (
	minWindowDim = 100
	maxWindowDim = 4000
	minVisible   = 64 // how much must stay on screen for the window to be draggable
)

// windowRect replaces nonsensical saved sizes with the defaults.
func windowRect(w config.Window) application.Rect {
	def := config.Default().Window
	if w.Width < minWindowDim || w.Width > maxWindowDim {
		w.Width = def.Width
	}
	if w.Height < minWindowDim || w.Height > maxWindowDim {
		w.Height = def.Height
	}
	return application.Rect{X: w.X, Y: w.Y, Width: w.Width, Height: w.Height}
}

func reachable(r application.Rect, screens []*application.Screen) bool {
	for _, s := range screens {
		if s == nil {
			continue
		}
		seen := r.Intersect(s.WorkArea)
		if seen.Width >= min(minVisible, r.Width) && seen.Height >= min(minVisible, r.Height) {
			return true
		}
	}
	return false
}

func centerIn(area application.Rect, w, h int) (x, y int) {
	return area.X + (area.Width-w)/2, area.Y + (area.Height-h)/2
}
