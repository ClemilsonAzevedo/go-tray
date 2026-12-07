package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	fyneTest "fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
)

func TestAccessibleActionButtonExposesItsActionName(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	activations := 0
	button := newAccessibleActionButton(
		"Tentar novamente",
		iconForAction(iconRefresh, theme.VariantLight),
		func() { activations++ },
	)
	if got, want := button.Text, "Tentar novamente"; got != want {
		t.Errorf("visible button label = %q, want %q", got, want)
	}
	accessible, ok := any(button).(fyne.Accessible)
	if !ok {
		t.Fatal("action button should expose an accessible label")
	}
	if got, want := accessible.AccessibilityLabel(), "Tentar novamente"; got != want {
		t.Errorf("accessible label = %q, want %q", got, want)
	}
	if got, want := accessible.AccessibilityRole(), fyne.AccessibleRoleButton; got != want {
		t.Errorf("accessible role = %q, want %q", got, want)
	}

	button.OnTapped()
	if activations != 1 {
		t.Errorf("activation count = %d, want 1", activations)
	}
}
