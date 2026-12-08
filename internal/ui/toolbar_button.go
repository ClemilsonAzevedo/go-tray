package ui

import (
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type toolbarButton struct {
	widget.BaseWidget
	content                      fyne.CanvasObject
	background                   *canvas.Circle
	focusRing                    *canvas.Circle
	icon                         *canvas.Image
	iconResource                 fyne.Resource
	iconFrames                   []fyne.Resource
	iconAnimation                *fyne.Animation
	pressTimer                   *time.Timer
	onTap                        func()
	animation                    *fyne.Animation
	accessibilityLabel           string
	danger                       bool
	enabled                      bool
	hovered                      bool
	loading                      bool
	focused                      bool
	pressed                      bool
	transparentRestingBackground bool
	hoverColor                   func() color.Color
	motionReduced                func() bool
}

func newToolbarButton(icon fyne.Resource, danger bool, onTap func(), actionName ...string) *toolbarButton {
	label := icon.Name()
	if len(actionName) > 0 && actionName[0] != "" {
		label = actionName[0]
	}
	button := &toolbarButton{
		background:         canvas.NewCircle(buttonStateColor(danger, true, false, false)),
		focusRing:          &canvas.Circle{FillColor: color.Transparent, StrokeColor: color.Transparent, StrokeWidth: 1},
		onTap:              onTap,
		accessibilityLabel: label,
		danger:             danger,
		enabled:            true,
		motionReduced:      shouldReduceMotion,
	}
	button.icon = canvas.NewImageFromResource(icon)
	button.icon.FillMode = canvas.ImageFillContain
	button.iconResource = icon
	iconFrame := container.NewGridWrap(fyne.NewSize(18, 18), button.icon)
	button.content = container.NewGridWrap(
		fyne.NewSize(28, 28),
		container.NewStack(
			button.background,
			button.focusRing,
			container.NewCenter(iconFrame),
		),
	)
	button.ExtendBaseWidget(button)
	return button
}

func (b *toolbarButton) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(b.content)
}

func (b *toolbarButton) MinSize() fyne.Size {
	return fyne.NewSize(28, 28)
}

func (b *toolbarButton) Tapped(*fyne.PointEvent) {
	if !b.enabled || b.loading || b.onTap == nil {
		return
	}
	if b.pressTimer != nil {
		b.pressTimer.Stop()
		b.pressTimer = nil
	}
	b.pressed = true
	if b.animation != nil {
		b.animation.Stop()
		b.animation = nil
	}
	b.refreshVisualState()
	var timer *time.Timer
	timer = time.AfterFunc(120*time.Millisecond, func() {
		fyne.Do(func() {
			if b.pressTimer != timer {
				return
			}
			b.pressed = false
			b.pressTimer = nil
			b.refreshVisualState()
		})
	})
	b.pressTimer = timer
	b.onTap()
}

func (b *toolbarButton) Cursor() desktop.Cursor {
	if !b.enabled {
		return desktop.DefaultCursor
	}
	return desktop.PointerCursor
}

func (b *toolbarButton) MouseIn(*desktop.MouseEvent) {
	b.setHovered(true)
}

func (b *toolbarButton) MouseMoved(*desktop.MouseEvent) {}

func (b *toolbarButton) MouseOut() {
	b.setHovered(false)
}

func (b *toolbarButton) Disable() {
	b.enabled = false
	b.hovered = false
	b.focused = false
	b.pressed = false
	if b.animation != nil {
		b.animation.Stop()
		b.animation = nil
	}
	b.stopPressFeedback()
}

func (b *toolbarButton) Enable() {
	if b.loading {
		return
	}
	b.enabled = true
	b.refreshVisualState()
}

func (b *toolbarButton) Disabled() bool { return !b.enabled }

func (b *toolbarButton) AccessibilityLabel() string { return b.accessibilityLabel }

func (b *toolbarButton) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleButton }

func (b *toolbarButton) FocusGained() {
	if !b.enabled {
		return
	}
	b.focused = true
	b.refreshVisualState()
}

func (b *toolbarButton) FocusLost() {
	b.focused = false
	b.refreshVisualState()
}

func (b *toolbarButton) TypedRune(rune) {}

func (b *toolbarButton) TypedKey(event *fyne.KeyEvent) {
	if !b.focused || !b.enabled || event == nil {
		return
	}
	switch event.Name {
	case fyne.KeyReturn, fyne.KeyEnter, fyne.KeySpace:
		b.Tapped(nil)
	}
}

