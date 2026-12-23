package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/a27259954/chatveil/internal/config"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"golang.org/x/sys/windows"
)

//go:embed overlay.js
var overlayScript string

// overlays shows web pages such as alert boxes on top of the game, each in a
// see-through window of its own.
type overlays struct {
	app  *application.App
	chat *application.WebviewWindow
	snap *snapper
	// These are called without holding mu.
	moved   func(id string, w config.Window)
	offline func(id string, offline bool)

	mu      sync.Mutex // the main thread must never wait for it
	open    map[string]*overlay
	order   []string // front to back
	editing map[string]bool
	private bool
}

type overlay struct {
	config.Overlay
	cancel context.CancelFunc
	win    *application.WebviewWindow // nil until the page can be reached

	unreachable bool
}

// apply opens, updates and closes windows until they match the settings.
func (o *overlays) apply(list []config.Overlay, private bool) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.private = private
	o.order = o.order[:0]
	wanted := map[string]bool{}
	for _, c := range list {
		o.order = append(o.order, c.ID)
		if !c.On {
			continue
		}
		wanted[c.ID] = true
		v := o.open[c.ID]
		if v != nil && v.URL != c.URL {
			o.stop(c.ID)
			v = nil
		}
		if v == nil {
			o.start(c)
			continue
		}
		v.Label, v.Volume, v.PageWidth = c.Label, c.Volume, c.PageWidth
		if v.win != nil {
			v.win.SetContentProtection(private)
			o.refresh(v)
		}
	}
	for id := range o.open {
		if !wanted[id] {
			o.stop(id)
		}
	}
	o.stack()
}

// edit lets the user move and resize these overlays, and makes the others
// click-through.
func (o *overlays) edit(ids []string) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.editing = map[string]bool{}
	for _, id := range ids {
		o.editing[id] = true
	}
	for id, v := range o.open {
		if v.win != nil {
			v.win.SetIgnoreMouseEvents(!o.editing[id])
			o.refresh(v)
		}
	}
	o.stack()
}

func (o *overlays) reload(c config.Overlay) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.open[c.ID] != nil {
		o.stop(c.ID)
		o.start(c)
	}
}

// offlineIDs lists the overlays that wait for their page.
func (o *overlays) offlineIDs() []string {
	o.mu.Lock()
	defer o.mu.Unlock()
	ids := []string{}
	for id, v := range o.open {
		if v.unreachable {
			ids = append(ids, id)
		}
	}
	return ids
}

// Except for load, the methods below need mu.

func (o *overlays) start(c config.Overlay) {
	ctx, cancel := context.WithCancel(context.Background())
	v := &overlay{Overlay: c, cancel: cancel}
	o.open[c.ID] = v
	go o.load(ctx, v)
}

func (o *overlays) stop(id string) {
	v := o.open[id]
	delete(o.open, id)
	v.cancel()
	if v.win != nil {
		v.win.Close()
	}
}

// load opens the window once the page responds. The browser would show its
// error page over the game otherwise, for example while Windows is starting.
func (o *overlays) load(ctx context.Context, v *overlay) {
	for wait := 5 * time.Second; ; wait = min(wait*2, time.Minute) {
		err := reach(ctx, v.URL)
		if ctx.Err() != nil {
			return
		}
		o.mu.Lock()
		v.unreachable = err != nil
		o.mu.Unlock()
		o.offline(v.ID, err != nil)
		if err == nil {
			break
		}
		slog.Warn("overlay not reachable", "overlay", v.Name(), "retry", wait)
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
	}

	o.mu.Lock()
	defer o.mu.Unlock()
	if ctx.Err() != nil {
		return
	}
	withoutFocus(func() { v.win = o.create(v) })
	o.stack()
}

func reach(ctx context.Context, url string) error {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	res.Body.Close()
	if res.StatusCode >= 500 {
		return fmt.Errorf("status %d", res.StatusCode)
	}
	return nil
}

