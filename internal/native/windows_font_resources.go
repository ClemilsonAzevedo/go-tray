package native

import (
	"os"
	"path/filepath"

	"fyne.io/fyne/v2"
)

func loadWindowsFontsFrom(fontDirectory string) map[fyne.TextStyle]fyne.Resource {
	resources := make(map[fyne.TextStyle]fyne.Resource)
	for _, font := range []struct {
		style    fyne.TextStyle
		filename string
	}{
		{style: fyne.TextStyle{}, filename: "segoeui.ttf"},
		{style: fyne.TextStyle{Bold: true}, filename: "segoeuib.ttf"},
		{style: fyne.TextStyle{Italic: true}, filename: "segoeuii.ttf"},
		{style: fyne.TextStyle{Bold: true, Italic: true}, filename: "segoeuiz.ttf"},
	} {
		data, err := os.ReadFile(filepath.Join(fontDirectory, font.filename))
		if err != nil {
			continue
		}
		resources[font.style] = fyne.NewStaticResource(font.filename, data)
	}
	return resources
}
