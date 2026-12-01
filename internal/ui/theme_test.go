package ui

import (
	"image/color"
	"math"
	"runtime"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	fyneTest "fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"github.com/clemilsonazevedo/look-news/go-tray/internal/native"
)

func TestThemeUsesOpaqueSystemBackground(t *testing.T) {
	for _, variant := range []fyne.ThemeVariant{theme.VariantLight, theme.VariantDark} {
		for _, name := range []fyne.ThemeColorName{theme.ColorNameBackground, theme.ColorNameInputBackground, theme.ColorNameMenuBackground} {
			got := NewTheme().Color(name, variant)
			_, _, _, gotA := got.RGBA()
			if gotA != 0xffff {
				t.Errorf("surface %q for variant %v has alpha %04x, want opaque", name, variant, gotA)
			}
		}
	}
}

func TestThemeTextContrastMeetsAccessibleMinimum(t *testing.T) {
	nativeTheme := NewTheme().(lookTheme)
	for _, variant := range []fyne.ThemeVariant{theme.VariantLight, theme.VariantDark} {
		for name, look := range map[string]lookTheme{
			"native":   nativeTheme,
			"fallback": newLookTheme(native.SemanticPalette{}, native.SemanticPalette{}),
		} {
			background := look.Color(theme.ColorNameBackground, variant)
			for _, text := range []struct {
				name  fyne.ThemeColorName
				color color.Color
			}{
				{theme.ColorNameForeground, look.Color(theme.ColorNameForeground, variant)},
				{articleSummaryColorName, look.Color(articleSummaryColorName, variant)},
				{articleMetadataSecondaryColorName, look.Color(articleMetadataSecondaryColorName, variant)},
				{articleMetadataTertiaryColorName, look.Color(articleMetadataTertiaryColorName, variant)},
				{statusMetadataColorName, look.Color(statusMetadataColorName, variant)},
			} {
				if ratio := contrastRatio(
					color.NRGBAModel.Convert(text.color).(color.NRGBA),
					color.NRGBAModel.Convert(background).(color.NRGBA),
				); ratio < 4.5 {
					t.Errorf("%s text %q contrast in variant %v = %.2f:1, want at least 4.5:1", name, text.name, variant, ratio)
				}
			}
		}
	}
}

func TestThemeUsesNativeColorsOrFyneSemanticFallbacks(t *testing.T) {
	look := NewTheme()
	for _, variant := range []fyne.ThemeVariant{theme.VariantLight, theme.VariantDark} {
		palette, available := native.ResolveSemanticPalette(variant == theme.VariantDark)
		if runtime.GOOS == "darwin" && !available {
			t.Fatalf("native semantic palette for variant %v is unavailable on macOS", variant)
		}
		if runtime.GOOS != "darwin" && available {
			t.Fatalf("native semantic palette for variant %v should be unavailable outside macOS", variant)
		}
		for _, test := range []struct {
			name     fyne.ThemeColorName
			native   color.Color
			fallback fyne.ThemeColorName
		}{
			{theme.ColorNameBackground, palette.Background, theme.ColorNameBackground},
			{theme.ColorNameInputBackground, palette.ControlBackground, theme.ColorNameInputBackground},
			{theme.ColorNameForeground, palette.Foreground, theme.ColorNameForeground},
			{theme.ColorNameDisabled, palette.Disabled, theme.ColorNameDisabled},
			{theme.ColorNameSeparator, palette.Separator, theme.ColorNameSeparator},
			{theme.ColorNameSelection, palette.Selection, theme.ColorNameSelection},
			{theme.ColorNameSuccess, palette.Success, theme.ColorNameSuccess},
			{theme.ColorNameWarning, palette.Warning, theme.ColorNameWarning},
		} {
			want := test.native
			if want == nil {
				want = theme.DefaultTheme().Color(test.fallback, variant)
			}
			if got := color.NRGBAModel.Convert(look.Color(test.name, variant)).(color.NRGBA); got != color.NRGBAModel.Convert(want).(color.NRGBA) {
				t.Errorf("theme color %q for variant %v = %v, want native/fallback %v", test.name, variant, got, want)
			}
		}
		baseError := palette.Error
		if baseError == nil {
			baseError = theme.DefaultTheme().Color(theme.ColorNameError, variant)
		}
		if got, want := color.NRGBAModel.Convert(look.Color(theme.ColorNameError, variant)).(color.NRGBA), color.NRGBAModel.Convert(mutedErrorColor(baseError, variant)).(color.NRGBA); got != want {
			t.Errorf("theme error color for variant %v = %v, want muted semantic color %v", variant, got, want)
		}
	}
}

