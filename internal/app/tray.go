package app

import (
	_ "embed"
	"runtime"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"github.com/clemilsonazevedo/look-news/go-tray/internal/ui"
)

//go:embed assets/icon.png
var iconPNG []byte

func appIcon() fyne.Resource {
	return fyne.NewStaticResource("icon.png", iconPNG)
}

func trayIcon() fyne.Resource {
	if runtime.GOOS == "darwin" {
		return trayIconResource(ui.TrayState{}, 0, false)
	}
	return appIcon()
}

// setupTray configures the tray icon, popup and app command menu.
func setupTray(a fyne.App, desk desktop.App, w fyne.Window, commands ui.Commands, controller *trayIconController) {
	desk.SetSystemTrayIcon(trayIcon())
	if runtime.GOOS == "darwin" && controller != nil {
		controller.Attach(desk.SetSystemTrayIcon)
	}
	desk.SetSystemTrayWindow(w)
	desk.SetSystemTrayMenu(newTrayMenu(a, commands))
}

func newTrayMenu(a fyne.App, commands ui.Commands) *fyne.Menu {
	refresh := fyne.NewMenuItem("Atualizar notícias", commands.Refresh)
	settings := fyne.NewMenuItem("Configurações", commands.OpenSettings)
	quit := fyne.NewMenuItem("Sair do Look News", func() { a.Quit() })
	quit.IsQuit = true
	return fyne.NewMenu("Look News", refresh, settings, fyne.NewMenuItemSeparator(), quit)
}
