package ui

import (
	"image/color"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	fyneTest "fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"github.com/clemilsonazevedo/look-news/go-tray/internal/news"
)

func TestArticleAccessibleNameIncludesCompleteMetadataAndSummary(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	summary := "Resumo integral com informação que não aparece na linha truncada: " + strings.Repeat("notícia importante ", 12)
	article := news.Article{
		Title:   "<b>Educação &amp; café</b>",
		Source:  "Jornal &amp; Região",
		Author:  "Ana <i>Silva</i>",
		Date:    time.Date(2026, 7, 8, 9, 30, 0, 0, time.FixedZone("BRT", -3*60*60)),
		Summary: "<p>" + summary + "</p>",
		Link:    "https://example.com/article",
	}
	row := articleRowForVariant(article, func(string) {}, theme.VariantLight)
	item := articleTappable(row)
	if item == nil {
		t.Fatal("article row should expose its tappable element")
	}
	if got, want := item.AccessibilityRole(), fyne.AccessibleRoleButton; got != want {
		t.Errorf("article row accessibility role = %v, want %v", got, want)
	}
	accessible, ok := any(item).(fyne.Accessible)
	if !ok {
		t.Fatal("article row should implement Fyne accessibility")
	}
	for _, want := range []string{
		"Título: Educação & café",
		"Fonte: Jornal & Região",
		"Autor: Ana Silva",
		"Data: 08/07/2026 09:30",
		strings.TrimSpace(summary),
		"Estado: não lida",
	} {
		if !strings.Contains(accessible.AccessibilityLabel(), want) {
			t.Errorf("accessible article name %q does not include %q", accessible.AccessibilityLabel(), want)
		}
	}
	if got, want := accessible.AccessibilityRole(), fyne.AccessibleRoleButton; got != want {
		t.Errorf("article accessibility role = %q, want %q", got, want)
	}
}

func TestArticleAccessibleNameWithNoMetadataContainsActionAndReadState(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	item := articleTappable(articleRowForVariant(news.Article{}, nil, theme.VariantLight))
	if item == nil {
		t.Fatal("article row should expose its tappable element")
	}
	if got, want := item.AccessibilityLabel(), "Abrir notícia. Estado: não lida"; got != want {
		t.Errorf("accessible name with empty metadata = %q, want %q", got, want)
	}
}

func TestArticleRowUsesSystemHoverColor(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	for _, variant := range []fyne.ThemeVariant{theme.VariantLight, theme.VariantDark} {
		row := articleTappable(articleRowForVariant(news.Article{Link: "https://example.com"}, nil, variant))
		if row == nil {
			t.Fatal("article row should expose its tappable element")
		}
		if row.hoverColor == nil {
			t.Fatal("article row should use the shared system hover color")
		}
		if got, want := color.NRGBAModel.Convert(row.hoverColor()).(color.NRGBA), color.NRGBAModel.Convert(systemColorForVariant(theme.ColorNameHover, variant)).(color.NRGBA); got != want {
			t.Errorf("article hover color for variant %v = %v, want system hover color %v", variant, got, want)
		}
	}
}

func TestArticleRowReflowsForLargerText(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	row := articleRowForVariant(news.Article{
		Title:   strings.Repeat("Notícia importante com título longo ", 3),
		Summary: strings.Repeat("Resumo com informação relevante ", 8),
	}, func(string) {}, theme.VariantLight)
	state := articleRowStateFor(row)
	if state == nil {
		t.Fatal("article row should expose its layout state")
	}
	initialHeight := row.MinSize().Height
	initialTitleSize := findCanvasTexts(state.body.Objects[1])[0].TextSize

	app.Preferences().SetBool(largerTextPreference, true)
	state.rebuild(state.width)
	updatedTitleSize := findCanvasTexts(state.body.Objects[1])[0].TextSize
	if updatedTitleSize <= initialTitleSize {
		t.Errorf("article title size after enabling larger text = %v, want more than %v", updatedTitleSize, initialTitleSize)
	}
	if got := row.MinSize().Height; got <= initialHeight {
		t.Errorf("article row height after enabling larger text = %v, want more than %v", got, initialHeight)
	}
}

