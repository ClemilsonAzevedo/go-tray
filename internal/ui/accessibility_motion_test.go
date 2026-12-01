package ui

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	fyneTest "fyne.io/fyne/v2/test"
)

func TestNavigationSkipsDecorativeTransitionWhenMotionIsReduced(t *testing.T) {
	app := fyneTest.NewApp()
	t.Cleanup(app.Quit)

	current := canvas.NewRectangle(color.Black)
	next := canvas.NewRectangle(color.White)
	navigator := newPageNavigator(current)
	navigator.motionReduced = func() bool { return true }

	navigator.navigate(next, true)
	if navigator.current != next || navigator.transitioning || navigator.animation != nil {
		t.Fatal("reduced motion should navigate immediately without a decorative animation")
	}
	if len(navigator.content.Objects) != 1 || navigator.content.Objects[0] != next {
		t.Errorf("navigation content = %v, want only the destination page", navigator.content.Objects)
	}
}

func TestTappableHoverChangesImmediatelyWhenMotionIsReduced(t *testing.T) {
	app := fyneTest.NewApp()
	t.Cleanup(app.Quit)

	background := canvas.NewRectangle(color.Transparent)
	item := newTappable(container.NewStack(background), background, nil)
	item.motionReduced = func() bool { return true }

	item.MouseIn(nil)
	if item.animation != nil || background.FillColor != cardHoverColor() {
		t.Fatal("reduced-motion hover should apply its visual feedback immediately")
	}
	item.MouseOut()
	if item.animation != nil || background.FillColor != item.restColor {
		t.Fatal("reduced-motion exit should restore the resting appearance immediately")
	}
}

func TestArticleFocusRemainsVisibleWithReducedMotion(t *testing.T) {
	app := fyneTest.NewApp()
	t.Cleanup(app.Quit)

	background := canvas.NewRectangle(color.Transparent)
	item := newTappable(container.NewStack(background), background, nil)
	item.motionReduced = func() bool { return true }
	item.FocusGained()
	if !item.focused || item.animation != nil {
		t.Fatal("reduced motion should preserve immediate keyboard focus feedback")
	}
}
