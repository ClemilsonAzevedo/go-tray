package native

import (
	"os"
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2"
)

func TestLoadWindowsFontsFromLoadsAvailableSegoeStyles(t *testing.T) {
	directory := t.TempDir()
	fonts := []struct {
		style    fyne.TextStyle
		filename string
		content  string
	}{
		{style: fyne.TextStyle{}, filename: "segoeui.ttf", content: "regular"},
		{style: fyne.TextStyle{Bold: true}, filename: "segoeuib.ttf", content: "bold"},
		{style: fyne.TextStyle{Italic: true}, filename: "segoeuii.ttf", content: "italic"},
		{style: fyne.TextStyle{Bold: true, Italic: true}, filename: "segoeuiz.ttf", content: "bold-italic"},
	}
	for _, font := range fonts {
		if err := os.WriteFile(filepath.Join(directory, font.filename), []byte(font.content), 0o600); err != nil {
			t.Fatalf("write %s: %v", font.filename, err)
		}
	}

	resources := loadWindowsFontsFrom(directory)
	for _, font := range fonts {
		resource := resources[font.style]
		if resource == nil {
			t.Errorf("font resource for style %+v is missing", font.style)
			continue
		}
		if got := string(resource.Content()); got != font.content {
			t.Errorf("font content for style %+v = %q, want %q", font.style, got, font.content)
		}
	}
}

func TestLoadWindowsFontsFromAllowsFallbackWhenFontsAreMissing(t *testing.T) {
	if resources := loadWindowsFontsFrom(t.TempDir()); len(resources) != 0 {
		t.Errorf("loaded %d font resources from an empty directory, want none", len(resources))
	}
}