func TestArticleAccessibleNameOmitsEmptyMetadata(t *testing.T) {
	label := articleAccessibilityLabel(news.Article{Title: "Apenas título"}, false)
	for _, emptyField := range []string{"Fonte:", "Autor:", "Data:", "Resumo:"} {
		if strings.Contains(label, emptyField) {
			t.Errorf("accessible name %q should omit empty %q field", label, emptyField)
		}
	}
}

func TestArticleRowsUseNaturalHeightsAndSubtleSeparators(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	short := articleRow(news.Article{Title: "Short title"}, func(string) {})
	long := articleRow(news.Article{
		Title:   strings.Repeat("A long headline that must be clamped ", 12),
		Summary: strings.Repeat("A long summary that must fit in two lines ", 12),
	}, func(string) {})

	if got := short.MinSize().Width; got != 0 {
		t.Errorf("row minimum width = %v, want width to be provided by the scroll layout", got)
	}
	if short.MinSize().Height >= long.MinSize().Height {
		t.Errorf("short row height = %v, want less than long row height %v", short.MinSize().Height, long.MinSize().Height)
	}
	row, ok := short.(*fyne.Container)
	if !ok || len(row.Objects) != 2 {
		t.Fatalf("article row = %#v, want tappable content and separator", short)
	}
	if _, ok := row.Objects[0].(*tappable); !ok {
		t.Fatalf("article content = %#v, want tappable row", row.Objects[0])
	}
	separator, ok := row.Objects[1].(*canvas.Rectangle)
	if !ok {
		t.Fatalf("article separator = %#v, want a rectangle", row.Objects[1])
	}
	if got := separator.MinSize().Height; got <= 0 || got > 1 {
		t.Errorf("separator height = %v, want a subtle 1 px line", got)
	}
	item := row.Objects[0].(*tappable)
	if got := color.NRGBAModel.Convert(item.background.FillColor).(color.NRGBA); got != (color.NRGBA{}) {
		t.Errorf("resting row background = %v, want transparent", got)
	}
	if item.background.CornerRadius != 0 {
		t.Errorf("row corner radius = %v, want no card corners", item.background.CornerRadius)
	}
}

func TestArticleRowsAdaptTextAndSeparatorsToAvailableWidth(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	article := news.Article{
		Source:  strings.Repeat("Notícias internacionais ", 12),
		Title:   strings.Repeat("Notícias de ação: educação, café e inovação ", 12),
		Summary: strings.Repeat("Resumo: informação útil, edição e análise ", 12),
	}
	for _, width := range []float32{180, 380, 520} {
		row := articleRowForVariant(article, func(string) {}, theme.VariantLight).(*fyne.Container)
		row.Resize(fyne.NewSize(width, 500))
		row.Refresh()

		if minWidth := row.MinSize().Width; minWidth > width {
			t.Errorf("row minimum width at %v = %v, want it to fit the allocated width", width, minWidth)
		}
		separator := row.Objects[1].(*canvas.Rectangle)
		if separatorWidth := separator.MinSize().Width; separatorWidth > width {
			t.Errorf("separator width at %v = %v, want it to fit the row", width, separatorWidth)
		}

		textWidth := width - 2*articleRowHorizontalPadding
		titleWidth := textWidth - articleExternalIconSize - articleExternalIconSpacing
		for _, text := range findCanvasTexts(row) {
			if text.TextSize == typographyArticleTitle.size && text.TextStyle == typographyArticleTitle.style {
				if measured := measuredTextWidth(text.Text, text.TextSize, text.TextStyle); measured > titleWidth {
					t.Errorf("title line at row width %v measures %v, exceeds available %v: %q", width, measured, titleWidth, text.Text)
				}
			} else if measured := measuredTextWidth(text.Text, text.TextSize, text.TextStyle); measured > textWidth {
				t.Errorf("article text line at row width %v measures %v, exceeds available %v: %q", width, measured, textWidth, text.Text)
			}
		}
	}
}

