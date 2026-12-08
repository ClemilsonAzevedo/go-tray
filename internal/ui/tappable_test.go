package ui

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	fyneTest "fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
)

func TestTappableHoverAndClick(t *testing.T) {
	app := fyneTest.NewApp()
	t.Cleanup(app.Quit)

	background := canvas.NewRectangle(cardColor())
	tapped := false
	item := newTappable(container.NewStack(background), background, func() { tapped = true })
	item.motionReduced = func() bool { return false }

	item.MouseIn(nil)
	if !item.hovered {
		t.Fatal("hovering should activate the visual state")
	}
	item.animation.Stop()

	item.Tapped(nil)
	if !tapped {
		t.Fatal("tapping should invoke the article action")
	}

	item.MouseOut()
	if item.hovered {
		t.Fatal("leaving the item should deactivate the visual state")
	}
	item.animation.Stop()
}

func TestTappableRestoresItsInitialBackground(t *testing.T) {
	app := fyneTest.NewApp()
	t.Cleanup(app.Quit)

	for _, initial := range []color.Color{cardColor(), color.Transparent} {
		background := canvas.NewRectangle(initial)
		item := newTappable(container.NewStack(background), background, nil)
		item.motionReduced = func() bool { return false }

		item.MouseIn(nil)
		item.animation.Tick(1)
		gotHover := color.NRGBAModel.Convert(background.FillColor).(color.NRGBA)
		wantHoverAlpha := color.NRGBAModel.Convert(cardHoverColor()).(color.NRGBA).A
		if gotHover.A != wantHoverAlpha {
			t.Errorf("hover background alpha = %v, want %v", gotHover.A, wantHoverAlpha)
		}

		item.MouseOut()
		item.animation.Tick(1)
		if got, want := color.NRGBAModel.Convert(background.FillColor).(color.NRGBA), color.NRGBAModel.Convert(initial).(color.NRGBA); got != want {
			t.Errorf("restored background = %v, want initial color %v", got, want)
		}
		item.animation.Stop()
	}
}

func TestTappableRestoresItsInitialBackgroundWithReducedMotion(t *testing.T) {
	app := fyneTest.NewApp()
	t.Cleanup(app.Quit)

	for _, initial := range []color.Color{cardColor(), color.Transparent} {
		background := canvas.NewRectangle(initial)
		item := newTappable(container.NewStack(background), background, nil)
		item.motionReduced = func() bool { return true }

		item.MouseIn(nil)
		if item.animation != nil {
			t.Fatal("reduced motion should update the hover background without an animation")
		}
		if got, want := color.NRGBAModel.Convert(background.FillColor).(color.NRGBA), color.NRGBAModel.Convert(cardHoverColor()).(color.NRGBA); got != want {
			t.Errorf("hover background = %v, want %v", got, want)
		}

		item.MouseOut()
		if item.animation != nil {
			t.Fatal("reduced motion should restore the background without an animation")
		}
		if got, want := color.NRGBAModel.Convert(background.FillColor).(color.NRGBA), color.NRGBAModel.Convert(initial).(color.NRGBA); got != want {
			t.Errorf("restored background = %v, want initial color %v", got, want)
		}
	}
}

func TestTappableExposesNameAndKeyboardActivation(t *testing.T) {
	app := fyneTest.NewApp()
	t.Cleanup(app.Quit)

	tapped := 0
	background := canvas.NewRectangle(cardColor())
	item := newTappable(container.NewStack(background), background, func() { tapped++ }, "Sair do Look News")
	accessible, ok := any(item).(fyne.Accessible)
	if !ok {
		t.Fatal("custom action should expose Fyne accessibility information")
	}
	if got, want := accessible.AccessibilityLabel(), "Sair do Look News"; got != want {
		t.Errorf("accessible name = %q, want %q", got, want)
	}
	if got := accessible.AccessibilityRole(); got != fyne.AccessibleRoleButton {
		t.Errorf("accessible role = %v, want button", got)
	}

	keyboard, ok := any(item).(interface {
		FocusGained()
		TypedKey(*fyne.KeyEvent)
	})
	if !ok {
		t.Fatal("custom action should accept keyboard focus and activation")
	}
	initial := color.NRGBAModel.Convert(background.FillColor).(color.NRGBA)
	keyboard.FocusGained()
	if got := color.NRGBAModel.Convert(background.FillColor).(color.NRGBA); got == initial {
		t.Fatal("keyboard focus should activate a visible focus state")
	}
	keyboard.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if tapped != 1 {
		t.Errorf("keyboard activation count = %d, want 1", tapped)
	}
}

func TestToolbarButtonCentersIconAndAnimatesRefresh(t *testing.T) {
	app := fyneTest.NewApp()
	t.Cleanup(app.Quit)

	button := newToolbarButton(iconForAction(iconRefresh, theme.VariantLight), false, nil)
	button.motionReduced = func() bool { return false }
	button.setIconFrames(refreshIconFrames())
	button.content.Resize(fyne.NewSize(28, 28))
	stack := button.content.(*fyne.Container).Objects[0].(*fyne.Container)
	if len(stack.Objects) != 3 {
		t.Fatalf("toolbar button layers = %d, want background, focus, and icon", len(stack.Objects))
	}
	center := stack.Objects[2].(*fyne.Container)
	iconFrame := center.Objects[0]
	if got, want := iconFrame.Position(), fyne.NewPos(5, 5); got != want {
		t.Errorf("icon position = %v, want centered at %v", got, want)
	}
	if got, want := iconFrame.Size(), fyne.NewSize(18, 18); got != want {
		t.Errorf("icon size = %v, want %v", got, want)
	}

	button.setLoading(true)
	if button.enabled || !button.loading || button.iconAnimation == nil {
		t.Fatal("loading should disable the button and start its icon animation")
	}
	button.iconAnimation.Stop()
	button.iconAnimation.Tick(0.5)
	if got, want := button.icon.Resource.Name(), button.iconFrames[6].Name(); got != want {
		t.Errorf("animated icon = %q, want frame %q", got, want)
	}

	updatedIcon := iconForAction(iconRefresh, theme.VariantDark)
	button.setIcon(updatedIcon)
	if got, want := button.icon.Resource.Name(), button.iconFrames[6].Name(); got != want {
		t.Errorf("icon changed during animation = %q, want current frame %q", got, want)
	}
	button.setLoading(false)
	if !button.enabled || button.loading || button.iconAnimation != nil {
		t.Fatal("finishing loading should enable the button and stop its animation")
	}
	if got, want := button.icon.Resource.Name(), updatedIcon.Name(); got != want {
		t.Errorf("restored icon = %q, want %q", got, want)
	}
}

func TestToolbarButtonLoadingSkipsAnimationWithReducedMotion(t *testing.T) {
	app := fyneTest.NewApp()
	t.Cleanup(app.Quit)

	icon := iconForAction(iconRefresh, theme.VariantLight)
	button := newToolbarButton(icon, false, nil)
	button.setIconFrames(refreshIconFrames())
	button.motionReduced = func() bool { return true }

	button.setLoading(true)
	if button.enabled || !button.loading || button.iconAnimation != nil {
		t.Fatal("reduced motion should disable the loading button without animating its icon")
	}
	if got := button.icon.Resource.Name(); got != icon.Name() {
		t.Errorf("icon during reduced-motion loading = %q, want %q", got, icon.Name())
	}

	button.setLoading(false)
	if !button.enabled || button.loading || button.iconAnimation != nil {
		t.Fatal("finishing loading should enable the button without an icon animation")
	}
}
