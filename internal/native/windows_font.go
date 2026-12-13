//go:build windows

package native

import (
	"os"
	"path/filepath"
	"sync"

	"fyne.io/fyne/v2"
)

var windowsFonts struct {
	once      sync.Once
	resources map[fyne.TextStyle]fyne.Resource
}

func SystemFontResource(style fyne.TextStyle) fyne.Resource {
	if style.Monospace {
		return nil
	}
	windowsFonts.once.Do(loadWindowsFonts)
	return windowsFonts.resources[style]
}

func loadWindowsFonts() {
	windowsDirectory := os.Getenv("WINDIR")
	if windowsDirectory == "" {
		windowsDirectory = `C:\Windows`
	}
	windowsFonts.resources = loadWindowsFontsFrom(filepath.Join(windowsDirectory, "Fonts"))
}