func (o *overlays) create(v *overlay) *application.WebviewWindow {
	target, _ := json.Marshal(v.URL) // also escapes < and >
	pos := v.Window
	win := o.app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: "Chatveil: " + v.Name(),
		// Wails only runs JS in all frames, and before the page, if the window
		// starts from HTML.
		HTML:                     "<script>location.replace(" + string(target) + ")</script>",
		JS:                       strings.NewReplacer("/*VOLUME*/ 0", fmt.Sprint(v.gain()), "/*WIDTH*/ 0", strconv.Itoa(v.PageWidth)).Replace(overlayScript),
		Width:                    pos.Width,
		Height:                   pos.Height,
		MinWidth:                 minWindowDim,
		MinHeight:                minWindowDim / 2,
		Hidden:                   true,
		Frameless:                true,
		AlwaysOnTop:              true,
		MaximiseButtonState:      application.ButtonDisabled, // or Windows fills half the screen at its edges
		ContentProtectionEnabled: o.private,
		BackgroundType:           application.BackgroundTypeTransparent,
		Windows: application.WindowsWindow{
			DisableFramelessWindowDecorations: true,
			HiddenOnTaskbar:                   true,
			Permissions: map[application.CoreWebView2PermissionKind]application.CoreWebView2PermissionState{
				application.CoreWebView2PermissionKindMicrophone:    application.CoreWebView2PermissionStateDeny,
				application.CoreWebView2PermissionKindCamera:        application.CoreWebView2PermissionStateDeny,
				application.CoreWebView2PermissionKindGeolocation:   application.CoreWebView2PermissionStateDeny,
				application.CoreWebView2PermissionKindNotifications: application.CoreWebView2PermissionStateDeny,
				application.CoreWebView2PermissionKindOtherSensors:  application.CoreWebView2PermissionStateDeny,
				application.CoreWebView2PermissionKindClipboardRead: application.CoreWebView2PermissionStateDeny,
			},
		},
	})
	win.SetSize(pos.Width, pos.Height)
	if rect := application.Rect(pos); (pos.X == 0 && pos.Y == 0) || !reachable(rect, o.app.Screen.GetAll()) {
		if p := o.app.Screen.GetPrimary(); p != nil {
			// Not exactly on top of each other, so that all of them can be grabbed.
			x, y := centerIn(p.WorkArea, pos.Width, pos.Height)
			step := 32 * (len(o.open) - 1)
			win.SetPosition(x+step, y+step)
		}
	} else {
		win.SetPosition(pos.X, pos.Y)
	}
	// Not in the options: Wails would then leave out the style for transparency.
	win.SetIgnoreMouseEvents(!o.editing[v.ID])
	win.Show()

	id := v.ID
	refresh := func(*application.WindowEvent) {
		o.mu.Lock()
		defer o.mu.Unlock()
		if v := o.open[id]; v != nil && v.win == win {
			o.refresh(v)
		}
	}
	restack := func(*application.WindowEvent) {
		o.mu.Lock()
		defer o.mu.Unlock()
		o.stack()
	}
	record := func(*application.WindowEvent) {
		x, y := win.Position()
		w, h := win.Size()
		o.moved(id, config.Window{X: x, Y: y, Width: w, Height: h})
	}
	win.OnWindowEvent(events.Windows.WebViewNavigationCompleted, refresh)
	win.OnWindowEvent(events.Common.WindowDidResize, record)
	win.OnWindowEvent(events.Common.WindowDidMove, record)
	// Dragging a window brings it to the front.
	win.OnWindowEvent(events.Windows.WindowEndMove, restack)
	win.OnWindowEvent(events.Windows.WindowEndResize, restack)
	return win
}

var (
	user32              = windows.NewLazySystemDLL("user32.dll")
	setWindowsHookEx    = user32.NewProc("SetWindowsHookExW")
	unhookWindowsHookEx = user32.NewProc("UnhookWindowsHookEx")
	callNextHookEx      = user32.NewProc("CallNextHookEx")
	setWindowPos        = user32.NewProc("SetWindowPos")

	refuseActivation = windows.NewCallback(func(code int, w, l uintptr) uintptr {
		const activate = 5 // HCBT_ACTIVATE
		if code == activate {
			return 1
		}
		next, _, _ := callNextHookEx.Call(0, uintptr(code), w, l)
		return next
	})
)