func TestArticleTextClampsAtTwoLines(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	style := typographyArticleTitle.style
	text := strings.Repeat("Notícias de ação: educação, café e inovação ", 12)
	const titleWidth = 200
	got := clampTextLines(text, titleWidth, 2, typographyArticleTitle.size, style)
	lines := strings.Split(got, "\n")
	if len(lines) > 2 {
		t.Fatalf("clamped title has %d lines, want at most 2: %q", len(lines), got)
	}
	if !strings.Contains(got, "…") {
		t.Fatalf("long title should end in an ellipsis, got %q", got)
	}
	for _, line := range lines {
		if width := measuredTextWidth(line, typographyArticleTitle.size, style); width > titleWidth {
			t.Errorf("line width = %v, exceeds %v: %q", width, titleWidth, line)
		}
	}
}

func TestArticleFieldsFitWithinTwoLines(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	row := articleRow(news.Article{
		Source:  strings.Repeat("Notícias internacionais ", 12),
		Title:   strings.Repeat("Notícias de ação: educação, café e inovação ", 12),
		Summary: strings.Repeat("Resumo: informação útil, edição e análise ", 12),
	}, func(string) {})
	wrapper := row.(*fyne.Container)
	rowWidth := PopoverSize().Width - 2*articleListHorizontalPadding
	textWidth := rowWidth - 2*articleRowHorizontalPadding
	card := wrapper.Objects[0].(*tappable).content.(*fyne.Container)
	paddedContent := card.Objects[1].(*fyne.Container)
	body := paddedContent.Objects[0].(*fyne.Container)
	header := body.Objects[0].(*fyne.Container)
	fields := map[string]*fyne.Container{
		"source":      header.Objects[0].(*fyne.Container).Objects[1].(*fyne.Container).Objects[0].(*fyne.Container),
		"title":       body.Objects[1].(*fyne.Container).Objects[0].(*fyne.Container),
		"description": body.Objects[2].(*fyne.Container),
	}
	maxWidths := map[string]float32{
		"source":      textWidth - header.Objects[2].MinSize().Width - 3*articleHeaderSpacing - articleUnreadIndicatorSize,
		"title":       textWidth - articleExternalIconSize - articleExternalIconSpacing,
		"description": textWidth,
	}
	if got, want := fields["source"].MinSize().Width, maxWidths["source"]; got != want {
		t.Errorf("source flex width = %v, want remaining header width %v", got, want)
	}
	for name, field := range fields {
		if len(field.Objects) > 2 {
			t.Errorf("%s renders %d separate lines, want at most 2", name, len(field.Objects))
		}
		for _, row := range field.Objects {
			line := row.(*fyne.Container).Objects[0].(*canvas.Text)
			if strings.Contains(line.Text, "\n") {
				t.Errorf("%s line still contains a newline: %q", name, line.Text)
			}
			if width := measuredTextWidth(line.Text, line.TextSize, line.TextStyle); width > maxWidths[name] {
				t.Errorf("%s line width = %v, exceeds %v: %q", name, width, maxWidths[name], line.Text)
			}
		}
	}
	for name, field := range fields {
		wantLines := 2
		if name == "source" {
			wantLines = 1
		}
		if len(field.Objects) != wantLines {
			t.Errorf("long %s renders %d lines, want %d", name, len(field.Objects), wantLines)
		}
	}
	lastSourceLine := fields["source"].Objects[0].(*fyne.Container).Objects[0].(*canvas.Text).Text
	if !strings.Contains(lastSourceLine, "…") {
		t.Errorf("long source should be truncated with an ellipsis, got %q", lastSourceLine)
	}
}

func TestArticleFieldsDoNotReserveBlankLines(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	row := articleRow(news.Article{
		Source:  "Source",
		Title:   "Short title",
		Summary: "Short description",
	}, func(string) {})
	wrapper := row.(*fyne.Container)
	card := wrapper.Objects[0].(*tappable).content.(*fyne.Container)
	body := card.Objects[1].(*fyne.Container).Objects[0].(*fyne.Container)
	header := body.Objects[0].(*fyne.Container)
	fields := map[string]*fyne.Container{
		"source":      header.Objects[0].(*fyne.Container).Objects[1].(*fyne.Container).Objects[0].(*fyne.Container),
		"title":       body.Objects[1].(*fyne.Container).Objects[0].(*fyne.Container),
		"description": body.Objects[2].(*fyne.Container),
	}
	for name, field := range fields {
		if len(field.Objects) != 1 {
			t.Errorf("short %s renders %d lines, want only its one line of text", name, len(field.Objects))
			continue
		}
		lines := findCanvasTexts(field)
		if len(lines) != 1 || lines[0].Text == "" {
			t.Errorf("short %s line is empty, want the text without a reserved blank line", name)
		}
	}
}

