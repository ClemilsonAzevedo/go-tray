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

//go:embed assets/windows-icon.png
var windowsIconPNG []byte

func appIcon() fyne.Resource {
	return fyne.NewStaticResource("icon.png", iconPNG)
}

func windowsAppIcon() fyne.Resource {
	return fyne.NewStaticResource("windows-icon.png", windowsIconPNG)
}

func appIconForPlatform(goos string) fyne.Resource {
	if goos == "windows" {
		return windowsAppIcon()
	}
	return appIcon()
}

func trayIcon() fyne.Resource {
	return trayIconForPlatform(runtime.GOOS)
}

func trayIconForPlatform(goos string) fyne.Resource {
	if goos == "darwin" {
		return trayIconResource(ui.TrayState{}, 0, false)
	}
	return appIconForPlatform(goos)
}

// setupTray configures the tray icon, popup and app command menu.
func setupTray(a fyne.App, desk desktop.App, w fyne.Window, commands ui.Commands, controller *trayIconController) func() {
	setTrayIconOnStarted := setupInitialTrayIcon(runtime.GOOS, desk.SetSystemTrayIcon)
	if supportsDynamicTrayIcon(runtime.GOOS) && controller != nil {
		controller.Attach(desk.SetSystemTrayIcon)
	}
	desk.SetSystemTrayWindow(w)
	desk.SetSystemTrayMenu(newTrayMenu(a, commands))
	return setTrayIconOnStarted
}

func setupInitialTrayIcon(goos string, setIcon func(fyne.Resource)) func() {
	setInitialIcon := func() {
		setIcon(trayIconForPlatform(goos))
	}
	if goos == "windows" {
		return setInitialIcon
	}

	setInitialIcon()
	return nil
}

func newTrayMenu(a fyne.App, commands ui.Commands) *fyne.Menu {
	refresh := fyne.NewMenuItem("Atualizar notícias", commands.Refresh)
	settings := fyne.NewMenuItem("Configurações", commands.OpenSettings)
	quit := fyne.NewMenuItem("Sair do Look News", func() { a.Quit() })
	quit.IsQuit = true
	return fyne.NewMenu("Look News", refresh, settings, fyne.NewMenuItemSeparator(), quit)
}
