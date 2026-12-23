package main

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/a27259954/chatveil/internal/config"
	"github.com/a27259954/chatveil/internal/fonts"
	"github.com/a27259954/chatveil/internal/hotkey"
	"github.com/a27259954/chatveil/internal/lang"
	"github.com/a27259954/chatveil/internal/twitch"

	"github.com/wailsapp/wails/v3/pkg/application"
)

const (
	flushInterval = 250 * time.Millisecond // the chat is redrawn at most 4 times a second
	maxPending    = 200                    // as many as the window keeps
)

// App is the backend of the window: the frontend calls its exported methods.
type App struct {
	app          *application.App
	win          *application.WebviewWindow
	tray         *application.SystemTray
	trayLanguage string
	auth         *twitch.Auth
	overlays     *overlays
	snap         snapper
	settings     settingsWindow
	path         string

	mu       sync.Mutex
	cfg      config.Config
	session  *twitch.Session
	status   twitch.Status
	pending  []twitch.Item
	flushing bool
	ready    bool // the frontend has loaded
	hidden   bool
	vanished bool
	hotkeyOK bool
}

func NewApp(cfg config.Config, path string) *App {
	return &App{cfg: cfg, path: path, auth: twitch.NewAuth()}
}

type State struct {
	Config   config.Config     `json:"config"`
	Status   twitch.Status     `json:"status"`
	Rooms    []twitch.RoomInfo `json:"rooms"`
	Login    string            `json:"login"`
	Language string            `json:"language"` // resolved: never "auto"
	Vanished bool              `json:"vanished"`
	HotkeyOK bool              `json:"hotkeyOk"`
}

func (a *App) state() State {
	st := State{Config: a.cfg, Status: a.status, Login: a.auth.Login(), Language: lang.Resolve(a.cfg.Language), Vanished: a.vanished, HotkeyOK: a.hotkeyOK}
	if a.session != nil {
		st.Rooms = a.session.Rooms()
	}
	return st
}

// Ready is called once the frontend has loaded. Messages are held back until
// then.
func (a *App) Ready() State {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.ready = true
	a.scheduleFlush()
	return a.state()
}

// State is what the settings window starts from.
func (a *App) State() State {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.state()
}

func (a *App) Connect(input string) (State, error) {
	channel, err := twitch.ParseChannel(input)
	if err != nil {
		return State{}, err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.cfg.Channel = channel
	a.start()
	return a.state(), config.Save(a.path, a.cfg)
}

// start replaces the session with one for the configured channel. The caller
// holds a.mu.
func (a *App) start() {
	if a.session != nil {
		a.session.Stop()
	}
	a.pending, a.status = nil, "connecting"

	var s *twitch.Session
	// Late events of the previous session must not leak into the new one.
	ifCurrent := func(f func()) {
		a.mu.Lock()
		defer a.mu.Unlock()
		if a.session == s {
			f()
		}
	}
	s = twitch.Start(a.cfg.Channel, a.cfg.AnimatedEmotes, a.auth, twitch.Handlers{
		Item: func(it twitch.Item) {
			ifCurrent(func() {
				if len(a.pending) >= maxPending {
					a.pending = a.pending[1:]
				}
				a.pending = append(a.pending, it)
				a.scheduleFlush()
			})
		},
		Rooms: func(r []twitch.RoomInfo) { ifCurrent(func() { a.emit("rooms", r) }) },
		Status: func(st twitch.Status) {
			ifCurrent(func() {
				a.status = st
				a.emit("status", st)
			})
		},
	})
	a.session = s
}

// scheduleFlush sends messages in batches, and none at all while the window is
// hidden.
func (a *App) scheduleFlush() {
	if a.flushing || !a.ready || a.hidden || len(a.pending) == 0 {
		return
	}
	a.flushing = true
	time.AfterFunc(flushInterval, func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.flushing = false
		if a.hidden || len(a.pending) == 0 {
			return
		}
		a.emit("items", a.pending)
		a.pending = nil
	})
}

