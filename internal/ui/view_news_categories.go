package ui

import (
	"image/color"
	"time"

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
	v.stopCategorySelectionAnimation()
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
	if v.categorySegmentLayout != nil && v.categorySegmentLayout.indicator != nil {
		indicator := v.categorySegmentLayout.indicator
		indicator.FillColor = categoryChipSurfaceColor(variant, true)
		indicator.Refresh()
		v.categorySegmentLayout.selectionPosition = float32(selectedCategoryIndex(categories, v.selectedCategory))
		v.categoryChips.Add(indicator)
	}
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
	if v.categorySelectorScroll != nil {
		v.categorySelectorScroll.Refresh()
	}
}

func newCategorySelector(chips *fyne.Container, variant fyne.ThemeVariant) (fyne.CanvasObject, *canvas.Rectangle, *container.Scroll) {
	background := canvas.NewRectangle(categorySelectorTrackColor(variant))
	background.CornerRadius = designRadiusSurface
	scroll := container.NewHScroll(container.New(layout.NewCustomPaddedLayout(designSpaceTiny, designSpaceTiny, designSpaceTiny, designSpaceTiny), chips))
	themedScroll := container.NewThemeOverride(scroll, categoryScrollTheme{Theme: theme.Current()})
	selector := container.New(&categorySelectorLayout{}, background, themedScroll)
	return selector, background, scroll
}

type categoryScrollTheme struct {
	fyne.Theme
}

func (t categoryScrollTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	if name == theme.ColorNameScrollBar || name == theme.ColorNameScrollBarBackground {
		return color.Transparent
	}
	return t.Theme.Color(name, variant)
}

func (t categoryScrollTheme) Size(name fyne.ThemeSizeName) float32 {
	if name == theme.SizeNameScrollBar || name == theme.SizeNameScrollBarSmall {
		return 0
	}
	return t.Theme.Size(name)
}

type categorySelectorLayout struct{}

func (*categorySelectorLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	var size fyne.Size
	for _, object := range objects {
		size = size.Max(object.MinSize())
	}
	return size
}

func (*categorySelectorLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	if len(objects) != 2 {
		return
	}
	background, scroll := objects[0], objects[1]
	background.Resize(size)
	scroll.Resize(size)
}

func categorySelectorTrackColor(variant fyne.ThemeVariant) color.Color {
	background := color.NRGBAModel.Convert(systemColorForVariant(theme.ColorNameBackground, variant)).(color.NRGBA)
	foreground := color.NRGBAModel.Convert(systemColorForVariant(theme.ColorNameForeground, variant)).(color.NRGBA)
	const overlayAlpha = uint16(0x10)
	const maxAlpha = uint16(0xFF)
	blend := func(background, foreground uint8) uint8 {
		return uint8((uint16(background)*(maxAlpha-overlayAlpha) + uint16(foreground)*overlayAlpha) / maxAlpha)
	}
	return color.NRGBA{
		R: blend(background.R, foreground.R),
		G: blend(background.G, foreground.G),
		B: blend(background.B, foreground.B),
		A: 0xFF,
	}
}

type categorySegmentsLayout struct {
	indicator         *canvas.Rectangle
	selectionPosition float32
}

func (l *categorySegmentsLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	objects = l.segments(objects)
	if len(objects) == 0 {
		return fyne.NewSize(0, 0)
	}
	var segmentSize fyne.Size
	for _, object := range objects {
		segmentSize = segmentSize.Max(object.MinSize())
	}
	return fyne.NewSize(segmentSize.Width*float32(len(objects)), segmentSize.Height)
}

func (l *categorySegmentsLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	segments := l.segments(objects)
	if len(segments) == 0 {
		return
	}
	segmentWidth := size.Width / float32(len(segments))
	if l.indicator != nil {
		position := l.selectionPosition
		if position < 0 {
			position = 0
		} else if position > float32(len(segments)-1) {
			position = float32(len(segments) - 1)
		}
		indicatorWidth := segmentWidth - 4
		if indicatorWidth < 0 {
			indicatorWidth = 0
		}
		indicatorHeight := size.Height - 4
		if indicatorHeight < 0 {
			indicatorHeight = 0
		}
		l.indicator.Move(fyne.NewPos(position*segmentWidth+2, 2))
		l.indicator.Resize(fyne.NewSize(indicatorWidth, indicatorHeight))
	}
	for index, object := range segments {
		object.Move(fyne.NewPos(float32(index)*segmentWidth, 0))
		object.Resize(fyne.NewSize(segmentWidth, size.Height))
	}
}