func TestPlainTextPreservesPortugueseAndEnglishCharacters(t *testing.T) {
	input := "Notícias de ação — café &amp; English news"
	if got, want := plainText(input), "Notícias de ação — café & English news"; got != want {
		t.Fatalf("plainText() = %q, want %q", got, want)
	}

	if got := plainText(string([]byte{'n', 'e', 'w', 's', ' ', 0xff})); got != "news �" {
		t.Fatalf("plainText() should replace invalid UTF-8, got %q", got)
	}
}

func TestArticleFieldsUseEditorialTypography(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	row := articleRowForVariant(news.Article{Source: "Example", Title: "Story title", Summary: "Story summary"}, func(string) {}, theme.VariantLight)
	source := findCanvasText(row, "Example")
	title := findCanvasText(row, "Story title")
	summary := findCanvasText(row, "Story summary")
	if source == nil || title == nil || summary == nil {
		t.Fatalf("article fields not found: source=%v title=%v summary=%v", source, title, summary)
	}

	secondary := color.NRGBAModel.Convert(NewTheme().Color(articleMetadataSecondaryColorName, theme.VariantLight)).(color.NRGBA)
	if got := color.NRGBAModel.Convert(source.Color).(color.NRGBA); got != secondary {
		t.Errorf("source color = %v, want secondary metadata color %v", got, secondary)
	}
	if title.TextSize != typographySize(typographyArticleTitle) || title.TextStyle != typographyArticleTitle.style {
		t.Errorf("title typography = size %v, style %+v; want %+v", title.TextSize, title.TextStyle, typographyArticleTitle)
	}
	if title.TextSize < 14 {
		t.Errorf("title size = %v, want at least 14 pt for comfortable scanning", title.TextSize)
	}
	if source.TextSize != typographySize(typographyArticleMetadata) || source.TextStyle != typographyArticleMetadata.style {
		t.Errorf("source typography = size %v, style %+v; want %+v", source.TextSize, source.TextStyle, typographyArticleMetadata)
	}
	if source.TextSize < 10.5 {
		t.Errorf("source size = %v, want at least 10.5 pt for readable metadata", source.TextSize)
	}
	if summary.TextSize != typographySize(typographyArticleSummary) || summary.TextStyle != typographyArticleSummary.style {
		t.Errorf("summary typography = size %v, style %+v; want %+v", summary.TextSize, summary.TextStyle, typographyArticleSummary)
	}
	if summary.TextSize < 12 {
		t.Errorf("summary size = %v, want at least 12 pt for comfortable reading", summary.TextSize)
	}
	if !title.TextStyle.Bold || title.TextSize <= source.TextSize || title.TextSize <= summary.TextSize {
		t.Errorf("title typography = size %v, style %+v; want the strongest weight and size", title.TextSize, title.TextStyle)
	}
	if got, want := color.NRGBAModel.Convert(summary.Color).(color.NRGBA), color.NRGBAModel.Convert(NewTheme().Color(articleSummaryColorName, theme.VariantLight)).(color.NRGBA); got != want {
		t.Errorf("summary color = %v, want muted color %v", got, want)
	}
	dot := findCanvasCircle(row)
	if dot == nil {
		t.Fatal("article accent indicator was not found")
	}
	if got, want := color.NRGBAModel.Convert(dot.FillColor).(color.NRGBA), color.NRGBAModel.Convert(NewTheme().Color(articleAccentColorName, theme.VariantLight)).(color.NRGBA); got != want {
		t.Errorf("article accent indicator color = %v, want brand accent %v", got, want)
	}
}

