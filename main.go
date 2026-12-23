// Chatveil is a Twitch chat overlay for Windows that shows which channel each
// Shared Chat message comes from. Its window handling and parts of its Twitch
// code started out from Ghost Chat (https://github.com/Enubia/ghost-chat).
package main

import (
	"embed"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/a27259954/chatveil/internal/config"

	"github.com/wailsapp/wails/v3/pkg/application"
	"golang.org/x/sys/windows"
)

//go:embed all:frontend/dist
var frontend embed.FS

//go:embed build/appicon.png
var icon []byte

// version is set by the release build.
var version = "dev"

func main() {
	path, err := config.Path()
	if err != nil {
		slog.Error("no config directory", "error", err)
		os.Exit(1)
	}

	// Let the game go first when the CPU is busy.
	if err := windows.SetPriorityClass(windows.CurrentProcess(), windows.BELOW_NORMAL_PRIORITY_CLASS); err != nil {
		slog.Warn("could not lower priority", "error", err)
	}

	cfg := config.Load(path)
	svc := NewApp(cfg, path)
	assets, err := fs.Sub(frontend, "frontend/dist")
	if err != nil {
		panic(err)
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		cache = filepath.Dir(path)
	}

	app := application.New(application.Options{
		Name:     "Chatveil",
		Icon:     icon,
		Services: []application.Service{application.NewService(svc)},
		Assets:   application.AssetOptions{Handler: application.BundledAssetFileServer(assets), Middleware: ownPagesOnly, DisableLogging: true},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID:               "chatveil-overlay",
			OnSecondInstanceLaunch: func(application.SecondInstanceData) { svc.ShowWindow() },
		},
		Windows: application.WindowsOptions{
			WebviewUserDataPath: filepath.Join(cache, "chatveil", "webview"),
			WndProcInterceptor:  svc.snap.intercept,
			// Nobody clicks into an overlay, which browsers ask for before they play sound.
			AdditionalBrowserArgs: []string{"--autoplay-policy=no-user-gesture-required"},
		},
	})

	size := windowRect(cfg.Window)
	win := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:          "Chatveil",
		Width:          size.Width,
		Height:         size.Height,
		MinWidth:       260,
		MinHeight:      200,
		Hidden:         true,
		Frameless:      true,
		AlwaysOnTop:    true,
		BackgroundType: application.BackgroundTypeTransparent,
		Windows:        application.WindowsWindow{DisableFramelessWindowDecorations: true},
	})
	svc.attach(app, win)

	svc.addTray()

	if err := app.Run(); err != nil {
		slog.Error("application failed", "error", err)
		os.Exit(1)
	}
}
