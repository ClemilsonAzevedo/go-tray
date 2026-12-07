package ui

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	fyneTest "fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
)

func TestToolbarButtonHasAccessibleNameAndKeyboardActivation(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	activations := 0
	button := newToolbarButton(iconForAction(iconRefresh, theme.VariantLight), false, func() { activations++ }, "Atualizar notícias")
	accessible, ok := any(button).(fyne.Accessible)
	if !ok {
		t.Fatal("toolbar button should expose an accessible label")
	}
	if got, want := accessible.AccessibilityLabel(), "Atualizar notícias"; got != want {
		t.Errorf("accessible label = %q, want %q", got, want)
	}
	if got, want := accessible.AccessibilityRole(), fyne.AccessibleRoleButton; got != want {
		t.Errorf("accessible role = %q, want %q", got, want)
	}

	focusable, ok := any(button).(fyne.Focusable)
	if !ok {
		t.Fatal("toolbar button should be focusable")
	}
	focusable.FocusGained()
	if !button.focused || color.NRGBAModel.Convert(button.focusRing.StrokeColor).(color.NRGBA).A == 0 {
		t.Fatal("focused toolbar button should show its focus indicator")
	}
	focusable.TypedKey(&fyne.KeyEvent{Name: fyne.KeySpace})
	if activations != 1 {
		t.Errorf("space activation count = %d, want 1", activations)
	}
	focusable.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if activations != 2 {
		t.Errorf("return activation count = %d, want 2", activations)
	}
	focusable.FocusLost()
	focusable.TypedKey(&fyne.KeyEvent{Name: fyne.KeySpace})
	if activations != 2 {
		t.Errorf("unfocused activation count = %d, want 2", activations)
	}
	button.stopPressFeedback()
	if button.animation != nil {
		button.animation.Stop()
	}
}

func TestToolbarButtonDisabledAndLoadingStatesBlockActivation(t *testing.T) {
	app := fyneTest.NewApp()
	t.Cleanup(app.Quit)

	activations := 0
	button := newToolbarButton(iconForAction(iconRefresh, theme.VariantLight), false, func() { activations++ }, "Atualizar notícias")
	disableable, ok := any(button).(fyne.Disableable)
	if !ok {
		t.Fatal("toolbar button should implement Fyne's disableable contract")
	}

	disableable.Disable()
	button.FocusGained()
	button.TypedKey(&fyne.KeyEvent{Name: fyne.KeySpace})
	button.Tapped(nil)
	if !disableable.Disabled() {
		t.Error("disabled toolbar button should report its state")
	}
	if activations != 0 {
		t.Errorf("disabled activation count = %d, want 0", activations)
	}

	disableable.Enable()
	button.setLoading(true)
	button.Tapped(nil)
	if activations != 0 {
		t.Errorf("loading activation count = %d, want 0", activations)
	}
	button.setLoading(false)
	if button.iconAnimation != nil {
		button.iconAnimation.Stop()
	}
}

func TestToolbarButtonReducedMotionKeepsStaticLoadingFeedback(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	button := newToolbarButton(iconForAction(iconRefresh, theme.VariantLight), false, nil, "Atualizar notícias")
	button.setIconFrames(refreshIconFrames())
	button.motionReduced = func() bool { return true }
	button.setLoading(true)

	if !button.loading || button.enabled || !button.Disabled() {
		t.Fatal("reduced-motion loading should remain active and disable repeated activation")
	}
	if button.iconAnimation != nil {
		t.Fatal("reduced-motion loading should not start a continuous icon animation")
	}
	if got, want := button.icon.Resource.Name(), button.iconResource.Name(); got != want {
		t.Errorf("static loading icon = %q, want the refresh icon %q", got, want)
	}

	button.setLoading(false)
	if button.loading || !button.enabled || button.iconAnimation != nil {
		t.Fatal("ending static loading should restore the enabled button state")
	}
}