func TestArticleHeaderGroupsUnreadIndicatorWithSourceAndKeepsTimeTrailing(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	row := articleRowForVariantWithCategories(
		news.Article{Source: "Go Blog", Title: "Go release"},
		nil,
		theme.VariantLight,
		[]string{"Go"},
		nil,
	)
	state := articleRowStateFor(row)
	if state == nil {
		t.Fatal("article row should expose its layout state")
	}
	header := state.body.Objects[0].(*fyne.Container)
	if len(header.Objects) != 3 {
		t.Fatalf("article header contains %d objects, want source/category, spacer, and time", len(header.Objects))
	}
	sourceMetadata := header.Objects[0].(*fyne.Container)
	if findCanvasCircle(sourceMetadata.Objects[0]) != state.indicator {
		t.Error("unread indicator should lead the source and category metadata")
	}
	sourceCategory := sourceMetadata.Objects[1].(*fyne.Container)
	source := findCanvasText(sourceCategory, "Go Blog")
	if source != nil {
		textWidth := measuredTextWidth(source.Text, source.TextSize, source.TextStyle)
		if got := source.MinSize().Width; got > textWidth+articleHeaderSpacing {
			t.Errorf("source label width = %v, want it close to the rendered text width %v", got, textWidth)
		}
	}
	category := findCanvasText(sourceCategory, "Go")
	if category == nil {
		t.Error("article category should appear after the source and before publication time")
	}
	if findCanvasText(header.Objects[2], "data desconhecida") == nil {
		t.Error("publication time should follow the category")
	}
	for _, text := range findCanvasTexts(header) {
		if text.Text == articleReadStateLabel(false) {
			t.Error("the unread state should be communicated by the leading indicator, not repeated as header text")
		}
	}
	if category != nil && source != nil && category.TextSize >= source.TextSize {
		t.Errorf("category text size = %v, want less prominence than source text size %v", category.TextSize, source.TextSize)
	}

	title := findCanvasText(state.body.Objects[1], "Go release")
	if title == nil || !title.TextStyle.Bold {
		t.Fatal("unread article title should use the stronger text weight")
	}
	state.updateReadState(true)
	readTitle := findCanvasText(state.body.Objects[1], "Go release")
	if readTitle == nil || readTitle.TextStyle.Bold {
		t.Error("read article title should return to the regular text weight")
	}
	if state.indicator.Visible() {
		t.Error("read article should hide its leading unread indicator")
	}
}

func TestArticleHeaderTruncatesLongSourceAndCategoryToFit(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	row := articleRowForVariantWithCategories(
		news.Article{
			Source: strings.Repeat("Fonte internacional ", 10),
			Title:  "Notícia",
		},
		nil,
		theme.VariantLight,
		[]string{strings.Repeat("Tecnologia e ciência ", 10)},
		nil,
	)
	state := articleRowStateFor(row)
	if state == nil {
		t.Fatal("article row should expose its layout state")
	}
	header := state.body.Objects[0].(*fyne.Container)
	sourceMetadata := header.Objects[0].(*fyne.Container)
	sourceCategory := sourceMetadata.Objects[1].(*fyne.Container)
	source := findCanvasTexts(sourceCategory.Objects[0])
	category := findCanvasTexts(sourceCategory.Objects[1])
	if len(source) != 1 || len(category) != 1 {
		t.Fatalf("source/category text lines = %d/%d, want one truncated line each", len(source), len(category))
	}
	if !strings.Contains(source[0].Text, "…") || !strings.Contains(category[0].Text, "…") {
		t.Errorf("long source/category should be truncated: %q / %q", source[0].Text, category[0].Text)
	}
	for _, field := range []struct {
		name      string
		text      *canvas.Text
		allocated float32
	}{
		{name: "source", text: source[0], allocated: sourceCategory.Objects[0].MinSize().Width},
		{name: "category", text: category[0], allocated: sourceCategory.Objects[1].MinSize().Width},
	} {
		if width := measuredTextWidth(field.text.Text, field.text.TextSize, field.text.TextStyle); width > field.allocated {
			t.Errorf("%s text width = %v, exceeds its allocated width %v", field.name, width, field.allocated)
		}
	}
	textWidth := state.width - 2*articleRowHorizontalPadding
	if got := header.MinSize().Width; got > textWidth {
		t.Errorf("article header width = %v, want at most row text width %v", got, textWidth)
	}
}

