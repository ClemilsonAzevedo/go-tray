package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

const (
	settingsTextSizeSegmentHorizontalPadding float32 = designSpaceWide
	settingsTextSizeSegmentVerticalPadding   float32 = 5
	settingsTextSizeSegmentGap                       = designSpaceInset
	settingsTextSizeTrackInset                       = designSpaceInset
)

var textSizeOptions = []struct {
	value string
	label string
}{
	{value: standardTextSize, label: "Padrão"},
	{value: largeTextSize, label: "Grande"},
	{value: largerTextSize, label: "Maior"},
}

type settingsTextSizeSelector struct {
	widget.BaseWidget
	app        fyne.App
	selected   string
	onSelected func(string)
	track      *canvas.Rectangle
	segments   []*settingsTextSizeSegment
}

type settingsTextSizeSegment struct {
	*tappable
	value      string
	label      *canvas.Text
	background *canvas.Rectangle
}

func newSettingsTextSizeSelector(app fyne.App, selected string, onSelected func(string)) *settingsTextSizeSelector {
	selector := &settingsTextSizeSelector{
		app:        app,
		selected:   selected,
		onSelected: onSelected,
		track:      canvas.NewRectangle(color.Transparent),
	}
	selector.track.CornerRadius = designRadiusSelector

	for _, option := range textSizeOptions {
		label := canvas.NewText(option.label, systemColor(theme.ColorNameForeground))
		applyTypography(label, typographyState)
		background := canvas.NewRectangle(color.Transparent)
		background.CornerRadius = designRadiusChip
		segment := &settingsTextSizeSegment{
			value:      option.value,
			label:      label,
			background: background,
		}
		segment.tappable = newTappable(
			container.NewStack(
				background,
				container.NewCenter(container.New(
					layout.NewCustomPaddedLayout(
						settingsTextSizeSegmentVerticalPadding,
						settingsTextSizeSegmentVerticalPadding,
						settingsTextSizeSegmentHorizontalPadding,
						settingsTextSizeSegmentHorizontalPadding,
					),
					label,
				)),
			),
			background,
			func() { selector.selectSize(option.value) },
			option.label,
		)
		selector.segments = append(selector.segments, segment)
	}
	selector.ExtendBaseWidget(selector)
	selector.refreshTheme(app.Settings().ThemeVariant())
	return selector
}

func (s *settingsTextSizeSelector) CreateRenderer() fyne.WidgetRenderer {
	content := container.NewStack(s.track, container.New(
		layout.NewCustomPaddedLayout(
			settingsTextSizeTrackInset,
			settingsTextSizeTrackInset,
			settingsTextSizeTrackInset,
			settingsTextSizeTrackInset,
		),
		container.New(settingsTextSizeSegmentsLayout{}, settingsTextSizeSegmentObjects(s.segments)...),
	))
	return widget.NewSimpleRenderer(content)
}

type settingsTextSizeSegmentsLayout struct{}

func (settingsTextSizeSegmentsLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	x := float32(0)
	for index, object := range objects {
		objectSize := object.MinSize()
		object.Move(fyne.NewPos(x, (size.Height-objectSize.Height)/2))
		object.Resize(objectSize)
		x += objectSize.Width
		if index < len(objects)-1 {
			x += settingsTextSizeSegmentGap
		}
	}
}

func (settingsTextSizeSegmentsLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	var size fyne.Size
	for index, object := range objects {
		objectSize := object.MinSize()
		size.Width += objectSize.Width
		size.Height = max(size.Height, objectSize.Height)
		if index < len(objects)-1 {
			size.Width += settingsTextSizeSegmentGap
		}
	}
	return size
}

func settingsTextSizeSegmentObjects(segments []*settingsTextSizeSegment) []fyne.CanvasObject {
	objects := make([]fyne.CanvasObject, 0, len(segments))
	for _, segment := range segments {
		objects = append(objects, segment)
	}
	return objects
}

func (s *settingsTextSizeSelector) selectSize(value string) {
	if s.selected != value {
		s.selected = value
		s.refreshTheme(s.app.Settings().ThemeVariant())
	}
	if s.onSelected != nil {
		s.onSelected(value)
	}
}

func (s *settingsTextSizeSelector) refreshTheme(variant fyne.ThemeVariant) {
	s.track.FillColor = settingsTextSizeTrackColor(variant)
	s.track.Refresh()
	for _, segment := range s.segments {
		selected := segment.value == s.selected
		foreground := systemColorForVariant(theme.ColorNameForeground, variant)
		segment.label.Color = foreground
		if !selected {
			segment.label.Color = settingsTextSizeInactiveTextColor(variant)
		}
		segment.label.TextStyle.Bold = false
		segment.label.Refresh()
		segment.background.FillColor = color.Transparent
		if selected {
			segment.background.FillColor = settingsTextSizeSelectedColor(variant)
		}
		segment.tappable.setAccessibilityLabel(segment.label.Text)
		if selected {
			segment.tappable.setAccessibilityLabel(segment.label.Text + ", selecionado")
		}
		segment.tappable.setRestColors(segment.background.FillColor, color.Transparent)
		segment.tappable.setHoverColor(func() color.Color { return settingsHoverColor(variant) })
		segment.Refresh()
	}
}

func (s *settingsTextSizeSelector) refreshTypography() {
	for _, segment := range s.segments {
		applyTypography(segment.label, typographyState)
		segment.label.Refresh()
	}
}

func settingsTextSizeTrackColor(variant fyne.ThemeVariant) color.Color {
	return mixSettingsColors(
		systemColorForVariant(theme.ColorNameInputBackground, variant),
		systemColorForVariant(theme.ColorNameForeground, variant),
		0.08,
	)
}

func settingsSurfaceColor(variant fyne.ThemeVariant) color.Color {
	return mixSettingsColors(
		systemColorForVariant(theme.ColorNameBackground, variant),
		systemColorForVariant(theme.ColorNameForeground, variant),
		0.08,
	)
}

func settingsTextSizeSelectedColor(variant fyne.ThemeVariant) color.Color {
	return mixSettingsColors(
		settingsTextSizeTrackColor(variant),
		systemColorForVariant(theme.ColorNameForeground, variant),
		0.25,
	)
}

func settingsTextSizeInactiveTextColor(variant fyne.ThemeVariant) color.Color {
	return mixSettingsColors(
		systemColorForVariant(theme.ColorNameForeground, variant),
		systemColorForVariant(theme.ColorNameBackground, variant),
		0.12,
	)
}

func mixSettingsColors(base, tint color.Color, tintWeight float64) color.Color {
	baseColor := color.NRGBAModel.Convert(base).(color.NRGBA)
	tintColor := color.NRGBAModel.Convert(tint).(color.NRGBA)
	mix := func(first, second uint8) uint8 {
		return uint8(float64(first)*(1-tintWeight) + float64(second)*tintWeight)
	}
	return color.NRGBA{
		R: mix(baseColor.R, tintColor.R),
		G: mix(baseColor.G, tintColor.G),
		B: mix(baseColor.B, tintColor.B),
		A: 0xFF,
	}
}
