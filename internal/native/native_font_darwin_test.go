//go:build darwin

package native

import (
	"testing"

	"fyne.io/fyne/v2"
)

func TestSystemFontResourceLoadsMacSystemFontStyles(t *testing.T) {
	for name, style := range map[string]fyne.TextStyle{
		"regular":     {},
		"bold":        {Bold: true},
		"italic":      {Italic: true},
		"bold italic": {Bold: true, Italic: true},
		"monospaced":  {Monospace: true},
	} {
		t.Run(
			name, func(t *testing.T) {
				resource := SystemFontResource(style)
				if resource == nil {
					if style.Monospace {
						t.Skip("macOS does not expose SF Mono as a readable font resource")
					}
					t.Fatal("system font resource is nil")
				}
				data := resource.Content()
				if len(data) < 4 {
					t.Fatalf("system font resource has only %d bytes", len(data))
				}
				signature := string(data[:4])
				switch signature {
				case "\x00\x01\x00\x00", "OTTO", "ttcf", "true", "typ1":
				default:
					t.Errorf("font signature = %q, want a supported TrueType/OpenType font", signature)
				}
			},
		)
	}
}
