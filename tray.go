package main

import (
	"github.com/a27259954/chatveil/internal/lang"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func (a *App) addTray() {
	a.tray = a.app.SystemTray.New()
	a.tray.SetIcon(icon)
	a.tray.SetTooltip("Chatveil " + version)
	a.tray.OnClick(a.ToggleWindow)
	a.updateTray(lang.Resolve(a.cfg.Language))
}

func (a *App) updateTray(language string) {
	if a.tray == nil || language == a.trayLanguage {
		return
	}
	a.trayLanguage = language
	labels := lang.TrayLabels(language)
	menu := a.app.NewMenu()
	add := func(label string, do func()) {
		menu.Add(label).OnClick(func(*application.Context) { do() })
	}
	add(labels.Toggle, a.ToggleWindow)
	add(labels.ClickThrough, a.ToggleVanish)
	add(labels.Center, a.CenterWindow)
	add(labels.Settings, func() { a.OpenSettings("") })
	menu.AddSeparator()
	add(labels.Quit, a.app.Quit)
	a.tray.SetMenu(menu)
}