func TestThemeUsesMutedErrorColorForBothVariants(t *testing.T) {
	look := NewTheme()
	for _, variant := range []fyne.ThemeVariant{theme.VariantLight, theme.VariantDark} {
		palette, _ := native.ResolveSemanticPalette(variant == theme.VariantDark)
		base := palette.Error
		if base == nil {
			base = theme.DefaultTheme().Color(theme.ColorNameError, variant)
		}
		baseColor := color.NRGBAModel.Convert(base).(color.NRGBA)
		got := color.NRGBAModel.Convert(look.Color(theme.ColorNameError, variant)).(color.NRGBA)

		if got == baseColor {
			t.Errorf("error color for variant %v remains the unmodified semantic red %v", variant, got)
		}
		if colorChroma(got) >= colorChroma(baseColor) {
			t.Errorf("error color for variant %v chroma = %d, want less than semantic red chroma %d", variant, colorChroma(got), colorChroma(baseColor))
		}
		if got.R <= got.G || got.R <= got.B {
			t.Errorf("error color for variant %v = %v, want to retain a red error hue", variant, got)
		}
		if got.A != baseColor.A {
			t.Errorf("error color for variant %v alpha = %d, want unchanged alpha %d", variant, got.A, baseColor.A)
		}
		background := color.NRGBAModel.Convert(look.Color(theme.ColorNameBackground, variant)).(color.NRGBA)
		if ratio := contrastRatio(got, background); ratio < 4.5 {
			t.Errorf("error text contrast for variant %v = %.2f:1, want at least 4.5:1", variant, ratio)
		}
	}
}

func colorChroma(value color.NRGBA) uint8 {
	minChannel := min(value.R, value.G, value.B)
	maxChannel := max(value.R, value.G, value.B)
	return maxChannel - minChannel
}

func contrastRatio(first, second color.NRGBA) float64 {
	firstLuminance := relativeLuminance(first)
	secondLuminance := relativeLuminance(second)
	if firstLuminance < secondLuminance {
		firstLuminance, secondLuminance = secondLuminance, firstLuminance
	}
	return (firstLuminance + 0.05) / (secondLuminance + 0.05)
}

func relativeLuminance(value color.NRGBA) float64 {
	linear := func(channel uint8) float64 {
		component := float64(channel) / 0xFF
		if component <= 0.04045 {
			return component / 12.92
		}
		return math.Pow((component+0.055)/1.055, 2.4)
	}
	return 0.2126*linear(value.R) + 0.7152*linear(value.G) + 0.0722*linear(value.B)
}

func TestThemeHidesScrollBarsAndBuiltInShadows(t *testing.T) {
	for _, variant := range []fyne.ThemeVariant{theme.VariantLight, theme.VariantDark} {
		for _, name := range []fyne.ThemeColorName{theme.ColorNameShadow, theme.ColorNameScrollBar} {
			_, _, _, alpha := NewTheme().Color(name, variant).RGBA()
			if alpha != 0 {
				t.Errorf("theme color %q alpha for variant %v = %d, want transparent", name, variant, alpha)
			}
		}
	}
}

