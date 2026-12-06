package ui

import (
	"net/url"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type aboutView struct {
	content       *fyne.Container
	name          *canvas.Text
	version       *canvas.Text
	icon          *widget.Icon
	description   *widget.Label
	creator       *widget.Label
	portfolioLink *widget.Hyperlink
	projectLink   *widget.Hyperlink
}

func aboutContent(app fyne.App) *aboutView {
	variant := app.Settings().ThemeVariant()
	view := &aboutView{
		name:    canvas.NewText(appName, systemColorForVariant(theme.ColorNameForeground, variant)),
		version: canvas.NewText("versão "+appVersion, systemColorForVariant(theme.ColorNameDisabled, variant)),
		icon:    widget.NewIcon(themeIcon(variant, icEyePeachLight, icEyePeach)),
		description: labelWithTypography(
			"Agregador de feeds RSS e Atom para a barra de menus. Reúne notícias recentes e abre artigos no navegador.",
			fyne.TextAlignCenter,
			typographyArticleSummary,
		),
		creator: labelWithTypography("Clemilson Azevedo · Engenheiro de software", fyne.TextAlignCenter, typographyMetadata),
		portfolioLink: widget.NewHyperlinkWithStyle(
			"Portfólio",
			&url.URL{Scheme: "https", Host: "clema.dev"},
			fyne.TextAlignCenter,
			fyne.TextStyle{},
		),
		projectLink: widget.NewHyperlinkWithStyle(
			"Site do Look News",
			&url.URL{Scheme: "https", Host: "look-news.clema.dev"},
			fyne.TextAlignCenter,
			fyne.TextStyle{},
		),
	}
	view.description.Wrapping = fyne.TextWrapWord
	view.portfolioLink.SizeName = typographyMetadata.sizeName
	view.projectLink.SizeName = typographyMetadata.sizeName
	applyTypography(view.name, typographyScreenTitle)
	applyTypography(view.version, typographyMetadata)

	links := container.NewHBox(view.portfolioLink, view.projectLink)
	view.content = container.NewPadded(
		container.NewVBox(
			layout.NewSpacer(),
			container.NewCenter(container.NewGridWrap(fyne.NewSize(48, 48), view.icon)),
			container.NewCenter(view.name),
			container.NewCenter(view.version),
			view.description,
			view.creator,
			container.NewCenter(links),
			layout.NewSpacer(),
		),
	)
	return view
}

func (v *aboutView) refreshTheme(variant fyne.ThemeVariant) {
	v.name.Color = systemColorForVariant(theme.ColorNameForeground, variant)
	v.name.Refresh()
	v.version.Color = systemColorForVariant(theme.ColorNameDisabled, variant)
	v.version.Refresh()
	v.icon.SetResource(themeIcon(variant, icEyePeachLight, icEyePeach))
}
