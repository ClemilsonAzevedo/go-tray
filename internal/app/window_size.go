package app

import "fyne.io/fyne/v2"

func popoverSizeWithin(preferred, available fyne.Size) fyne.Size {
	if available.Width <= 0 || available.Height <= 0 {
		return preferred
	}
	return fyne.NewSize(min(preferred.Width, available.Width), min(preferred.Height, available.Height))
}