func TestThemeFallsBackToFyneSemanticColors(t *testing.T) {
	for _, variant := range []fyne.ThemeVariant{theme.VariantLight, theme.VariantDark} {
		look := lookTheme{}
		for _, name := range []fyne.ThemeColorName{
			theme.ColorNameBackground,
			theme.ColorNameInputBackground,
			theme.ColorNameForeground,
			theme.ColorNameDisabled,
			theme.ColorNameSeparator,
			theme.ColorNameSelection,
			theme.ColorNameSuccess,
			theme.ColorNameWarning,
		} {
			if got, want := color.NRGBAModel.Convert(look.Color(name, variant)).(color.NRGBA), color.NRGBAModel.Convert(theme.DefaultTheme().Color(name, variant)).(color.NRGBA); got != want {
				t.Errorf("fallback color %q for variant %v = %v, want Fyne %v", name, variant, got, want)
			}
		}
		baseError := theme.DefaultTheme().Color(theme.ColorNameError, variant)
		if got, want := color.NRGBAModel.Convert(look.Color(theme.ColorNameError, variant)).(color.NRGBA), color.NRGBAModel.Convert(mutedErrorColor(baseError, variant)).(color.NRGBA); got != want {
			t.Errorf("fallback error color for variant %v = %v, want muted Fyne semantic color %v", variant, got, want)
		}

		for _, test := range []struct {
			name fyne.ThemeColorName
			base fyne.ThemeColorName
		}{
			{articleSummaryColorName, theme.ColorNameForeground},
			{articleMetadataSecondaryColorName, theme.ColorNameForeground},
			{articleMetadataTertiaryColorName, theme.ColorNameForeground},
			{articleSeparatorColorName, theme.ColorNameSeparator},
			{statusMetadataColorName, theme.ColorNameForeground},
		} {
			if got, want := color.NRGBAModel.Convert(look.Color(test.name, variant)).(color.NRGBA), color.NRGBAModel.Convert(theme.DefaultTheme().Color(test.base, variant)).(color.NRGBA); got != want {
				t.Errorf("fallback color %q for variant %v = %v, want Fyne %q (%v)", test.name, variant, got, test.base, want)
			}
		}
	}
}

func TestArticleThemeColors(t *testing.T) {
	look := NewTheme()
	for _, variant := range []fyne.ThemeVariant{theme.VariantLight, theme.VariantDark} {
		source := look.Color(articleAccentColorName, variant)
		expectedPeach := color.NRGBA{R: 0xE8, G: 0xAA, B: 0x90, A: 0xFF}
		if variant == theme.VariantDark {
			expectedPeach = color.NRGBA{R: 0xED, G: 0xB2, B: 0x99, A: 0xFF}
		}
		if got := color.NRGBAModel.Convert(source).(color.NRGBA); got != expectedPeach {
			t.Errorf("article source color for variant %v = %v, want %v", variant, got, expectedPeach)
		}

		palette, _ := native.ResolveSemanticPalette(variant == theme.VariantDark)
		for _, test := range []struct {
			name     fyne.ThemeColorName
			native   color.Color
			fallback fyne.ThemeColorName
		}{
			{articleSummaryColorName, palette.SecondaryForeground, theme.ColorNameDisabled},
			{articleMetadataSecondaryColorName, palette.SecondaryForeground, theme.ColorNameDisabled},
			{articleMetadataTertiaryColorName, palette.TertiaryForeground, theme.ColorNameDisabled},
			{articleSeparatorColorName, palette.Separator, theme.ColorNameSeparator},
			{statusMetadataColorName, palette.SecondaryForeground, theme.ColorNameDisabled},
		} {
			want := test.native
			if want == nil {
				want = theme.DefaultTheme().Color(test.fallback, variant)
			}
			if got := color.NRGBAModel.Convert(look.Color(test.name, variant)).(color.NRGBA); got != color.NRGBAModel.Convert(want).(color.NRGBA) {
				t.Errorf("semantic color %q for variant %v = %v, want native/fallback %v", test.name, variant, got, want)
			}
		}
	}
}

