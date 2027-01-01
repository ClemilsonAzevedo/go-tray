//go:build darwin

package native

import (
	"testing"

	"fyne.io/fyne/v2"
)

func TestSystemFontResourceLoadsMacSystemFontStyles(t *testing.T) {
	tests := []struct {
		name             string
		style            fyne.TextStyle
		wantResourceName string
	}{
		{name: "regular", wantResourceName: "SF-Pro-Medium"},
		{name: "bold", style: fyne.TextStyle{Bold: true}, wantResourceName: "SF-Pro-Bold"},
		{name: "italic", style: fyne.TextStyle{Italic: true}, wantResourceName: "SF-Pro-Medium-Italic"},
		{name: "bold italic", style: fyne.TextStyle{Bold: true, Italic: true}, wantResourceName: "SF-Pro-Bold-Italic"},
		{name: "monospaced", style: fyne.TextStyle{Monospace: true}, wantResourceName: "SF-Mono-Medium"},
	}
	for _, test := range tests {
		t.Run(
			test.name, func(t *testing.T) {
				resource := SystemFontResource(test.style)
				if resource == nil {
					if test.style.Monospace {
						t.Skip("macOS does not expose SF Mono as a readable font resource")
					}
					t.Fatal("system font resource is nil")
				}
				if got := resource.Name(); got != test.wantResourceName {
					t.Errorf("system font resource name = %q, want %q", got, test.wantResourceName)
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
