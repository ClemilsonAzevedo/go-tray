package ui

import (
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
)

const articleReadStatePreference = "articles-read"

func articleContextMenu(link string, open, copyLink func(string), readChanged ...func(bool)) *fyne.Menu {
	if !isValidArticleURL(link) || open == nil || copyLink == nil {
		return nil
	}
	var updateReadItem func(bool)
	openItem := fyne.NewMenuItem(
		"Abrir no navegador", func() {
			if setArticleRead(link, true) {
				updateReadItem(true)
				if len(readChanged) > 0 && readChanged[0] != nil {
					readChanged[0](true)
				}
			}
			open(link)
		},
	)
	openItem.Icon = iconForAction(iconExternalLink, currentThemeVariant())
	openItem.Shortcut = &desktop.CustomShortcut{KeyName: fyne.KeyReturn}
	copyItem := fyne.NewMenuItem("Copiar link", func() { copyLink(link) })
	copyItem.Icon = iconForAction(iconCopyLink, currentThemeVariant())
	copyItem.Shortcut = &desktop.CustomShortcut{KeyName: fyne.KeyC, Modifier: fyne.KeyModifierShortcutDefault}
	readItem := fyne.NewMenuItem("", nil)
	updateReadItem = func(isRead bool) {
		readItem.Icon = iconForAction(iconReadState, currentThemeVariant())
		if isRead {
			readItem.Label = "Marcar como não lida"
		} else {
			readItem.Label = "Marcar como lida"
		}
		readItem.Action = func() {
			nextReadState := !articleIsRead(link)
			if !setArticleRead(link, nextReadState) {
				return
			}
			updateReadItem(nextReadState)
			if len(readChanged) > 0 && readChanged[0] != nil {
				readChanged[0](nextReadState)
			}
		}
	}
	updateReadItem(articleIsRead(link))
	return fyne.NewMenu("", openItem, copyItem, fyne.NewMenuItemSeparator(), readItem)
}

func articleIsRead(link string) bool {
	if !isValidArticleURL(link) {
		return false
	}
	app := fyne.CurrentApp()
	if app == nil {
		return false
	}
	return slices.Contains(app.Preferences().StringList(articleReadStatePreference), link)
}

func setArticleRead(link string, isRead bool) bool {
	if !isValidArticleURL(link) {
		return false
	}
	app := fyne.CurrentApp()
	if app == nil {
		return false
	}
	preferences := app.Preferences()
	readLinks := preferences.StringList(articleReadStatePreference)
	updated := slices.DeleteFunc(
		slices.Clone(readLinks), func(current string) bool {
			return current == link
		},
	)
	if isRead {
		updated = append(updated, link)
	}
	preferences.SetStringList(articleReadStatePreference, updated)
	return true
}