func TestThemeIconsFollowVariant(t *testing.T) {
	for _, test := range []struct {
		variant fyne.ThemeVariant
		light   fyne.Resource
		dark    fyne.Resource
	}{
		{theme.VariantLight, icEyeLight, icEye},
		{theme.VariantDark, icEyeLight, icEye},
		{theme.VariantLight, icInfoLight, icInfo},
		{theme.VariantDark, icInfoLight, icInfo},
	} {
		want := test.dark
		if test.variant == theme.VariantLight {
			want = test.light
		}
		if got := themeIcon(test.variant, test.light, test.dark).Name(); got != want.Name() {
			t.Errorf("icon for variant %v = %q, want %q", test.variant, got, want.Name())
		}
	}
}

func TestPrimaryActionUsesPeachWithReadableForeground(t *testing.T) {
	for _, variant := range []fyne.ThemeVariant{theme.VariantLight, theme.VariantDark} {
		primary := color.NRGBAModel.Convert(NewTheme().Color(theme.ColorNamePrimary, variant)).(color.NRGBA)
		expectedPeach := color.NRGBA{R: 0xE8, G: 0xAA, B: 0x90, A: 0xFF}
		if variant == theme.VariantDark {
			expectedPeach = color.NRGBA{R: 0xED, G: 0xB2, B: 0x99, A: 0xFF}
		}
		if primary != expectedPeach {
			t.Errorf("primary color for variant %v = %v, want peach", variant, primary)
		}
		foreground := color.NRGBAModel.Convert(NewTheme().Color(theme.ColorNameForegroundOnPrimary, variant)).(color.NRGBA)
		if foreground == primary {
			t.Errorf("primary foreground for variant %v must contrast with the button background", variant)
		}
	}
}

func TestThemeUses22PointInlineIcons(t *testing.T) {
	if got, want := NewTheme().Size(theme.SizeNameInlineIcon), float32(22); got != want {
		t.Errorf("inline icon size = %v, want %v points", got, want)
	}
}

func TestTypographyRolesUseConsistentThemeSizesAndDefaultFonts(t *testing.T) {
	for _, test := range []struct {
		name string
		role typographyRole
		size float32
		bold bool
	}{
		{"screen title", typographyScreenTitle, 17, true},
		{"article title", typographyArticleTitle, 13, true},
		{"article summary", typographyArticleSummary, 11, false},
		{"metadata", typographyMetadata, 10.5, false},
		{"state", typographyState, 12, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			if test.role.size != test.size {
				t.Errorf("role size = %v, want %v", test.role.size, test.size)
			}
			if test.role.style != (fyne.TextStyle{Bold: test.bold}) {
				t.Errorf("role style = %+v, want bold=%v", test.role.style, test.bold)
			}
			if got := (lookTheme{}).Size(test.role.sizeName); got != test.size {
				t.Errorf("theme size for role = %v, want %v", got, test.size)
			}
		})
	}

	for _, style := range []fyne.TextStyle{{}, {Bold: true}, {Italic: true}} {
		got := lookTheme{}.Font(style)
		want := theme.DefaultTheme().Font(style)
		if got == nil || want == nil || got.Name() != want.Name() || string(got.Content()) != string(want.Content()) {
			t.Errorf("font for style %+v = %v, want default Fyne font %v", style, got, want)
		}
	}
}

func TestThemeUsesBrandAccentForHoverInBothVariants(t *testing.T) {
	look := NewTheme()
	for _, variant := range []fyne.ThemeVariant{theme.VariantLight, theme.VariantDark} {
		hover := color.NRGBAModel.Convert(look.Color(theme.ColorNameHover, variant)).(color.NRGBA)
		accent := color.NRGBAModel.Convert(look.Color(theme.ColorNamePrimary, variant)).(color.NRGBA)
		if hover.R != accent.R || hover.G != accent.G || hover.B != accent.B {
			t.Errorf("hover color for variant %v = %v, want brand hue %v", variant, hover, accent)
		}
		if hover.A < 0x70 || hover.A == 0xFF {
			t.Errorf("hover color for variant %v alpha = %d, want a visible translucent peach highlight", variant, hover.A)
		}
	}

	app := fyneTest.NewApp()
	app.Settings().SetTheme(look)
	t.Cleanup(app.Quit)
	variant := app.Settings().ThemeVariant()
	if got, want := color.NRGBAModel.Convert(cardHoverColor()).(color.NRGBA), color.NRGBAModel.Convert(look.Color(theme.ColorNameHover, variant)).(color.NRGBA); got != want {
		t.Errorf("card hover color = %v, want shared theme hover color %v", got, want)
	}
}

