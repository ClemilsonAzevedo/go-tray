package native

import "image/color"

// SemanticPalette contains platform colors resolved for a single appearance.
type SemanticPalette struct {
	Background          color.Color
	ControlBackground   color.Color
	Foreground          color.Color
	SecondaryForeground color.Color
	TertiaryForeground  color.Color
	Disabled            color.Color
	Separator           color.Color
	Selection           color.Color
	Success             color.Color
	Warning             color.Color
	Error               color.Color
}
