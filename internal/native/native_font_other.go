//go:build !windows

package native

import "fyne.io/fyne/v2"

func SystemFontResource(_ fyne.TextStyle) fyne.Resource { return nil }