// emit sends an event to Chatveil's own windows. Event.Emit would also send it
// to the web pages in overlay windows. It only queues, so a.mu may be held.
func (a *App) emit(name string, data any) {
	e := &application.CustomEvent{Name: name, Data: data}
	if a.win != nil {
		a.win.DispatchWailsEvent(e)
	}
	if win := a.settings.win.Load(); win != nil {
		win.DispatchWailsEvent(e)
	}
}

func (a *App) current() *twitch.Session {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.session
}

func (a *App) Roster(ctx context.Context) twitch.Roster {
	if s := a.current(); s != nil {
		return s.Roster(ctx)
	}
	return twitch.Roster{}
}

// moderate runs an action that needs a login, and tells the window if the login
// turns out to be no longer valid.
func (a *App) moderate(f func(*twitch.Session) error) error {
	s := a.current()
	if s == nil {
		return twitch.ErrNotConnected
	}
	err := f(s)
	if err != nil && a.auth.Login() == "" {
		a.emit("auth", map[string]string{})
	}
	return err
}

func (a *App) DeleteMessage(ctx context.Context, id string) error {
	return a.moderate(func(s *twitch.Session) error { return s.DeleteMessage(ctx, id) })
}

func (a *App) Ban(ctx context.Context, userID string, seconds int) error {
	return a.moderate(func(s *twitch.Session) error { return s.Ban(ctx, userID, seconds) })
}

func (a *App) Unban(ctx context.Context, userID string) error {
	return a.moderate(func(s *twitch.Session) error { return s.Unban(ctx, userID) })
}

func (a *App) Send(ctx context.Context, text, replyTo string) error {
	return a.moderate(func(s *twitch.Session) error { return s.Send(ctx, text, replyTo) })
}

func (a *App) SaveConfig(next config.Config) (State, error) {
	st, err := a.applyConfig(next)
	// These wait for the main thread, so a.mu must be free.
	a.updateTray(st.Language)
	a.overlays.apply(st.Config.Overlays, st.Config.HideFromCapture)
	a.emit("config", st)
	return st, err
}

func (a *App) applyConfig(next config.Config) (State, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	next = next.Normalized()
	next.Channel, next.Window, next.Overlays = a.cfg.Channel, a.cfg.Window, a.cfg.Overlays
	prev := a.cfg
	a.cfg = next

	if next.Hotkey != prev.Hotkey || !a.hotkeyOK {
		a.registerHotkey()
	}
	if next.AnimatedEmotes != prev.AnimatedEmotes && a.session != nil {
		a.start()
	}
	return a.state(), config.Save(a.path, a.cfg)
}

func (a *App) registerHotkey() {
	err := hotkey.Register(a.cfg.Hotkey, a.ToggleVanish)
	a.hotkeyOK = err == nil
	if err != nil {
		slog.Error("hotkey registration failed", "hotkey", a.cfg.Hotkey, "error", err)
	}
}

// Login returns the code to enter on Twitch. An "auth" event follows when the
// login is complete or has failed.
func (a *App) Login() (twitch.DeviceCode, error) {
	dc, err := a.auth.Begin()
	if err != nil {
		return dc, err
	}
	go func() {
		err := a.auth.Wait(dc)
		if errors.Is(err, context.Canceled) {
			return
		}
		result := map[string]string{"login": a.auth.Login()}
		if err != nil {
			result["error"] = err.Error()
		}
		a.refreshRole()
		a.emit("auth", result)
	}()
	return dc, nil
}

// Defaults lets the settings page reset the look.
func (a *App) Defaults() config.Config { return config.Default() }

func (a *App) Fonts() []string { return fonts.Families() }

func (a *App) Logout() {
	a.auth.Logout()
	a.refreshRole()
}

// refreshRole checks what the user may do in this channel after a login or
// logout.
func (a *App) refreshRole() {
	if s := a.current(); s != nil {
		s.RefreshInfo()
	}
}

func (a *App) OpenURL(u string) error {
	if !strings.HasPrefix(u, "https://www.twitch.tv/") {
		return errors.New("only twitch.tv links can be opened")
	}
	return a.app.Browser.OpenURL(u)
}

func (a *App) ServiceShutdown() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.session != nil {
		a.session.Stop()
	}
	return config.Save(a.path, a.cfg)
}
