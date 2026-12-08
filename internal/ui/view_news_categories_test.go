package ui

import (
	"context"
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"github.com/clemilsonazevedo/look-news/go-tray/internal/news"
)

func TestNewsCategorySelectionUpdatesRenderedArticles(t *testing.T) {
	app := test.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)
	if err := saveCategories(app.Preferences(), []newsCategory{{Name: "Cloud", Sources: []string{"https://aws.example/feed.xml"}}}); err != nil {
		t.Fatalf("save categories: %v", err)
	}

	view := &newsView{
		app:           app,
		client:        &categoryTestService{},
		list:          container.NewVBox(),
		categoryChips: container.New(&categorySegmentsLayout{}),
		motionReduced: func() bool { return true },
	}
	articles := []news.Article{
		{Title: "AWS", SourceURL: "https://aws.example/feed.xml"},
		{Title: "Cloudflare", SourceURL: "https://cloudflare.example/rss"},
	}
	view.showArticles(articles)
	view.selectCategory("Cloud")

	if len(view.rendered) != 1 || view.rendered[0].Title != "AWS" {
		t.Fatalf("articles rendered for Cloud = %#v, want only AWS", view.rendered)
	}
	view.selectCategory("")
	if len(view.rendered) != len(articles) {
		t.Errorf("articles rendered for All = %#v, want %d articles", view.rendered, len(articles))
	}
	if calls := view.client.(*categoryTestService).fetchCalls; calls != 0 {
		t.Errorf("FetchArticles calls after local category selection = %d, want 0", calls)
	}
}

func TestCategorySelectionIndicatorAndChipHoverAreThemeAware(t *testing.T) {
	app := test.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	for _, variant := range []fyne.ThemeVariant{theme.VariantLight, theme.VariantDark} {
		selected := newCategoryChip("Cloud", true, variant, nil)
		unselected := newCategoryChip("Cloud", false, variant, nil)
		selected.motionReduced = func() bool { return true }
		selected.setHovered(true)
		selectedColor := color.NRGBAModel.Convert(categoryChipSurfaceColor(variant, true)).(color.NRGBA)
		unselectedColor := color.NRGBAModel.Convert(unselected.background.FillColor).(color.NRGBA)
		if hoveredColor := color.NRGBAModel.Convert(selected.background.FillColor).(color.NRGBA); !settingsColorsEqual(hoveredColor, settingsHoverColor(variant)) {
			t.Errorf("hovered category chip for theme %v has surface %v, want shared hover color %v", variant, hoveredColor, settingsHoverColor(variant))
		}
		if selectedColor == unselectedColor || selectedColor.A == 0 {
			t.Errorf("selection indicator for theme %v = %v, want a visible highlight distinct from %v", variant, selectedColor, unselectedColor)
		}
	}
}

func TestCategorySelectionAnimationSlidesSharedIndicator(t *testing.T) {
	app := test.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	indicator := canvas.NewRectangle(categoryChipSurfaceColor(theme.VariantLight, true))
	layout := &categorySegmentsLayout{indicator: indicator}
	segments := []fyne.CanvasObject{
		indicator,
		canvas.NewText("Todas", color.White),
		canvas.NewText("Engenharia", color.White),
		canvas.NewText("Cloud", color.White),
	}
	chips := container.New(layout, segments...)
	view := &newsView{
		app:                   app,
		categoryChips:         chips,
		categorySegmentLayout: layout,
		motionReduced:         func() bool { return false },
	}
	chips.Resize(fyne.NewSize(300, 40))
	layout.Layout(segments, chips.Size())

	view.animateCategorySelection(2)
	if view.categorySelectionAnimation != nil {
		view.stopCategorySelectionAnimation()
	}
	layout.selectionPosition = interpolatedCategoryPosition(0, 2, 0.5)
	if got := layout.selectionPosition; got <= 0 || got >= 2 {
		t.Errorf("indicator position halfway through animation = %v, want between 0 and 2", got)
	}
	layout.Layout(segments, chips.Size())
	if got := indicator.Position().X; got != 102 {
		t.Errorf("indicator x-position halfway through animation = %v, want 102", got)
	}
	layout.selectionPosition = interpolatedCategoryPosition(0, 2, 1)
	layout.Layout(segments, chips.Size())
	if got := indicator.Position().X; got != 202 {
		t.Errorf("indicator x-position after selecting third tab = %v, want 202", got)
	}
	view.motionReduced = func() bool { return true }
	view.animateCategorySelection(0)
	if view.categorySelectionAnimation != nil || layout.selectionPosition != 0 {
		t.Errorf("reduced-motion selection state = animation %v, position %v; want no animation at position 0", view.categorySelectionAnimation, layout.selectionPosition)
	}
}

