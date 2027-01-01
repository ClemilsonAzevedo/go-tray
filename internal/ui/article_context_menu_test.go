package ui

import (
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	fyneTest "fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/clemilsonazevedo/look-news/go-tray/internal/news"
)

func TestArticleContextMenuOpensAndCopiesValidatedLink(t *testing.T) {
	app := fyneTest.NewApp()
	t.Cleanup(app.Quit)

	const link = "https://example.com/article"
	var opened string
	var copied string
	menu := articleContextMenu(link, func(value string) { opened = value }, func(value string) { copied = value })
	if menu == nil {
		t.Fatal("valid article link should have a context menu")
	}
	if len(menu.Items) != 4 {
		t.Fatalf("context menu has %d items, want open, copy, separator, and read actions", len(menu.Items))
	}
	if got, want := menu.Items[0].Label, "Abrir no navegador"; got != want {
		t.Errorf("first context action = %q, want %q", got, want)
	}
	if got, want := menu.Items[1].Label, "Copiar link"; got != want {
		t.Errorf("second context action = %q, want %q", got, want)
	}
	if !menu.Items[2].IsSeparator {
		t.Error("context menu should separate link actions from read state")
	}
	if got, want := menu.Items[3].Label, "Marcar como lida"; got != want {
		t.Errorf("read context action = %q, want %q", got, want)
	}
	openShortcut, ok := menu.Items[0].Shortcut.(fyne.KeyboardShortcut)
	if !ok || openShortcut.Key() != fyne.KeyReturn {
		t.Error("open action should show the Return shortcut")
	}
	copyShortcut, ok := menu.Items[1].Shortcut.(fyne.KeyboardShortcut)
	if !ok || copyShortcut.Key() != fyne.KeyC {
		t.Error("copy action should show the Command/Control+C shortcut")
	}
	menu.Items[0].Action()
	menu.Items[1].Action()
	if opened != link {
		t.Errorf("opened link = %q, want %q", opened, link)
	}
	if copied != link {
		t.Errorf("copied link = %q, want %q", copied, link)
	}
	if !articleIsRead(link) {
		t.Fatal("opening an article should mark it as read")
	}
	if got, want := menu.Items[3].Label, "Marcar como não lida"; got != want {
		t.Fatalf("read action after opening article = %q, want %q", got, want)
	}
	menu.Items[3].Action()
	if got, want := menu.Items[3].Label, "Marcar como lida"; got != want {
		t.Errorf("read action after marking article = %q, want %q", got, want)
	}
	if got := articleContextMenu(link, func(string) {}, func(string) {}).Items[3].Label; got != "Marcar como lida" {
		t.Errorf("read state was not retained when reopening the menu: %q", got)
	}

	for _, invalid := range []string{"file:///tmp/article", "https:///missing-host", "not a URL"} {
		if got := articleContextMenu(invalid, func(string) {}, func(string) {}); got != nil {
			t.Errorf("invalid link %q should not have a context menu", invalid)
		}
	}
}

func TestArticleContextMenuUsesRoomyVisualStyle(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	menu := articleContextMenu("https://example.com/article", func(string) {}, func(string) {})
	for _, index := range []int{0, 1, 3} {
		if menu.Items[index].Icon == nil {
			t.Errorf("article menu action %q has no icon", menu.Items[index].Label)
		}
	}

	popup := widget.NewMenu(menu)
	label := canvas.NewText(menu.Items[0].Label, app.Settings().Theme().Color(theme.ColorNameForeground, theme.VariantLight))
	label.TextSize = app.Settings().Theme().Size(theme.SizeNameText)
	wantHeight := label.MinSize().Height + 2*8
	if got := popup.Items[0].MinSize().Height; got != wantHeight {
		t.Errorf("article menu action height = %v, want roomy row height %v", got, wantHeight)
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
		if got := app.Settings().Theme().Size(size.name); got != size.want {
			t.Errorf("article menu style size %q = %v, want %v", size.name, got, size.want)
		}
	}
}

func TestArticleReadStatePersistsAndUpdatesIndicatorAndTypography(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	const link = "https://example.com/read-state"
	row := articleRowForVariant(news.Article{Link: link, Source: "Example", Title: "Story"}, func(string) {}, theme.VariantLight)
	dot := findArticleReadIndicator(t, row)
	item := articleTappable(row)
	if !dot.Visible() {
		t.Fatal("unread article should show the peach novelty indicator")
	}
	state := articleRowStateFor(row)
	if state == nil {
		t.Fatal("article row should expose its state")
	}
	title := findCanvasText(state.body.Objects[1], "Story")
	if title == nil || !title.TextStyle.Bold {
		t.Fatal("unread article title should use the stronger weight")
	}
	sourceMetadataWidth := func() float32 {
		header := state.body.Objects[0].(*fyne.Container)
		return header.Objects[0].MinSize().Width
	}
	initialSourceMetadataWidth := sourceMetadataWidth()
	if !strings.Contains(item.AccessibilityLabel(), "Estado: não lida") {
		t.Fatalf("unread article accessible name = %q, want unread state", item.AccessibilityLabel())
	}
	item.contextMenu.Items[3].Action()
	if !articleIsRead(link) {
		t.Fatal("marking the article as read should persist its local read state")
	}
	if dot.Visible() {
		t.Fatal("marking the article as read should hide its novelty indicator immediately")
	}
	title = findCanvasText(state.body.Objects[1], "Story")
	if title == nil || title.TextStyle.Bold {
		t.Error("read article title should use regular weight")
	}
	if got := sourceMetadataWidth(); got != initialSourceMetadataWidth {
		t.Errorf("source metadata width after marking article read = %v, want unchanged width %v", got, initialSourceMetadataWidth)
	}
	if !strings.Contains(item.AccessibilityLabel(), "Estado: lida") || strings.Contains(item.AccessibilityLabel(), "Estado: não lida") {
		t.Errorf("read article accessible name = %q, want updated read state", item.AccessibilityLabel())
	}
	newRow := articleRowForVariant(news.Article{Link: link, Source: "Example", Title: "Story"}, func(string) {}, theme.VariantLight)
	if findArticleReadIndicator(t, newRow).Visible() {
		t.Fatal("a rebuilt article row should restore its persisted read state")
	}
	newState := articleRowStateFor(newRow)
	if newState == nil {
		t.Fatal("rebuilt article should expose its persisted read state")
	}
	if title := findCanvasText(newState.body.Objects[1], "Story"); title == nil || title.TextStyle.Bold {
		t.Fatal("rebuilt read article title should use regular weight")
	}
	item.contextMenu.Items[3].Action()
	if articleIsRead(link) || !dot.Visible() {
		t.Fatal("marking the article unread should clear its state and restore the novelty indicator")
	}
	if title := findCanvasText(state.body.Objects[1], "Story"); title == nil || !title.TextStyle.Bold {
		t.Error("unread article title should return to the stronger weight")
	}
	if got := sourceMetadataWidth(); got != initialSourceMetadataWidth {
		t.Errorf("source metadata width after marking article unread = %v, want original width %v", got, initialSourceMetadataWidth)
	}
	header := state.body.Objects[0].(*fyne.Container)
	availableWidth := state.width - 2*articleRowHorizontalPadding
	if got := header.MinSize().Width; got > availableWidth {
		t.Errorf("unread article header width = %v, want at most %v", got, availableWidth)
	}
}

