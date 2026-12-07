package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
)

func (v *newsView) rebuildCategoryChips() {
	v.rebuildCategoryChipsForVariant(currentThemeVariant())
}

func (v *newsView) rebuildCategoryChipsForVariant(variant fyne.ThemeVariant) {
	if v.categoryChips == nil || v.app == nil {
		return
	}
	categories := loadCategories(v.app.Preferences())
	if v.selectedCategory != "" {
		found := false
		for _, category := range categories {
			if category.Name == v.selectedCategory {
				found = true
				break
			}
		}
		if !found {
			v.selectedCategory = ""
		}
	}
	v.categoryChips.Objects = nil
	v.categoryChips.Add(newCategoryChip("Todas", v.selectedCategory == "", variant, func() {
		v.selectCategory("")
	}))
	for _, category := range categories {
		categoryName := category.Name
		v.categoryChips.Add(newCategoryChip(categoryName, v.selectedCategory == categoryName, variant, func() {
			v.selectCategory(categoryName)
		}))
	}
	v.categoryChips.Refresh()
}

func newCategoryChip(name string, selected bool, variant fyne.ThemeVariant, onTapped func()) *tappable {
	text := canvas.NewText(name, systemColorForVariant(theme.ColorNameForeground, variant))
	applyTypography(text, typographyState)
	background := canvas.NewRectangle(color.Transparent)
	background.CornerRadius = 8
	if selected {
		background.FillColor = systemColorForVariant(theme.ColorNameHover, variant)
	}
	content := container.New(
		layout.NewCustomPaddedLayout(6, 6, 12, 12),
		text,
	)
	return newTappable(container.NewStack(background, content), background, onTapped, categoryChipAccessibilityLabel(name, selected))
}

func categoryChipAccessibilityLabel(name string, selected bool) string {
	if selected {
		return "Categoria " + name + ", selecionada"
	}
	return "Filtrar por categoria " + name
}

func (v *newsView) selectCategory(name string) {
	if v.selectedCategory == name {
		return
	}
	v.selectedCategory = name
	v.rebuildCategoryChips()
	if v.articlesLoaded {
		v.showArticlesForSelectedCategory(currentThemeVariant())
	}
}

func (v *newsView) refreshCategoryFilters() {
	v.rebuildCategoryChips()
	if v.articlesLoaded {
		v.renderArticlesForSelectedCategory(currentThemeVariant(), true)
	}
}

func (v *newsView) showArticlesForSelectedCategory(variant fyne.ThemeVariant) {
	v.renderArticlesForSelectedCategory(variant, false)
}

func (v *newsView) renderArticlesForSelectedCategory(variant fyne.ThemeVariant, force bool) {
	if v.app == nil {
		v.showArticlesForVariantWithRefresh(v.sourceArticles, variant, force)
		return
	}
	articles := filterArticlesByCategory(v.sourceArticles, loadCategories(v.app.Preferences()), v.selectedCategory)
	if v.selectedCategory != "" && len(articles) == 0 {
		v.showMessage("Nenhum artigo nesta categoria.")
		return
	}
	v.showArticlesForVariantWithRefresh(articles, variant, force)
}
