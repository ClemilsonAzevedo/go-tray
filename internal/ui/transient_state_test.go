package ui

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	fyneTest "fyne.io/fyne/v2/test"
)

func TestResetTransientStateUnfocusesCurrentArticle(t *testing.T) {
	app := fyneTest.NewApp()
	t.Cleanup(app.Quit)

	row := newTappable(canvas.NewText("Artigo", color.Black), canvas.NewRectangle(color.Transparent), nil, "Artigo")
	content := container.NewVBox(row)
	navigator := newPageNavigator(content)
	view := &newsView{
		app:         app,
		content:     content,
		navigator:   navigator,
		articleRows: []*tappable{row},
	}
	window := fyneTest.NewTempWindow(t, navigator.content)
	window.Show()
	window.Canvas().Focus(row)
	if got := window.Canvas().Focused(); got != row {
		t.Fatal("test setup did not focus the article")
	}

	view.resetTransientState()

	if got := window.Canvas().Focused(); got != nil {
		t.Errorf("focused object after reset = %T, want no focused object", got)
	}
}