func TestCategorySegmentsUseContinuousEqualWidths(t *testing.T) {
	segments := []fyne.CanvasObject{
		canvas.NewText("Todas", color.White),
		canvas.NewText("Engenharia", color.White),
		canvas.NewText("Cloud", color.White),
	}

	layout := &categorySegmentsLayout{}
	segmentSize := fyne.Size{}
	for _, segment := range segments {
		segmentSize = segmentSize.Max(segment.MinSize())
	}
	if got, want := layout.MinSize(segments), fyne.NewSize(segmentSize.Width*3, segmentSize.Height); got != want {
		t.Fatalf("segment minimum size = %v, want %v", got, want)
	}
	layout.Layout(segments, fyne.NewSize(300, 40))
	for i, segment := range segments {
		if got, want := segment.Position(), fyne.NewPos(float32(i)*100, 0); got != want {
			t.Errorf("segment %d position = %v, want %v", i, got, want)
		}
		if got, want := segment.Size(), fyne.NewSize(100, 40); got != want {
			t.Errorf("segment %d size = %v, want %v", i, got, want)
		}
	}
}

func TestCategorySelectorScrollsHorizontallyWhenTabsOverflow(t *testing.T) {
	app := test.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	segments := make([]fyne.CanvasObject, 8)
	for index := range segments {
		segments[index] = newCategoryChip("Categoria longa", index == 0, theme.VariantLight, nil)
	}
	chips := container.New(&categorySegmentsLayout{}, segments...)
	selector, track, scroll := newCategorySelector(chips, theme.VariantLight)
	selectorContainer, ok := selector.(*fyne.Container)
	if !ok {
		t.Fatalf("category selector type = %T, want *fyne.Container", selector)
	}
	if _, ok := selectorContainer.Layout.(*categorySelectorLayout); !ok {
		t.Fatalf("category selector layout = %T, want categorySelectorLayout", selectorContainer.Layout)
	}
	if len(selectorContainer.Objects) != 2 {
		t.Fatalf("category selector layers = %d, want background and themed scroll", len(selectorContainer.Objects))
	}
	themeOverride, ok := selectorContainer.Objects[1].(*container.ThemeOverride)
	if !ok {
		t.Fatalf("category selector scroll type = %T, want *container.ThemeOverride", selectorContainer.Objects[1])
	}
	if themeOverride.Content != scroll {
		t.Fatalf("theme override content = %T, want category scroll", themeOverride.Content)
	}
	for _, sizeName := range []fyne.ThemeSizeName{theme.SizeNameScrollBar, theme.SizeNameScrollBarSmall} {
		if got := themeOverride.Theme.Size(sizeName); got != 0 {
			t.Errorf("themed scrollbar size %q = %v, want 0", sizeName, got)
		}
	}
	for _, colorName := range []fyne.ThemeColorName{theme.ColorNameScrollBar, theme.ColorNameScrollBarBackground} {
		if got := color.NRGBAModel.Convert(themeOverride.Theme.Color(colorName, theme.VariantLight)).(color.NRGBA); got.A != 0 {
			t.Errorf("themed scrollbar color %q = %v, want transparent", colorName, got)
		}
	}
	window := test.NewTempWindow(t, selector)
	window.Resize(fyne.NewSize(220, 48))
	window.Show()

	if scroll.Direction != container.ScrollHorizontalOnly {
		t.Fatalf("category selector scroll direction = %v, want horizontal only", scroll.Direction)
	}
	if got, want := color.NRGBAModel.Convert(track.FillColor).(color.NRGBA), color.NRGBAModel.Convert(categorySelectorTrackColor(theme.VariantLight)).(color.NRGBA); got != want {
		t.Errorf("selector track = %v, want theme-aware track surface %v", got, want)
	}
	if scroll.Content.Size().Width <= scroll.Size().Width {
		t.Fatalf("category content width %v does not overflow viewport width %v", scroll.Content.Size().Width, scroll.Size().Width)
	}
	scroll.ScrollToOffset(fyne.NewPos(100, 0))
	if scroll.Offset.X <= 0 {
		t.Errorf("horizontal scroll offset = %v, want positive offset", scroll.Offset.X)
	}
}

func TestCategorySelectorTrackDiffersFromPopoverBackground(t *testing.T) {
	app := test.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	for _, variant := range []fyne.ThemeVariant{theme.VariantLight, theme.VariantDark} {
		_, track, _ := newCategorySelector(container.NewHBox(), variant)
		trackColor := color.NRGBAModel.Convert(track.FillColor).(color.NRGBA)
		backgroundColor := color.NRGBAModel.Convert(systemColorForVariant(theme.ColorNameBackground, variant)).(color.NRGBA)
		if trackColor == backgroundColor {
			t.Errorf("selector track for theme %v matches the popover background %v", variant, backgroundColor)
		}
	}
}

type categoryTestService struct {
	fetchCalls int
}

func (s *categoryTestService) FetchArticles(context.Context, []string) (news.Response, error) {
	s.fetchCalls++
	return news.Response{}, nil
}

func (*categoryTestService) ValidateFeed(context.Context, string) error { return nil }
