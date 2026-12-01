package ui

import (
	"fyne.io/fyne/v2"
	"github.com/clemilsonazevedo/look-news/go-tray/internal/native"
)

func shouldReduceMotion() bool {
	if app := fyne.CurrentApp(); app != nil && !app.Settings().ShowAnimations() {
		return true
	}
	return native.ShouldReduceMotion()
}
