package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

const (
	categorySwitchWidth  float32 = 40
	categorySwitchHeight float32 = 24
	categorySwitchKnob   float32 = 20
)

type sourceCategorySwitch struct {
	widget.BaseWidget
	categoryName string
	sourceName   string
	checked      bool
	onChanged    func(bool)
	track        *canvas.Rectangle
	knob         *canvas.Circle
	focused      bool
}

func newSourceCategorySwitch(categoryName, sourceName string, checked bool, onChanged func(bool)) *sourceCategorySwitch {
	switchView := &sourceCategorySwitch{
		categoryName: categoryName,
		sourceName:   sourceName,
		checked:      checked,
		onChanged:    onChanged,
		track:        canvas.NewRectangle(color.Transparent),
		knob:         canvas.NewCircle(color.NRGBA{R: 0xF8, G: 0xF8, B: 0xF8, A: 0xFF}),
	}
	switchView.track.CornerRadius = categorySwitchHeight / 2
	switchView.ExtendBaseWidget(switchView)
	switchView.refreshVisuals()
	return switchView
}

func (s *sourceCategorySwitch) CreateRenderer() fyne.WidgetRenderer {
	return &sourceCategorySwitchRenderer{
		switchView: s,
		objects:    []fyne.CanvasObject{s.track, s.knob},
	}
}

func (s *sourceCategorySwitch) Tapped(*fyne.PointEvent) { s.setChecked(!s.checked) }

func (s *sourceCategorySwitch) FocusGained() {
	s.focused = true
	s.refreshVisuals()
	s.Refresh()
}

func (s *sourceCategorySwitch) FocusLost() {
	s.focused = false
	s.refreshVisuals()
	s.Refresh()
}

func (s *sourceCategorySwitch) Focused() bool { return s.focused }

func (s *sourceCategorySwitch) TypedRune(rune) {}

func (s *sourceCategorySwitch) TypedKey(event *fyne.KeyEvent) {
	if !s.focused || event == nil {
		return
	}
	switch event.Name {
	case fyne.KeyReturn, fyne.KeyEnter, fyne.KeySpace:
		s.Tapped(nil)
	}
}

func (s *sourceCategorySwitch) AccessibilityLabel() string {
	state := "desativada"
	if s.checked {
		state = "ativada"
	}
	return s.sourceName + ": " + state + " na categoria " + s.categoryName
}

func (*sourceCategorySwitch) AccessibilityRole() fyne.AccessibleRole {
	return fyne.AccessibleRoleButton
}

func (s *sourceCategorySwitch) setChecked(checked bool) {
	if s.checked == checked {
		return
	}
	s.checked = checked
	s.refreshVisuals()
	s.Refresh()
	if s.onChanged != nil {
		s.onChanged(checked)
	}
}

func (s *sourceCategorySwitch) refreshVisuals() {
	variant := currentThemeVariant()
	if s.checked {
		s.track.FillColor = brandAccent(variant)
	} else {
		s.track.FillColor = systemColorForVariant(theme.ColorNameDisabled, variant)
	}
	s.track.StrokeColor = color.Transparent
	if s.focused {
		s.track.StrokeColor = systemColorForVariant(theme.ColorNamePrimary, variant)
		s.track.StrokeWidth = 1
	} else {
		s.track.StrokeWidth = 0
	}
	s.track.Refresh()
	s.knob.Refresh()
}

type sourceCategorySwitchRenderer struct {
	switchView *sourceCategorySwitch
	objects    []fyne.CanvasObject
}

func (r *sourceCategorySwitchRenderer) Layout(size fyne.Size) {
	trackHeight := categorySwitchHeight
	trackWidth := categorySwitchWidth
	if size.Height > 0 {
		trackHeight = min(categorySwitchHeight, size.Height)
	}
	if size.Width > 0 {
		trackWidth = min(categorySwitchWidth, size.Width)
	}
	trackX := (size.Width - trackWidth) / 2
	trackY := (size.Height - trackHeight) / 2
	r.switchView.track.Move(fyne.NewPos(trackX, trackY))
	r.switchView.track.Resize(fyne.NewSize(trackWidth, trackHeight))

	knobSize := max(0, min(categorySwitchKnob, trackHeight-4))
	knobX := trackX + 2
	if r.switchView.checked {
		knobX = trackX + trackWidth - knobSize - 2
	}
	knobY := trackY + (trackHeight-knobSize)/2
	r.switchView.knob.Move(fyne.NewPos(knobX, knobY))
	r.switchView.knob.Resize(fyne.NewSize(knobSize, knobSize))
}

func (*sourceCategorySwitchRenderer) MinSize() fyne.Size {
	return fyne.NewSize(categorySwitchWidth, categorySwitchHeight)
}

func (r *sourceCategorySwitchRenderer) Refresh() {
	r.switchView.refreshVisuals()
	r.Layout(r.switchView.Size())
}

func (r *sourceCategorySwitchRenderer) Objects() []fyne.CanvasObject { return r.objects }

func (*sourceCategorySwitchRenderer) Destroy() {}
