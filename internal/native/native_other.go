//go:build !darwin

package native

import "fyne.io/fyne/v2"

// ActivateApp is a no-op on platforms that do not need native activation.
func ActivateApp() {}

// MarkTrayIconTemplate is a no-op outside macOS.
func MarkTrayIconTemplate() {}

// StartPopoverPositioner leaves the app's preferred size unchanged without native screen metrics.
func StartPopoverPositioner(fyne.Window, func(fyne.Size), func()) {}

// ResolveSemanticPalette reports that native semantic colors are unavailable.
func ResolveSemanticPalette(bool) (SemanticPalette, bool) { return SemanticPalette{}, false }

// ShouldReduceMotion reports no native motion preference outside macOS.
func ShouldReduceMotion() bool { return false }

// RenderSymbolPNG reports that system SF Symbols are unavailable outside macOS.
func RenderSymbolPNG(string) ([]byte, bool) { return nil, false }