func TestThemeUsesNativePopupMenuCornerRadius(t *testing.T) {
	if got, want := NewTheme().Size(theme.SizeNameMenuRadius), float32(8); got != want {
		t.Errorf("menu corner radius = %v, want %v points", got, want)
	}
}

func TestThemeUnifiesArticleMenuSurfaceAndHighlight(t *testing.T) {
	look := NewTheme()
	for _, variant := range []fyne.ThemeVariant{theme.VariantLight, theme.VariantDark} {
		menuBackground := color.NRGBAModel.Convert(look.Color(theme.ColorNameMenuBackground, variant)).(color.NRGBA)
		controlBackground := color.NRGBAModel.Convert(look.Color(theme.ColorNameInputBackground, variant)).(color.NRGBA)
		if menuBackground != controlBackground {
			t.Errorf("menu background for variant %v = %v, want shared control surface %v", variant, menuBackground, controlBackground)
		}

		focus := color.NRGBAModel.Convert(look.Color(theme.ColorNameFocus, variant)).(color.NRGBA)
		wantFocus := brandAccentTint(variant, 0x70)
		if focus != wantFocus {
			t.Errorf("menu focus for variant %v = %v, want subtle brand highlight %v", variant, focus, wantFocus)
		}
	}

	for _, size := range []struct {
		name fyne.ThemeSizeName
		want float32
	}{
		{theme.SizeNameText, 14},
		{theme.SizeNameInlineIcon, 22},
		{theme.SizeNamePadding, 6},
		{theme.SizeNameInnerPadding, 8},
		{theme.SizeNameMenuRadius, 8},
	} {
		if got := look.Size(size.name); got != size.want {
			t.Errorf("menu style size %q = %v, want %v", size.name, got, size.want)
		}
	}
}

func TestBrandAccentIsSeparateFromStatusColors(t *testing.T) {
	for _, variant := range []fyne.ThemeVariant{theme.VariantLight, theme.VariantDark} {
		accent := color.NRGBAModel.Convert(lookTheme{}.Color(theme.ColorNamePrimary, variant)).(color.NRGBA)
		for _, name := range []fyne.ThemeColorName{theme.ColorNameSuccess, theme.ColorNameWarning, theme.ColorNameError} {
			if got := color.NRGBAModel.Convert(NewTheme().Color(name, variant)).(color.NRGBA); got == accent {
				t.Errorf("status color %q for variant %v uses the brand accent %v", name, variant, accent)
			}
		}
	}
}

func TestToolbarIconsRenderVisiblePixels(t *testing.T) {
	app := fyneTest.NewApp()
	t.Cleanup(app.Quit)

	for name, resource := range map[string]fyne.Resource{
		"refresh":         icRefresh,
		"refresh-rotated": refreshIconFrames()[3],
		"settings":        icSettings,
	} {
		t.Run(name, func(t *testing.T) {
			icon := canvas.NewImageFromResource(resource)
			icon.FillMode = canvas.ImageFillContain
			icon.Resize(fyne.NewSize(32, 32))
			window := fyneTest.NewTempWindow(t, icon)
			window.Resize(fyne.NewSize(32, 32))
			window.Show()

			rendered := window.Canvas().Capture()
			background := color.NRGBAModel.Convert(app.Settings().Theme().Color(theme.ColorNameBackground, app.Settings().ThemeVariant())).(color.NRGBA)
			for y := rendered.Bounds().Min.Y; y < rendered.Bounds().Max.Y; y++ {
				for x := rendered.Bounds().Min.X; x < rendered.Bounds().Max.X; x++ {
					pixel := color.NRGBAModel.Convert(rendered.At(x, y)).(color.NRGBA)
					if pixel != background {
						return
					}
				}
			}
			t.Fatal("icon rendered no visible pixels")
		})
	}
}