func TestToolbarButtonTapShowsPressedFeedback(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	button := newToolbarButton(iconForAction(iconRefresh, theme.VariantLight), false, func() {}, "Atualizar notícias")
	button.Tapped(nil)
	if !button.pressed {
		t.Fatal("tapping should briefly show the pressed state")
	}
	if got, want := color.NRGBAModel.Convert(button.background.FillColor).(color.NRGBA), buttonStateColor(false, true, false, true); got != want {
		t.Errorf("pressed background = %v, want %v", got, want)
	}
	if button.animation != nil {
		button.animation.Stop()
	}
	button.stopPressFeedback()
}

func TestToolbarButtonHasNoRestingBackground(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	button := newToolbarButton(iconForAction(iconInfo, theme.VariantLight), false, func() {}, "Sobre o Look News")
	button.motionReduced = func() bool { return true }
	button.setTransparentRestingBackground()
	if got := color.NRGBAModel.Convert(button.background.FillColor).(color.NRGBA); got.A != 0 {
		t.Errorf("resting background = %v, want transparent", got)
	}
	button.MouseIn(nil)
	if got := color.NRGBAModel.Convert(button.background.FillColor).(color.NRGBA); got.A == 0 {
		t.Error("hover should retain visible interaction feedback")
	}
	if button.animation != nil {
		button.animation.Stop()
	}
}

func TestToolbarButtonKeepsDefaultBackgroundUnlessConfigured(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	button := newToolbarButton(iconForAction(iconBack, theme.VariantLight), false, func() {}, "Voltar")
	if got, want := color.NRGBAModel.Convert(button.background.FillColor).(color.NRGBA), buttonStateColor(false, true, false, false); got != want {
		t.Errorf("default resting background = %v, want %v", got, want)
	}
}

func TestToolbarButtonFocusAndPressedStatesHaveDistinctVisuals(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	button := newToolbarButton(iconForAction(iconRefresh, theme.VariantLight), false, func() {}, "Atualizar notícias")
	normal := color.NRGBAModel.Convert(buttonStateColor(false, true, false, false)).(color.NRGBA)
	button.FocusGained()
	focused := color.NRGBAModel.Convert(button.focusRing.StrokeColor).(color.NRGBA)
	if focused.A == 0 {
		t.Fatal("focus indicator should be visible")
	}
	button.pressed = true
	pressed := buttonStateColor(false, true, false, true)
	if got := color.NRGBAModel.Convert(pressed).(color.NRGBA); got == normal {
		t.Error("pressed state should differ from the resting state")
	}
	button.pressed = false
	button.FocusLost()
	if button.animation != nil {
		button.animation.Stop()
	}
}

func TestToolbarButtonHoverAndDisabledStatesUseSemanticColors(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	button := newToolbarButton(iconForAction(iconRefresh, theme.VariantLight), false, func() {}, "Atualizar notícias")
	normal := buttonStateColor(false, true, false, false)
	hover := buttonStateColor(false, true, true, false)
	if hover == normal {
		t.Fatal("hover state should differ from the resting state")
	}
	if button.Cursor() != desktop.PointerCursor {
		t.Error("enabled toolbar button should use the pointer cursor")
	}
	button.MouseIn(nil)
	if !button.hovered {
		t.Fatal("mouse enter should set hover state")
	}
	if button.animation != nil {
		button.animation.Stop()
	}
	button.refreshVisualState()
	if got := color.NRGBAModel.Convert(button.background.FillColor).(color.NRGBA); got != hover {
		t.Errorf("hover background = %v, want semantic accent %v", got, hover)
	}

	button.Disable()
	disabled := buttonStateColor(false, false, false, false)
	if got := color.NRGBAModel.Convert(button.background.FillColor).(color.NRGBA); got != disabled {
		t.Errorf("disabled background = %v, want semantic disabled color %v", got, disabled)
	}
	if button.icon.Translucency != 0.48 {
		t.Errorf("disabled icon translucency = %v, want 0.48", button.icon.Translucency)
	}
	if button.Cursor() != desktop.DefaultCursor {
		t.Error("disabled toolbar button should use the default cursor")
	}
	button.Enable()
	if button.animation != nil {
		button.animation.Stop()
	}
}