func (l *categorySegmentsLayout) segments(objects []fyne.CanvasObject) []fyne.CanvasObject {
	if l.indicator != nil && len(objects) > 0 && objects[0] == l.indicator {
		return objects[1:]
	}
	return objects
}

func (v *newsView) animateCategorySelection(target float32) {
	if v.categorySegmentLayout == nil || v.categoryChips == nil || v.categorySegmentLayout.indicator == nil {
		return
	}
	v.stopCategorySelectionAnimation()
	segmentLayout := v.categorySegmentLayout
	start := segmentLayout.selectionPosition
	if start == target || v.reduceMotion() {
		segmentLayout.selectionPosition = target
		v.categoryChips.Refresh()
		return
	}
	var animation *fyne.Animation
	animation = fyne.NewAnimation(180*time.Millisecond, func(progress float32) {
		if v.categorySelectionAnimation != animation {
			return
		}
		segmentLayout.selectionPosition = interpolatedCategoryPosition(start, target, progress)
		v.categoryChips.Refresh()
		if progress >= 1 {
			v.categorySelectionAnimation = nil
		}
	})
	v.categorySelectionAnimation = animation
	v.app.Driver().StartAnimation(animation)
}

func interpolatedCategoryPosition(start, target, progress float32) float32 {
	return start + (target-start)*fyne.AnimationEaseInOut(progress)
}

func (v *newsView) stopCategorySelectionAnimation() {
	if v.categorySelectionAnimation != nil {
		v.categorySelectionAnimation.Stop()
		v.categorySelectionAnimation = nil
	}
}

func selectedCategoryIndex(categories []newsCategory, selected string) int {
	if selected == "" {
		return 0
	}
	for index, category := range categories {
		if category.Name == selected {
			return index + 1
		}
	}
	return 0
}

func newCategoryChip(name string, selected bool, variant fyne.ThemeVariant, onTapped func()) *tappable {
	textColor := systemColorForVariant(articleMetadataSecondaryColorName, variant)
	if selected {
		textColor = systemColorForVariant(theme.ColorNameForeground, variant)
	}
	text := canvas.NewText(name, textColor)
	text.Alignment = fyne.TextAlignCenter
	applyTypography(text, typographyState)
	background := canvas.NewRectangle(color.Transparent)
	background.CornerRadius = designRadiusChip
	content := container.New(
		layout.NewCustomPaddedLayout(designSpaceSmall, designSpaceSmall, designSpaceLarge, designSpaceLarge),
		text,
	)
	backgroundInset := container.New(layout.NewCustomPaddedLayout(designSpaceInset, designSpaceInset, designSpaceInset, designSpaceInset), background)
	chip := newTappable(container.NewStack(backgroundInset, content), background, onTapped, categoryChipAccessibilityLabel(name, selected))
	chip.setHoverColor(func() color.Color { return settingsHoverColor(variant) })
	return chip
}

func categoryChipSurfaceColor(variant fyne.ThemeVariant, selected bool) color.Color {
	if !selected {
		return color.Transparent
	}
	foreground := color.NRGBAModel.Convert(systemColorForVariant(theme.ColorNameForeground, variant)).(color.NRGBA)
	if variant == theme.VariantDark {
		foreground.A = 0x48
	} else {
		foreground.A = 0x30
	}
	return foreground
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
	startPosition := float32(0)
	if v.categorySegmentLayout != nil {
		v.stopCategorySelectionAnimation()
		startPosition = v.categorySegmentLayout.selectionPosition
	}
	v.selectedCategory = name
	v.rebuildCategoryChips()
	if v.categorySegmentLayout != nil && v.categorySegmentLayout.indicator != nil {
		targetPosition := v.categorySegmentLayout.selectionPosition
		v.categorySegmentLayout.selectionPosition = startPosition
		v.animateCategorySelection(targetPosition)
	}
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