// withoutFocus runs f while no window of Chatveil can take the focus. Wails
// activates new windows, which could minimize a game.
func withoutFocus(f func()) {
	const cbt = 5 // WH_CBT
	var hook uintptr
	application.InvokeSync(func() {
		hook, _, _ = setWindowsHookEx.Call(cbt, refuseActivation, 0, uintptr(windows.GetCurrentThreadId()))
	})
	defer application.InvokeSync(func() { _, _, _ = unhookWindowsHookEx.Call(hook) })
	f()
}

// stack puts the overlays in order, right behind the chat window.
func (o *overlays) stack() {
	const noSize, noMove, noActivate = 0x1, 0x2, 0x10
	application.InvokeSync(func() {
		front := uintptr(o.chat.NativeWindow())
		o.snap.chat.Store(front)
		handles := []uintptr{}
		for _, id := range o.order {
			if v := o.open[id]; v != nil && v.win != nil {
				hwnd := uintptr(v.win.NativeWindow())
				_, _, _ = setWindowPos.Call(hwnd, front, 0, 0, 0, 0, noSize|noMove|noActivate)
				front = hwnd
				handles = append(handles, hwnd)
			}
		}
		o.snap.overlays.Store(&handles)
	})
}

// refresh passes the current settings to the page.
func (o *overlays) refresh(v *overlay) {
	state := struct {
		Volume    float64 `json:"volume"`
		PageWidth int     `json:"pageWidth"`
		Frame     string  `json:"frame"` // name on the frame for moving the window; "" hides it
	}{Volume: v.gain(), PageWidth: v.PageWidth}
	if o.editing[v.ID] {
		state.Frame = v.Name()
	}
	raw, _ := json.Marshal(state)
	v.win.ExecJS("window.__chatveil?.(" + string(raw) + ")")
}

func (v *overlay) gain() float64 { return float64(v.Volume) / 100 }

// ownPagesOnly keeps web pages in overlay windows away from the methods of
// App, which can write and moderate on Twitch. Wails does not check who calls.
func ownPagesOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/wails/") && r.Method != http.MethodGet && r.Header.Get("Origin") != "http://wails.localhost" {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// SaveOverlays replaces the list. Positions are kept, as only the backend
// knows them.
func (a *App) SaveOverlays(list []config.Overlay) error {
	a.mu.Lock()
	for i := range list {
		if old := a.cfg.Overlay(list[i].ID); old != nil {
			list[i].Window = old.Window
		}
	}
	a.cfg.Overlays = list
	a.cfg = a.cfg.Normalized()
	cfg := a.cfg
	err := config.Save(a.path, cfg)
	a.mu.Unlock()
	a.overlays.apply(cfg.Overlays, cfg.HideFromCapture)
	return err
}

func (a *App) ReloadOverlay(id string) {
	a.mu.Lock()
	c := a.cfg.Overlay(id)
	a.mu.Unlock()
	if c != nil {
		a.overlays.reload(*c)
	}
}

// OfflineOverlays lists the overlays whose page can't be reached.
func (a *App) OfflineOverlays() []string { return a.overlays.offlineIDs() }

func (a *App) EditOverlays(ids []string) { a.overlays.edit(ids) }

func (a *App) addOverlays() {
	a.overlays = &overlays{
		app:  a.app,
		snap: &a.snap,
		chat: a.win,
		open: map[string]*overlay{},
		moved: func(id string, w config.Window) {
			a.mu.Lock()
			defer a.mu.Unlock()
			list := make([]config.Overlay, len(a.cfg.Overlays)) // others may still read the old one
			copy(list, a.cfg.Overlays)
			a.cfg.Overlays = list
			if c := a.cfg.Overlay(id); c != nil {
				c.Window = w
			}
		},
		offline: func(id string, offline bool) {
			a.emit("overlay", map[string]any{"id": id, "offline": offline})
		},
	}
}
