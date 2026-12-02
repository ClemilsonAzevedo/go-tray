package ui

import (
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// ---------------------------------------------------------------- widget clicável

type tappable struct {
	widget.BaseWidget
	content            fyne.CanvasObject
	background         *canvas.Rectangle
	restColor          color.Color
	restStrokeColor    color.Color
	restStrokeWidth    float32
	onTap              func()
	onCopy             func()
	onHoverChange      func(bool)
	onNavigate         func(fyne.KeyName)
	contextMenu        *fyne.Menu
	accessibilityLabel string
	hoverColor         func() color.Color
	hovered            bool
	focused            bool
	pressed            bool
	pressTimer         *time.Timer
	animation          *fyne.Animation
	motionReduced      func() bool
}

func newTappable(c fyne.CanvasObject, background *canvas.Rectangle, f func(), accessibleLabel ...string) *tappable {
	label := ""
	if len(accessibleLabel) > 0 {
		label = accessibleLabel[0]
	}
	t := &tappable{
		content:            c,
		background:         background,
		restColor:          background.FillColor,
		restStrokeColor:    background.StrokeColor,
		restStrokeWidth:    background.StrokeWidth,
		onTap:              f,
		accessibilityLabel: label,
		motionReduced:      shouldReduceMotion,
	}
	t.ExtendBaseWidget(t)
	return t
}

func (t *tappable) CreateRenderer() fyne.WidgetRenderer { return widget.NewSimpleRenderer(t.content) }
func (t *tappable) Tapped(*fyne.PointEvent) {
	if t.onTap == nil {
		return
	}
	t.pressed = true
	t.refreshInteractionState()
	var timer *time.Timer
	timer = time.AfterFunc(120*time.Millisecond, func() {
		fyne.Do(func() {
			if t.pressTimer != timer {
				return
			}
			t.pressed = false
			t.pressTimer = nil
			t.refreshInteractionState()
		})
	})
	t.pressTimer = timer
	t.onTap()
}
func (t *tappable) TappedSecondary(event *fyne.PointEvent) {
	if t.contextMenu == nil || event == nil {
		return
	}
	app := fyne.CurrentApp()
	if app == nil {
		return
	}
	targetCanvas := app.Driver().CanvasForObject(t)
	if targetCanvas != nil {
		widget.ShowPopUpMenuAtPosition(t.contextMenu, targetCanvas, event.AbsolutePosition)
	}
}
func (t *tappable) AccessibilityLabel() string         { return t.accessibilityLabel }
func (t *tappable) setAccessibilityLabel(label string) { t.accessibilityLabel = label }
func (t *tappable) AccessibilityRole() fyne.AccessibleRole {
	return fyne.AccessibleRoleButton
}
func (t *tappable) FocusGained()   { t.setFocused(true) }
func (t *tappable) FocusLost()     { t.setFocused(false) }
func (t *tappable) Focused() bool  { return t.focused }
func (t *tappable) TypedRune(rune) {}
func (t *tappable) TypedKey(event *fyne.KeyEvent) {
	if !t.focused || event == nil {
		return
	}
	switch event.Name {
	case fyne.KeyReturn, fyne.KeyEnter, fyne.KeySpace:
		t.Tapped(nil)
	case fyne.KeyUp, fyne.KeyDown:
		if t.onNavigate != nil {
			t.onNavigate(event.Name)
		}
	}
}

func (t *tappable) Cursor() desktop.Cursor         { return desktop.PointerCursor }
func (t *tappable) MouseIn(*desktop.MouseEvent)    { t.setHovered(true) }
func (t *tappable) MouseMoved(*desktop.MouseEvent) {}
func (t *tappable) MouseOut()                      { t.setHovered(false) }

func (t *tappable) setHovered(hovered bool) {
	if t.hovered == hovered {
		return
	}
	t.hovered = hovered
	if t.onHoverChange != nil {
		t.onHoverChange(hovered)
	}
	t.refreshInteractionState()
}

func (t *tappable) setFocused(focused bool) {
	if t.focused == focused {
		return
	}
	t.focused = focused
	t.refreshInteractionState()
}

func (t *tappable) resetInteractionState() {
	if t.pressTimer != nil {
		t.pressTimer.Stop()
		t.pressTimer = nil
	}
	if t.animation != nil {
		t.animation.Stop()
		t.animation = nil
	}
	wasHovered := t.hovered
	t.hovered = false
	t.pressed = false
	t.focused = false
	if wasHovered && t.onHoverChange != nil {
		t.onHoverChange(false)
	}
	t.background.FillColor = t.restColor
	t.background.StrokeColor = t.restStrokeColor
	t.background.StrokeWidth = t.restStrokeWidth
	t.background.Refresh()
}

func (t *tappable) setRestColors(fill, stroke color.Color) {
	t.restColor = fill
	t.restStrokeColor = stroke
	t.refreshInteractionState()
}

func (t *tappable) setHoverColor(resolve func() color.Color) {
	t.hoverColor = resolve
}

func (t *tappable) refreshInteractionState() {
	if t.animation != nil {
		t.animation.Stop()
	}

	target := t.restColor
	if t.hovered || t.focused || t.pressed {
		target = cardHoverColor()
		if t.hoverColor != nil {
			target = t.hoverColor()
		}
	}
	if t.focused {
		t.background.StrokeColor = systemColor(theme.ColorNamePrimary)
		t.background.StrokeWidth = 1
	} else {
		t.background.StrokeColor = t.restStrokeColor
		t.background.StrokeWidth = t.restStrokeWidth
	}
	t.background.Refresh()
	if t.motionReduced != nil && t.motionReduced() {
		t.background.FillColor = target
		t.background.Refresh()
		return
	}

	t.animation = canvas.NewColorRGBAAnimation(
		t.background.FillColor,
		target,
		140*time.Millisecond,
		func(fill color.Color) {
			t.background.FillColor = fill
			t.background.Refresh()
		},
	)
	t.animation.Start()
}
