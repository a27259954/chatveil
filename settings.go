package main

import (
	"net/url"
	"sync"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

const settingsWidth, settingsHeight = 780, 600

type settingsWindow struct {
	opening sync.Mutex
	win     atomic.Pointer[application.WebviewWindow] // nil while closed
}

// OpenSettings opens the settings window at the given page ("" keeps the
// current one). The chat window stays visible next to it, as the preview.
func (a *App) OpenSettings(page string) {
	a.settings.opening.Lock()
	defer a.settings.opening.Unlock()
	if win := a.settings.win.Load(); win != nil {
		if page != "" {
			a.emit("page", page)
		}
		win.UnMinimise()
		win.Focus()
		return
	}

	area := application.Rect{}
	if p := a.app.Screen.GetPrimary(); p != nil {
		area = p.WorkArea
	}
	if s, err := a.win.GetScreen(); err == nil && s != nil {
		area = s.WorkArea
	}
	chat := application.Rect{}
	chat.X, chat.Y = a.win.Position()
	chat.Width, chat.Height = a.win.Size()
	x, y := beside(chat, area, settingsWidth, settingsHeight)

	win := a.app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "Chatveil",
		URL:              "/#settings/" + url.PathEscape(page),
		Width:            settingsWidth,
		Height:           settingsHeight,
		MinWidth:         660,
		MinHeight:        420,
		Hidden:           true,
		AlwaysOnTop:      true, // like the windows it is about
		BackgroundColour: application.NewRGB(0x14, 0x14, 0x18),
		Windows:          application.WindowsWindow{Theme: application.Dark},
	})
	win.SetPosition(x, y)
	win.OnWindowEvent(events.Common.WindowClosing, func(*application.WindowEvent) {
		a.settings.win.Store(nil)
		a.emit("previewing", false)
		a.overlays.edit(nil)
	})
	a.settings.win.Store(win)
	win.Show()
	win.Focus()
}

// Preview shows changes in the chat window that are not saved yet.
func (a *App) Preview(change map[string]any) { a.emit("preview", change) }

// Previewing makes the chat window look as in click-through mode.
func (a *App) Previewing(on bool) { a.emit("previewing", on) }

// beside places a window next to another one, on the side with more room.
func beside(other, area application.Rect, w, h int) (x, y int) {
	const gap = 12
	x = other.X + other.Width + gap
	if left := other.X - area.X; left > area.X+area.Width-(other.X+other.Width) {
		x = other.X - gap - w
	}
	x = max(area.X, min(x, area.X+area.Width-w))
	y = max(area.Y, min(other.Y, area.Y+area.Height-h))
	return x, y
}