func findArticleReadIndicator(t *testing.T, object fyne.CanvasObject) *canvas.Circle {
	t.Helper()
	if indicator, ok := object.(*canvas.Circle); ok {
		return indicator
	}
	if current, ok := object.(*fyne.Container); ok {
		for _, child := range current.Objects {
			if indicator := findArticleReadIndicatorIfPresent(child); indicator != nil {
				return indicator
			}
		}
	}
	t.Fatal("article row should contain a novelty indicator")
	return nil
}

func findArticleReadIndicatorIfPresent(object fyne.CanvasObject) *canvas.Circle {
	if indicator, ok := object.(*canvas.Circle); ok {
		return indicator
	}
	if current, ok := object.(*tappable); ok {
		return findArticleReadIndicatorIfPresent(current.content)
	}
	if current, ok := object.(*fyne.Container); ok {
		for _, child := range current.Objects {
			if indicator := findArticleReadIndicatorIfPresent(child); indicator != nil {
				return indicator
			}
		}
	}
	return nil
}

func TestArticleContextMenuPreservesPrimaryTapAndRowLayout(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	const link = "https://example.com/article"
	var opened string
	copyFeedback := 0
	var readStateChanges []bool
	row := articleRowForVariantWithReadState(
		news.Article{Link: link, Title: "Story"},
		func(value string) { opened = value },
		theme.VariantLight,
		func(read bool) { readStateChanges = append(readStateChanges, read) },
		func() { copyFeedback++ },
	)
	container, ok := row.(*fyne.Container)
	if !ok || len(container.Objects) != 2 {
		t.Fatalf("article row = %#v, want tappable content and separator only", row)
	}
	item, ok := container.Objects[0].(*tappable)
	if !ok || item.contextMenu == nil {
		t.Fatalf("article content = %#v, want a tappable row with context actions", container.Objects[0])
	}
	rowHeight := row.MinSize().Height
	item.Tapped(nil)
	if opened != link {
		t.Errorf("primary tap opened %q, want %q", opened, link)
	}
	if !articleIsRead(link) {
		t.Error("opening an article by primary tap should mark it as read")
	}
	if got, want := readStateChanges, []bool{true}; !slices.Equal(got, want) {
		t.Errorf("read-state changes after opening article = %v, want %v", got, want)
	}
	item.contextMenu.Items[0].Action()
	item.contextMenu.Items[1].Action()
	if got := app.Clipboard().Content(); got != link {
		t.Errorf("copied link = %q, want %q", got, link)
	}
	if copyFeedback != 1 {
		t.Errorf("copy feedback callback count = %d, want 1", copyFeedback)
	}
	item.contextMenu.Items[3].Action()
	if got, want := readStateChanges, []bool{true, true, false}; !slices.Equal(got, want) {
		t.Errorf("read-state changes after context menu = %v, want %v", got, want)
	}
	if got := row.MinSize().Height; got != rowHeight {
		t.Errorf("row height after context actions = %v, want unchanged height %v", got, rowHeight)
	}
}

func TestOpeningArticleFromContextMenuMarksItRead(t *testing.T) {
	app := fyneTest.NewApp()
	t.Cleanup(app.Quit)

	const link = "https://example.com/opened-from-menu"
	menu := articleContextMenu(link, func(string) {}, func(string) {})
	menu.Items[0].Action()
	if !articleIsRead(link) {
		t.Fatal("opening an article from its context menu should mark it as read")
	}
}

func TestArticleContextMenuOpensOnSecondaryTap(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	row := articleRowForVariant(news.Article{Link: "https://example.com/article", Title: "Story"}, func(string) {}, theme.VariantLight)
	window := fyneTest.NewTempWindow(t, row)
	window.Show()

	container := row.(*fyne.Container)
	item := container.Objects[0].(*tappable)
	item.TappedSecondary(&fyne.PointEvent{AbsolutePosition: fyne.NewPos(20, 20)})
	if window.Canvas().Overlays().Top() == nil {
		t.Fatal("secondary tap should display the article context menu")
	}
}
