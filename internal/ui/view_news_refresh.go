package ui

import (
	"context"
	"log/slog"
	"slices"
	"time"

	"fyne.io/fyne/v2"
	"github.com/clemilsonazevedo/look-news/go-tray/internal/news"
)

func (v *newsView) refresh() {
	sources := loadSources(v.app)
	if len(sources) == 0 {
		v.cancelCopyFeedback()
		v.refreshID++
		if v.loading {
			v.loading = false
			v.refreshButton.setLoading(false)
		}
		snapshot := articleSnapshot{Articles: []news.Article{}}
		if len(loadSources(v.app)) > 0 {
			snapshot = loadArticleSnapshot(v.app.Preferences())
		} else if cacheErr := saveArticleSnapshot(v.app.Preferences(), snapshot); cacheErr != nil {
			slog.Error("limpar cache de notícias", "error", cacheErr)
		}
		v.render(snapshot, nil)
		return
	}
	if v.loading {
		return
	}
	v.cancelCopyFeedback()

	snapshot := loadArticleSnapshot(v.app.Preferences())

	v.loading = true
	v.publishTrayState()
	v.refreshID++
	refreshID := v.refreshID
	v.refreshButton.setLoading(true)
	v.updated.Text = "atualizando..."
	v.updated.Refresh()
	if len(snapshot.Articles) == 0 {
		v.showMessage("Carregando notícias…")
	} else {
		v.showArticles(snapshot.Articles)
		v.count.Text = articleCount(snapshot.Total)
		v.count.Refresh()
	}

	go func() {
		response, err := v.client.FetchArticles(context.Background(), sources)
		if err == nil {
			updated := response.FetchedAt
			if updated.IsZero() {
				updated = time.Now()
			}
			snapshot = articleSnapshot{
				Articles: response.Articles,
				Total:    response.Total,
				Updated:  updated,
			}
		}
		fyne.Do(func() { v.completeRefresh(refreshID, sources, snapshot, err) })
	}()
}

func (v *newsView) completeRefresh(refreshID uint64, sources []string, snapshot articleSnapshot, err error) {
	if refreshID != v.refreshID {
		return
	}
	v.loading = false
	v.lastAttempt = time.Now()
	v.refreshButton.setLoading(false)
	if !slices.Equal(sources, loadSources(v.app)) {
		v.refresh()
		return
	}
	if err == nil {
		if cacheErr := saveArticleSnapshot(v.app.Preferences(), snapshot); cacheErr != nil {
			slog.Error("salvar cache de notícias", "error", cacheErr)
		}
	}
	v.render(snapshot, err)
}

func (v *newsView) onBackgroundUpdate(sources []string, response news.Response) {
	fyne.Do(func() { v.applyBackgroundUpdate(sources, response) })
}

func (v *newsView) onBackgroundRevalidation(sources []string, active bool) {
	fyne.Do(func() { v.applyBackgroundRevalidation(sources, active) })
}

func (v *newsView) applyBackgroundRevalidation(sources []string, active bool) {
	if v.backgroundRevalidations == nil {
		v.backgroundRevalidations = make(map[string]int)
	}
	key := sourceListKey(sources)
	if active {
		v.backgroundRevalidations[key]++
	} else if v.backgroundRevalidations[key] <= 1 {
		delete(v.backgroundRevalidations, key)
	} else {
		v.backgroundRevalidations[key]--
	}
	v.publishTrayState()
}

func (v *newsView) trayState() TrayState {
	state := TrayState{Loading: v.loading}
	if v.app == nil {
		return state
	}
	sources := loadSources(v.app)
	state.Loading = state.Loading || v.backgroundRevalidations[sourceListKey(sources)] > 0
	state.HasUnread = hasUnreadArticles(v.app.Preferences(), v.rendered)
	return state
}

func (v *newsView) publishTrayState() {
	if v.onTrayStateChanged != nil {
		v.onTrayStateChanged(v.trayState())
	}
}

func (v *newsView) applyBackgroundUpdate(sources []string, response news.Response) {
	if !slices.Equal(sources, loadSources(v.app)) {
		return
	}

	updated := response.FetchedAt
	if updated.IsZero() {
		updated = time.Now()
	}
	if !v.lastUpdated.IsZero() && updated.Before(v.lastUpdated) {
		return
	}

	articles := response.Articles
	if articles == nil {
		articles = []news.Article{}
	}
	snapshot := articleSnapshot{
		Articles: articles,
		Total:    response.Total,
		Updated:  updated,
	}
	if cacheErr := saveArticleSnapshot(v.app.Preferences(), snapshot); cacheErr != nil {
		slog.Error("salvar cache de notícias", "error", cacheErr)
	}
	v.render(snapshot, nil)
}
