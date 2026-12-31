package ui

import (
	"runtime"
	"testing"

	fyneTest "fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
)

func TestArticleTypographyUsesPlatformProfile(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	wantTitleSize := typographyArticleTitle.size
	wantSummarySize := typographyArticleSummary.size
	if runtime.GOOS == "darwin" {
		wantTitleSize++
		wantSummarySize++
	}

	for _, test := range []struct {
		name string
		role typographyRole
		want float32
	}{
		{name: "title", role: typographyArticleTitle, want: wantTitleSize},
		{name: "summary", role: typographyArticleSummary, want: wantSummarySize},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := typographySize(test.role); got != test.want {
				t.Errorf("typographySize(%s) = %v, want %v", test.name, got, test.want)
			}
		})
	}
}

func TestNewsStatusActionUsesConfiguredTypography(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	app.Preferences().SetString(textSizePreference, largeTextSize)
	t.Cleanup(app.Quit)

	card := newsStatusCard(theme.VariantLight, iconOffline, "Falha", "", "Tentar novamente", func() {})
	label := findCanvasText(card, "Tentar novamente")
	if label == nil {
		t.Fatal("status action label not found")
	}
	if got, want := label.TextSize, typographySize(typographyMetadata); got != want {
		t.Errorf("status action text size = %v, want configured size %v", got, want)
	}
}
