package app

import (
	"runtime"

	"fyne.io/fyne/v2"
	fyneapp "fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/driver/desktop"
	"github.com/clemilsonazevedo/look-news/go-tray/internal/native"
	"github.com/clemilsonazevedo/look-news/go-tray/internal/news"
	"github.com/clemilsonazevedo/look-news/go-tray/internal/ui"
)

// Run initializes and runs the desktop application.
func Run() {
	a := fyneapp.NewWithID("com.clema.looknews")
	a.Settings().SetTheme(ui.NewTheme())
	a.SetIcon(appIconForPlatform(runtime.GOOS))

	drv, ok := a.Driver().(desktop.Driver)
	if !ok {
		panic("este app precisa de um driver desktop")
	}

	desk, ok := a.(desktop.App)
	if !ok {
		panic("system tray não suportado nesta plataforma")
	}

	w := drv.CreateSplashWindow()
	w.Resize(ui.PreferredPopoverSize())
	w.SetFixedSize(true)
	w.SetPadded(false)
	trayController := newTrayIconController()
	content, commands := ui.Content(a, news.NewClient(), trayController.UpdateState)
	a.Lifecycle().SetOnStopped(trayController.Close)
	w.SetContent(content)
	registerWindowShortcuts(w.Canvas(), commands, a.Quit, commandKeyModifier())
	w.Canvas().SetOnTypedKey(
		func(e *fyne.KeyEvent) {
			if e.Name == fyne.KeyEscape {
				hidePopover(w, commands.ResetTransientState)
			}
		},
	)

	setTrayIconOnStarted := setupTray(a, desk, w, commands, trayController)

	a.Lifecycle().SetOnStarted(
		func() {
			if setTrayIconOnStarted != nil {
				setTrayIconOnStarted()
			}
			w.Show()
			w.Hide()
			native.StartPopoverPositioner(
				w,
				func(available fyne.Size) {
					w.Resize(popoverSizeWithin(ui.PreferredPopoverSize(), available))
				},
				commands.ResetTransientState,
			)
		},
	)
	a.Run()
}

func hidePopover(w fyne.Window, resetTransientState func()) {
	if resetTransientState != nil {
		resetTransientState()
	}
	w.Hide()
}

type shortcutBinding struct {
	shortcut *desktop.CustomShortcut
	action   func()
}

func windowShortcutBindings(commands ui.Commands, quit func(), modifier fyne.KeyModifier) []shortcutBinding {
	return []shortcutBinding{
		{shortcut: &desktop.CustomShortcut{KeyName: fyne.KeyR, Modifier: modifier}, action: commands.Refresh},
		{shortcut: &desktop.CustomShortcut{KeyName: fyne.KeyComma, Modifier: modifier}, action: commands.OpenSettings},
		{shortcut: &desktop.CustomShortcut{KeyName: fyne.KeyC, Modifier: modifier}, action: commands.CopyHoveredArticle},
		{shortcut: &desktop.CustomShortcut{KeyName: fyne.KeyQ, Modifier: modifier}, action: quit},
	}
}

func registerWindowShortcuts(canvas fyne.Canvas, commands ui.Commands, quit func(), modifier fyne.KeyModifier) {
	for _, binding := range windowShortcutBindings(commands, quit, modifier) {
		if binding.action == nil {
			continue
		}
		action := binding.action
		canvas.AddShortcut(binding.shortcut, func(fyne.Shortcut) { action() })
	}
}

func commandKeyModifier() fyne.KeyModifier {
	if runtime.GOOS == "darwin" {
		return fyne.KeyModifierSuper
	}
	return fyne.KeyModifierControl
}