func (b *toolbarButton) setIconFrames(frames []fyne.Resource) {
	b.iconFrames = frames
}

func (b *toolbarButton) stopPressFeedback() {
	if b.pressTimer != nil {
		b.pressTimer.Stop()
		b.pressTimer = nil
	}
	b.pressed = false
	b.refreshVisualState()
}

func (b *toolbarButton) setIcon(resource fyne.Resource) {
	b.iconResource = resource
	if b.loading {
		return
	}
	b.icon.Resource = resource
	b.icon.Refresh()
}

func (b *toolbarButton) setLoading(loading bool) {
	if b.loading == loading {
		return
	}
	b.loading = loading
	if loading {
		b.Disable()
		if len(b.iconFrames) == 0 {
			return
		}
		if b.motionReduced != nil && b.motionReduced() {
			return
		}
		b.iconAnimation = &fyne.Animation{
			Duration:    720 * time.Millisecond,
			RepeatCount: fyne.AnimationRepeatForever,
			Curve:       fyne.AnimationLinear,
			Tick: func(progress float32) {
				frame := int(progress*float32(len(b.iconFrames))) % len(b.iconFrames)
				b.icon.Resource = b.iconFrames[frame]
				b.icon.Refresh()
			},
		}
		b.iconAnimation.Start()
		return
	}

	if b.iconAnimation != nil {
		b.iconAnimation.Stop()
		b.iconAnimation = nil
	}
	b.icon.Resource = b.iconResource
	b.icon.Refresh()
	b.Enable()
}

func (b *toolbarButton) setHovered(hovered bool) {
	if (hovered && !b.enabled) || b.hovered == hovered {
		return
	}
	b.hovered = hovered
	if b.animation != nil {
		b.animation.Stop()
	}
	target := b.backgroundColor(hovered, b.pressed)
	if b.motionReduced != nil && b.motionReduced() {
		b.refreshVisualState()
		return
	}
	b.animation = canvas.NewColorRGBAAnimation(
		b.background.FillColor,
		target,
		140*time.Millisecond,
		func(fill color.Color) {
			b.background.FillColor = fill
			b.background.Refresh()
		},
	)
	b.animation.Start()
}

func toolbarButtonColor(danger, hovered bool) color.NRGBA {
	return buttonStateColor(danger, true, hovered, false)
}

func (b *toolbarButton) setTransparentRestingBackground() {
	b.transparentRestingBackground = true
	b.refreshVisualState()
}

func (b *toolbarButton) setHoverColor(resolve func() color.Color) {
	b.hoverColor = resolve
	b.refreshVisualState()
}

func (b *toolbarButton) backgroundColor(hovered, pressed bool) color.NRGBA {
	if (hovered || pressed) && b.hoverColor != nil {
		return color.NRGBAModel.Convert(b.hoverColor()).(color.NRGBA)
	}
	fill := buttonStateColor(b.danger, b.enabled, hovered, pressed)
	if b.transparentRestingBackground && !hovered && !pressed {
		fill.A = 0
	}
	return fill
}

func buttonStateColor(danger, enabled, hovered, pressed bool) color.NRGBA {
	colorName := theme.ColorNameForeground
	if danger {
		colorName = theme.ColorNameError
	}
	if !enabled {
		colorName = theme.ColorNameDisabled
	} else if !danger && (hovered || pressed) {
		colorName = theme.ColorNamePrimary
	}
	fill := color.NRGBAModel.Convert(systemColor(colorName)).(color.NRGBA)
	switch {
	case !enabled:
		fill.A = 0x18
	case pressed:
		fill.A = 0x90
	case hovered:
		if danger {
			fill.A = 0x50
		} else {
			fill.A = color.NRGBAModel.Convert(systemColor(theme.ColorNameHover)).(color.NRGBA).A
		}
	default:
		fill.A = 0x1F
	}
	return fill
}

func (b *toolbarButton) refreshVisualState() {
	b.background.FillColor = b.backgroundColor(b.hovered, b.pressed)
	b.background.Refresh()
	focusColor := color.NRGBAModel.Convert(systemColor(theme.ColorNamePrimary)).(color.NRGBA)
	if b.focused && b.enabled {
		b.focusRing.StrokeColor = focusColor
	} else {
		focusColor.A = 0
		b.focusRing.StrokeColor = focusColor
	}
	b.focusRing.Refresh()
	b.icon.Translucency = 0
	if !b.enabled {
		b.icon.Translucency = 0.48
	}
	b.icon.Refresh()
}