func TestArticleRowShowsExternalLinkIndicatorAndKeepsRowClickable(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	const link = "https://example.com/article"
	var opened string
	row := articleRowForVariant(news.Article{Link: link, Title: "Story"}, func(value string) { opened = value }, theme.VariantLight)
	state := articleRowStateFor(row)
	if state == nil {
		t.Fatal("article row should expose its layout state")
	}
	titleRow := state.body.Objects[1].(*fyne.Container)
	if got, want := titleRow.Objects[1].MinSize().Width, float32(14); got != want {
		t.Errorf("external-link icon width = %v, want reduced width %v", got, want)
	}
	icon := findCanvasImage(row)
	if icon == nil {
		t.Fatal("article row should show a visual indicator for opening the external link")
	}
	if icon.Visible() {
		t.Fatal("external-link icon should be hidden until the row is hovered")
	}
	if got, symbol, fallback := icon.Resource.Name(), actionIcons[iconExternalLink].symbol, actionIcons[iconExternalLink].fallback.Name(); got != symbol+".png" && got != fallback {
		t.Errorf("external link icon = %q, want SF Symbol %q or SVG fallback %q", got, symbol+".png", fallback)
	}

	wrapper := row.(*fyne.Container)
	item, ok := wrapper.Objects[0].(*tappable)
	if !ok {
		t.Fatalf("article content = %#v, want the whole row to remain tappable", wrapper.Objects[0])
	}
	item.MouseIn(nil)
	if !icon.Visible() {
		t.Fatal("external-link icon should appear while the row is hovered")
	}
	item.MouseOut()
	if icon.Visible() {
		t.Fatal("external-link icon should be hidden after leaving the row")
	}
	item.Tapped(nil)
	if opened != link {
		t.Errorf("opened link = %q, want %q", opened, link)
	}
}

func TestToolbarHoverUsesBrandAndSemanticDangerColors(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	variant := app.Settings().ThemeVariant()
	for _, test := range []struct {
		danger bool
		name   fyne.ThemeColorName
	}{
		{false, theme.ColorNamePrimary},
		{true, theme.ColorNameError},
	} {
		normal := toolbarButtonColor(test.danger, false)
		hovered := toolbarButtonColor(test.danger, true)
		want := color.NRGBAModel.Convert(app.Settings().Theme().Color(test.name, variant)).(color.NRGBA)
		if got := (color.NRGBA{R: hovered.R, G: hovered.G, B: hovered.B}); got != (color.NRGBA{R: want.R, G: want.G, B: want.B}) {
			t.Errorf("danger=%v variant=%v hover hue = %v, want semantic hue %v", test.danger, variant, got, want)
		}
		if hovered.A <= normal.A {
			t.Errorf("danger=%v variant=%v hover alpha = %d, want greater than %d", test.danger, variant, hovered.A, normal.A)
		}
	}
}

func findCanvasCircle(object fyne.CanvasObject) *canvas.Circle {
	if current, ok := object.(*canvas.Circle); ok {
		return current
	}
	if current, ok := object.(*fyne.Container); ok {
		for _, child := range current.Objects {
			if found := findCanvasCircle(child); found != nil {
				return found
			}
		}
	}
	if current, ok := object.(*tappable); ok {
		return findCanvasCircle(current.content)
	}
	return nil
}

func findCanvasImage(object fyne.CanvasObject) *canvas.Image {
	if image, ok := object.(*canvas.Image); ok {
		return image
	}
	if current, ok := object.(*fyne.Container); ok {
		for _, child := range current.Objects {
			if found := findCanvasImage(child); found != nil {
				return found
			}
		}
	}
	if current, ok := object.(*tappable); ok {
		return findCanvasImage(current.content)
	}
	return nil
}

func findCanvasTexts(object fyne.CanvasObject) []*canvas.Text {
	if text, ok := object.(*canvas.Text); ok {
		return []*canvas.Text{text}
	}
	var texts []*canvas.Text
	if current, ok := object.(*fyne.Container); ok {
		for _, child := range current.Objects {
			texts = append(texts, findCanvasTexts(child)...)
		}
	}
	if current, ok := object.(*tappable); ok {
		texts = append(texts, findCanvasTexts(current.content)...)
	}
	return texts
}
