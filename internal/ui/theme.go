package ui

import (
	"image/color"
	"math"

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

type typographyRole struct {
	sizeName fyne.ThemeSizeName
	size     float32
	style    fyne.TextStyle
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

const (
	typographyScreenTitleSizeName      fyne.ThemeSizeName = "lookNewsScreenTitle"
	typographySettingsTitleSizeName    fyne.ThemeSizeName = "lookNewsSettingsTitle"
	typographySettingsHeadingSizeName  fyne.ThemeSizeName = "lookNewsSettingsHeading"
	typographySettingsRowSizeName      fyne.ThemeSizeName = "lookNewsSettingsRow"
	typographySettingsMetadataSizeName fyne.ThemeSizeName = "lookNewsSettingsMetadata"
	typographyArticleTitleSizeName     fyne.ThemeSizeName = "lookNewsArticleTitle"
	typographyArticleSummarySizeName   fyne.ThemeSizeName = "lookNewsArticleSummary"
	typographyArticleMetadataSizeName  fyne.ThemeSizeName = "lookNewsArticleMetadata"
	typographyMetadataSizeName         fyne.ThemeSizeName = "lookNewsTypographyMetadata"
	typographyStateSizeName            fyne.ThemeSizeName = "lookNewsTypographyState"
	largerTextPreference                                  = "larger-text"
	textSizePreference                                    = "text-size"
	standardTextSize                                      = "standard"
	largeTextSize                                         = "large"
	largerTextSize                                        = "larger"
	largerTextScale                    float32            = 1.2
	largestTextScale                   float32            = 1.4
)

var (
	typographyScreenTitle      = typographyRole{sizeName: typographyScreenTitleSizeName, size: 17, style: fyne.TextStyle{Bold: true}}
	typographySettingsTitle    = typographyRole{sizeName: typographySettingsTitleSizeName, size: 20, style: fyne.TextStyle{Bold: true}}
	typographySettingsHeading  = typographyRole{sizeName: typographySettingsHeadingSizeName, size: 12}
	typographySettingsRow      = typographyRole{sizeName: typographySettingsRowSizeName, size: 14}
	typographySettingsMetadata = typographyRole{sizeName: typographySettingsMetadataSizeName, size: 13}
	typographyArticleTitle     = typographyRole{sizeName: typographyArticleTitleSizeName, size: 14, style: fyne.TextStyle{Bold: true}}
	typographyArticleSummary   = typographyRole{sizeName: typographyArticleSummarySizeName, size: 12}
	typographyArticleMetadata  = typographyRole{sizeName: typographyArticleMetadataSizeName, size: 10.5}
	typographyMetadata         = typographyRole{sizeName: typographyMetadataSizeName, size: 10.5}
	typographyState            = typographyRole{sizeName: typographyStateSizeName, size: 12}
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
	case theme.ColorNameHover:
		return settingsHoverColor(v)
	case theme.ColorNameFocus:
		return brandAccentTint(v, 0x70)
	case theme.ColorNameMenuBackground:
		return semanticColor(colors.controlBackground, theme.ColorNameInputBackground)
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
		return mutedErrorColor(semanticColor(colors.error, theme.ColorNameError), v)
	case theme.ColorNameShadow:
		return color.Transparent
	case theme.ColorNameScrollBar:
		return color.Transparent
	case articleAccentColorName:
		return brandAccent(v)
	case articleSummaryColorName:
		return semanticColor(colors.secondaryForeground, theme.ColorNameForeground)
	case articleMetadataSecondaryColorName:
		return semanticColor(colors.secondaryForeground, theme.ColorNameForeground)
	case articleMetadataTertiaryColorName:
		return semanticColor(colors.tertiaryForeground, theme.ColorNameForeground)
	case articleSeparatorColorName:
		return semanticColor(colors.separator, theme.ColorNameSeparator)
	case statusMetadataColorName:
		return semanticColor(colors.secondaryForeground, theme.ColorNameForeground)
	}
	return theme.DefaultTheme().Color(n, v)
}

func (lookTheme) Font(s fyne.TextStyle) fyne.Resource {
	if font := native.SystemFontResource(s); font != nil {
		return font
	}
	return theme.DefaultTheme().Font(s)
}

func (lookTheme) Icon(n fyne.ThemeIconName) fyne.Resource {
	return systemThemeIcon(n, currentThemeVariant())
}

func (lookTheme) Size(n fyne.ThemeSizeName) float32 {
	switch n {
	case typographyScreenTitleSizeName:
		return typographySize(typographyScreenTitle)
	case typographySettingsTitleSizeName:
		return typographySize(typographySettingsTitle)
	case typographySettingsHeadingSizeName:
		return typographySize(typographySettingsHeading)
	case typographySettingsRowSizeName:
		return typographySize(typographySettingsRow)
	case typographySettingsMetadataSizeName:
		return typographySize(typographySettingsMetadata)
	case typographyArticleTitleSizeName:
		return typographySize(typographyArticleTitle)
	case typographyArticleSummarySizeName:
		return typographySize(typographyArticleSummary)
	case typographyArticleMetadataSizeName:
		return typographySize(typographyArticleMetadata)
	case typographyMetadataSizeName:
		return typographySize(typographyMetadata)
	case typographyStateSizeName:
		return typographySize(typographyState)
	case theme.SizeNameText:
		return 14 * currentTypographyScale()
	case theme.SizeNamePadding:
		return designSpaceMedium
	case theme.SizeNameInnerPadding:
		return designSpaceLarge
	case theme.SizeNameInlineIcon:
		return 22
	case theme.SizeNameMenuRadius:
		return designRadiusControl
	}
	return theme.DefaultTheme().Size(n)
}

func currentTypographyScale() float32 {
	return typographyScaleForApp(fyne.CurrentApp())
}

func typographyScaleForApp(app fyne.App) float32 {
	if app == nil {
		return 1
	}
	switch textSizePreferenceValue(app) {
	case largeTextSize:
		return largerTextScale
	case largerTextSize:
		return largestTextScale
	default:
		return 1
	}
}

func textSizePreferenceValue(app fyne.App) string {
	if app == nil {
		return standardTextSize
	}
	if value := app.Preferences().String(textSizePreference); value == standardTextSize || value == largeTextSize || value == largerTextSize {
		return value
	}
	if app.Preferences().Bool(largerTextPreference) {
		return largeTextSize
	}
	return standardTextSize
}

func typographySize(role typographyRole) float32 {
	role = platformTypographyRole(role)
	return role.size * currentTypographyScale()
}

func brandAccent(variant fyne.ThemeVariant) color.Color {
	if variant == theme.VariantLight {
		return color.NRGBA{R: 0xE8, G: 0xAA, B: 0x90, A: 0xFF}
	}
	return color.NRGBA{R: 0xED, G: 0xB2, B: 0x99, A: 0xFF}
}

func brandAccentTint(variant fyne.ThemeVariant, alpha uint8) color.NRGBA {
	accent := color.NRGBAModel.Convert(brandAccent(variant)).(color.NRGBA)
	accent.A = alpha
	return accent
}

func mutedErrorColor(value color.Color, variant fyne.ThemeVariant) color.Color {
	base := color.NRGBAModel.Convert(value).(color.NRGBA)
	hue, saturation, lightness := rgbToHSL(float64(base.R)/0xFF, float64(base.G)/0xFF, float64(base.B)/0xFF)
	hue = math.Mod(hue+8, 360)
	saturation *= 0.55
	if variant == theme.VariantDark {
		lightness = max(lightness, 0.57)
	} else {
		lightness = min(lightness, 0.45)
	}
	red, green, blue := hslToRGB(hue, saturation, lightness)
	return color.NRGBA{
		R: uint8(math.Round(red * 0xFF)),
		G: uint8(math.Round(green * 0xFF)),
		B: uint8(math.Round(blue * 0xFF)),
		A: base.A,
	}
}

func rgbToHSL(red, green, blue float64) (hue, saturation, lightness float64) {
	maxValue := max(red, green, blue)
	minValue := min(red, green, blue)
	delta := maxValue - minValue
	lightness = (maxValue + minValue) / 2
	if delta == 0 {
		return 0, 0, lightness
	}

	if lightness > 0.5 {
		saturation = delta / (2 - maxValue - minValue)
	} else {
		saturation = delta / (maxValue + minValue)
	}
	switch maxValue {
	case red:
		hue = (green - blue) / delta
		if green < blue {
			hue += 6
		}
	case green:
		hue = (blue-red)/delta + 2
	case blue:
		hue = (red-green)/delta + 4
	}
	hue *= 60
	return hue, saturation, lightness
}

func hslToRGB(hue, saturation, lightness float64) (red, green, blue float64) {
	chroma := (1 - math.Abs(2*lightness-1)) * saturation
	secondary := chroma * (1 - math.Abs(math.Mod(hue/60, 2)-1))
	match := lightness - chroma/2
	switch {
	case hue < 60:
		red, green = chroma, secondary
	case hue < 120:
		red, green = secondary, chroma
	case hue < 180:
		green, blue = chroma, secondary
	case hue < 240:
		green, blue = secondary, chroma
	case hue < 300:
		red, blue = secondary, chroma
	default:
		red, blue = chroma, secondary
	}
	return red + match, green + match, blue + match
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

func cardHoverColor() color.Color { return systemColor(theme.ColorNameHover) }

func lineColor() color.Color { return systemColor(theme.ColorNameSeparator) }
