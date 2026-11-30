package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
	"github.com/clemilsonazevedo/look-news/go-tray/internal/native"
)

type semanticColors struct {
	background          color.Color
	controlBackground   color.Color
	foreground          color.Color
	secondaryForeground color.Color
	tertiaryForeground  color.Color
	disabled            color.Color
	separator           color.Color
	selection           color.Color
	success             color.Color
	warning             color.Color
	error               color.Color
}

type lookTheme struct {
	light semanticColors
	dark  semanticColors
}

const (
	articleAccentColorName            fyne.ThemeColorName = "lookNewsArticleAccent"
	articleSummaryColorName           fyne.ThemeColorName = "lookNewsArticleSummary"
	articleMetadataSecondaryColorName fyne.ThemeColorName = "lookNewsMetadataSecondary"
	articleMetadataTertiaryColorName  fyne.ThemeColorName = "lookNewsMetadataTertiary"
	articleSeparatorColorName         fyne.ThemeColorName = "lookNewsArticleSeparator"
	statusMetadataColorName           fyne.ThemeColorName = "lookNewsStatusMetadata"
)

// NewTheme returns the system-adaptive Fyne theme with slightly roomier spacing.
func NewTheme() fyne.Theme {
	light, _ := native.ResolveSemanticPalette(false)
	dark, _ := native.ResolveSemanticPalette(true)
	return newLookTheme(light, dark)
}

func newLookTheme(light, dark native.SemanticPalette) lookTheme {
	return lookTheme{
		light: semanticColorsFromNative(light),
		dark:  semanticColorsFromNative(dark),
	}
}

func semanticColorsFromNative(palette native.SemanticPalette) semanticColors {
	return semanticColors{
		background:          palette.Background,
		controlBackground:   palette.ControlBackground,
		foreground:          palette.Foreground,
		secondaryForeground: palette.SecondaryForeground,
		tertiaryForeground:  palette.TertiaryForeground,
		disabled:            palette.Disabled,
		separator:           palette.Separator,
		selection:           palette.Selection,
		success:             palette.Success,
		warning:             palette.Warning,
		error:               palette.Error,
	}
}

func themeIcon(variant fyne.ThemeVariant, light, dark fyne.Resource) fyne.Resource {
	if variant == theme.VariantLight {
		return light
	}
	return dark
}

	func (t lookTheme) Color(n fyne.ThemeColorName, v fyne.ThemeVariant) color.Color {
	colors := t.light
	if v == theme.VariantDark {
		colors = t.dark
	}
	semanticColor := func(value color.Color, fallback fyne.ThemeColorName) color.Color {
		if value != nil {
			return value
		}
		return theme.DefaultTheme().Color(fallback, v)
	}

	switch n {
	case theme.ColorNamePrimary:
		return brandAccent(v)
	case theme.ColorNameForegroundOnPrimary:
		return color.NRGBA{R: 0x2B, G: 0x22, B: 0x1E, A: 0xFF}
	case theme.ColorNameBackground:
		return semanticColor(colors.background, theme.ColorNameBackground)
	case theme.ColorNameInputBackground:
		return semanticColor(colors.controlBackground, theme.ColorNameInputBackground)
	case theme.ColorNameForeground:
		return semanticColor(colors.foreground, theme.ColorNameForeground)
	case theme.ColorNameDisabled:
		return semanticColor(colors.disabled, theme.ColorNameDisabled)
	case theme.ColorNameSeparator:
		return semanticColor(colors.separator, theme.ColorNameSeparator)
	case theme.ColorNameSelection:
		return semanticColor(colors.selection, theme.ColorNameSelection)
	case theme.ColorNameSuccess:
		return semanticColor(colors.success, theme.ColorNameSuccess)
	case theme.ColorNameWarning:
		return semanticColor(colors.warning, theme.ColorNameWarning)
	case theme.ColorNameError:
		return semanticColor(colors.error, theme.ColorNameError)
	case theme.ColorNameShadow:
		return color.Transparent
	case theme.ColorNameScrollBar:
		return color.Transparent
	case articleAccentColorName:
		return brandAccent(v)
	case articleSummaryColorName:
		return semanticColor(colors.secondaryForeground, theme.ColorNameDisabled)
	case articleMetadataSecondaryColorName:
		return semanticColor(colors.secondaryForeground, theme.ColorNameDisabled)
	case articleMetadataTertiaryColorName:
		return semanticColor(colors.tertiaryForeground, theme.ColorNameDisabled)
	case articleSeparatorColorName:
		return semanticColor(colors.separator, theme.ColorNameSeparator)
	case statusMetadataColorName:
		return semanticColor(colors.secondaryForeground, theme.ColorNameDisabled)
	}
	return theme.DefaultTheme().Color(n, v)
}

func (lookTheme) Font(s fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(s)
}

func (lookTheme) Icon(n fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(n)
}

func (lookTheme) Size(n fyne.ThemeSizeName) float32 {
	switch n {
	case theme.SizeNameText:
		return 12
	case theme.SizeNamePadding:
		return 7
	case theme.SizeNameInnerPadding:
		return 7
	}
	return theme.DefaultTheme().Size(n)
}

func brandAccent(variant fyne.ThemeVariant) color.Color {
	if variant == theme.VariantLight {
		return color.NRGBA{R: 0xE8, G: 0xAA, B: 0x90, A: 0xFF}
	}
	return color.NRGBA{R: 0xED, G: 0xB2, B: 0x99, A: 0xFF}
}

func systemColor(name fyne.ThemeColorName) color.Color {
	return systemColorForVariant(name, currentThemeVariant())
}

func currentThemeVariant() fyne.ThemeVariant {
	if app := fyne.CurrentApp(); app != nil {
		return app.Settings().ThemeVariant()
	}
	return theme.VariantLight
}

func systemColorForVariant(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	app := fyne.CurrentApp()
	if app == nil {
		return theme.DefaultTheme().Color(name, variant)
	}
	return app.Settings().Theme().Color(name, variant)
}

func textMain() color.Color { return systemColor(theme.ColorNameForeground) }

func cardColor() color.Color { return systemColor(theme.ColorNameBackground) }

func cardHoverColor() color.Color { return systemColor(theme.ColorNameSelection) }

func lineColor() color.Color { return systemColor(theme.ColorNameSeparator) }