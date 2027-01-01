package ui

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"strings"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
	"github.com/clemilsonazevedo/look-news/go-tray/internal/native"
)

type iconAction string

const (
	iconRefresh      iconAction = "refresh"
	iconAddFeed      iconAction = "add-feed"
	iconSettings     iconAction = "settings"
	iconExternalLink iconAction = "external-link"
	iconCopyLink     iconAction = "copy-link"
	iconReadState    iconAction = "read-state"
	iconBack         iconAction = "back"
	iconChevronRight iconAction = "chevron-right"
	iconInfo         iconAction = "info"
	iconClose        iconAction = "close"
	iconDelete       iconAction = "delete"
	iconWarning      iconAction = "warning"
	iconOffline      iconAction = "offline"
)

type iconDefinition struct {
	symbol   string
	fallback fyne.Resource
	color    fyne.ThemeColorName
}

var actionIcons = map[iconAction]iconDefinition{
	iconRefresh:      {symbol: "arrow.clockwise", fallback: icRefresh, color: articleMetadataSecondaryColorName},
	iconAddFeed:      {symbol: "plus", fallback: icAdd, color: theme.ColorNamePrimary},
	iconSettings:     {symbol: "gearshape", fallback: icSettings, color: articleMetadataSecondaryColorName},
	iconExternalLink: {symbol: "arrow.up.right", fallback: icExternal, color: articleMetadataSecondaryColorName},
	iconCopyLink:     {symbol: "doc.on.doc", fallback: icCopy, color: articleMetadataSecondaryColorName},
	iconReadState:    {symbol: "checkmark.circle", fallback: icRead, color: articleMetadataSecondaryColorName},
	iconBack:         {symbol: "chevron.left", fallback: icBack, color: articleMetadataSecondaryColorName},
	iconChevronRight: {symbol: "chevron.right", fallback: icChevronRight, color: articleMetadataSecondaryColorName},
	iconInfo:         {symbol: "info.circle", fallback: icInfo, color: articleMetadataSecondaryColorName},
	iconClose:        {symbol: "xmark", fallback: icClose, color: articleMetadataSecondaryColorName},
	iconDelete:       {symbol: "trash", fallback: icDelete, color: theme.ColorNameError},
	iconWarning:      {symbol: "exclamationmark.triangle", fallback: icWarning, color: theme.ColorNameWarning},
	iconOffline:      {symbol: "wifi.slash", fallback: icWifiSlash, color: articleMetadataSecondaryColorName},
}

var themeIconSymbols = map[fyne.ThemeIconName]string{
	theme.IconNameCancel:              "xmark.circle",
	theme.IconNameConfirm:             "checkmark.circle",
	theme.IconNameDelete:              "trash",
	theme.IconNameSearch:              "magnifyingglass",
	theme.IconNameSearchReplace:       "text.magnifyingglass",
	theme.IconNameMenu:                "line.3.horizontal",
	theme.IconNameMenuExpand:          "chevron.down",
	theme.IconNameCheckButton:         "square",
	theme.IconNameCheckButtonChecked:  "checkmark.square",
	theme.IconNameCheckButtonFill:     "checkmark.square.fill",
	theme.IconNameCheckButtonPartial:  "minus.square",
	theme.IconNameRadioButton:         "circle",
	theme.IconNameRadioButtonChecked:  "largecircle.fill.circle",
	theme.IconNameRadioButtonFill:     "largecircle.fill.circle",
	theme.IconNameColorAchromatic:     "circle.lefthalf.filled",
	theme.IconNameColorChromatic:      "circle.hexagongrid.fill",
	theme.IconNameColorPalette:        "paintpalette",
	theme.IconNameContentAdd:          "plus",
	theme.IconNameContentRemove:       "minus",
	theme.IconNameContentCut:          "scissors",
	theme.IconNameContentCopy:         "doc.on.doc",
	theme.IconNameContentPaste:        "doc.on.clipboard",
	theme.IconNameContentClear:        "xmark.circle",
	theme.IconNameContentRedo:         "arrow.uturn.forward",
	theme.IconNameContentUndo:         "arrow.uturn.backward",
	theme.IconNameInfo:                "info.circle",
	theme.IconNameQuestion:            "questionmark.circle",
	theme.IconNameWarning:             "exclamationmark.triangle",
	theme.IconNameError:               "xmark.octagon",
	theme.IconNameBrokenImage:         "photo",
	theme.IconNameDocument:            "doc",
	theme.IconNameDocumentCreate:      "doc.badge.plus",
	theme.IconNameDocumentPrint:       "printer",
	theme.IconNameDocumentSave:        "square.and.arrow.down",
	theme.IconNameDragCornerIndicator: "arrow.up.left.and.arrow.down.right",
	theme.IconNameMoreHorizontal:      "ellipsis",
	theme.IconNameMoreVertical:        "ellipsis.vertical",
	theme.IconNameMailAttachment:      "paperclip",
	theme.IconNameMailCompose:         "square.and.pencil",
	theme.IconNameMailForward:         "arrowshape.turn.up.right",
	theme.IconNameMailReply:           "arrowshape.turn.up.left",
	theme.IconNameMailReplyAll:        "arrowshape.turn.up.left.2",
	theme.IconNameMailSend:            "paperplane",
	theme.IconNameMediaMusic:          "music.note",
	theme.IconNameMediaPhoto:          "photo",
	theme.IconNameMediaVideo:          "video",
	theme.IconNameMediaFastForward:    "forward.end.fill",
	theme.IconNameMediaFastRewind:     "backward.end.fill",
	theme.IconNameMediaPause:          "pause.fill",
	theme.IconNameMediaPlay:           "play.fill",
	theme.IconNameMediaRecord:         "record.circle",
	theme.IconNameMediaReplay:         "arrow.counterclockwise",
	theme.IconNameMediaSkipNext:       "forward.end",
	theme.IconNameMediaSkipPrevious:   "backward.end",
	theme.IconNameMediaStop:           "stop.fill",
	theme.IconNameMoveDown:            "arrow.down",
	theme.IconNameMoveUp:              "arrow.up",
	theme.IconNameNavigateBack:        "chevron.left",
	theme.IconNameNavigateNext:        "chevron.right",
	theme.IconNameArrowDropDown:       "chevron.down",
	theme.IconNameArrowDropUp:         "chevron.up",
	theme.IconNameFile:                "doc",
	theme.IconNameFileApplication:     "app.dashed",
	theme.IconNameFileAudio:           "waveform",
	theme.IconNameFileImage:           "photo",
	theme.IconNameFileText:            "doc.text",
	theme.IconNameFileVideo:           "video",
	theme.IconNameFolder:              "folder",
	theme.IconNameFolderNew:           "folder.badge.plus",
	theme.IconNameFolderOpen:          "folder",
	theme.IconNameHelp:                "questionmark.circle",
	theme.IconNameHistory:             "clock.arrow.circlepath",
	theme.IconNameHome:                "house",
	theme.IconNameSettings:            "gearshape",
	theme.IconNameStorage:             "externaldrive",
	theme.IconNameViewZoomFit:         "arrow.up.left.and.arrow.down.right",
	theme.IconNameViewZoomIn:          "plus.magnifyingglass",
	theme.IconNameViewZoomOut:         "minus.magnifyingglass",
	theme.IconNameViewRestore:         "arrow.down.right.and.arrow.up.left",
	theme.IconNameDownload:            "square.and.arrow.down",
	theme.IconNameVolumeDown:          "speaker.wave.1",
	theme.IconNameVolumeMute:          "speaker.slash",
	theme.IconNameVolumeUp:            "speaker.wave.3",
	theme.IconNameUpload:              "square.and.arrow.up",
	theme.IconNameVisibility:          "eye",
	theme.IconNameVisibilityOff:       "eye.slash",
	theme.IconNameComputer:            "desktopcomputer",
	theme.IconNameDesktop:             "macmini",
	theme.IconNameAccount:             "person.crop.circle",
	theme.IconNameCalendar:            "calendar",
	theme.IconNameLogin:               "person.crop.circle.badge.checkmark",
	theme.IconNameLogout:              "rectangle.portrait.and.arrow.right",
	theme.IconNameList:                "list.bullet",
	theme.IconNameGrid:                "square.grid.2x2",
	theme.IconNameWindowClose:         "xmark",
	theme.IconNameWindowMaximize:      "arrow.up.left.and.arrow.down.right",
	theme.IconNameWindowMinimize:      "minus",
}

type symbolCacheKey struct {
	symbol       string
	fallbackName string
	tint         color.NRGBA
}

type symbolIconProvider struct {
	mu     sync.Mutex
	render func(string, color.NRGBA) ([]byte, bool)
	cache  map[symbolCacheKey]fyne.Resource
}

var systemSymbolIcons = newSymbolIconProvider(renderSystemSymbolPNG)

func newSymbolIconProvider(render func(string, color.NRGBA) ([]byte, bool)) *symbolIconProvider {
	return &symbolIconProvider{
		render: render,
		cache:  make(map[symbolCacheKey]fyne.Resource),
	}
}

func (p *symbolIconProvider) icon(symbol string, fallback fyne.Resource, tint color.Color) fyne.Resource {
	if fallback == nil {
		return nil
	}
	tintColor := color.NRGBAModel.Convert(tint).(color.NRGBA)
	key := symbolCacheKey{symbol: symbol, fallbackName: fallback.Name(), tint: tintColor}

	p.mu.Lock()
	defer p.mu.Unlock()
	if cached, ok := p.cache[key]; ok {
		return cached
	}

	if p.render != nil {
		if data, available := p.render(symbol, tintColor); available && len(data) > 0 {
			resource := fyne.NewStaticResource(symbol+".png", data)
			p.cache[key] = resource
			return resource
		}
	}

	resource := tintSVGIcon(fallback, tintColor)
	p.cache[key] = resource
	return resource
}

func iconForAction(action iconAction, variant fyne.ThemeVariant) fyne.Resource {
	definition, ok := actionIcons[action]
	if !ok {
		return nil
	}
	tint := systemColorForVariant(definition.color, variant)
	if tint == nil {
		tint = theme.DefaultTheme().Color(theme.ColorNameDisabled, variant)
	}
	return systemSymbolIcons.icon(definition.symbol, definition.fallback, tint)
}

func systemThemeIcon(name fyne.ThemeIconName, variant fyne.ThemeVariant) fyne.Resource {
	fallback := theme.DefaultTheme().Icon(name)
	symbol, ok := themeIconSymbols[name]
	if !ok || fallback == nil {
		return fallback
	}

	colorName := theme.ColorNameForeground
	switch name {
	case theme.IconNameConfirm:
		colorName = theme.ColorNameSuccess
	case theme.IconNameDelete, theme.IconNameError:
		colorName = theme.ColorNameError
	case theme.IconNameWarning:
		colorName = theme.ColorNameWarning
	}
	tint := systemColorForVariant(colorName, variant)
	if tint == nil {
		tint = theme.DefaultTheme().Color(theme.ColorNameForeground, variant)
	}
	return systemSymbolIcons.icon(symbol, fallback, tint)
}

func renderSystemSymbolPNG(symbol string, tint color.NRGBA) ([]byte, bool) {
	data, available := native.RenderSymbolPNG(symbol)
	if !available {
		return nil, false
	}
	colored, err := tintSymbolPNG(data, tint)
	if err != nil {
		return nil, false
	}
	return colored, true
}

func tintSymbolPNG(data []byte, tint color.NRGBA) ([]byte, error) {
	source, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	tintedImage := image.NewNRGBA(source.Bounds())
	for y := source.Bounds().Min.Y; y < source.Bounds().Max.Y; y++ {
		for x := source.Bounds().Min.X; x < source.Bounds().Max.X; x++ {
			_, _, _, alpha := source.At(x, y).RGBA()
			pixelAlpha := uint8((alpha + 128) / 257)
			pixelAlpha = uint8(uint16(pixelAlpha) * uint16(tint.A) / 0xFF)
			tintedImage.SetNRGBA(x, y, color.NRGBA{R: tint.R, G: tint.G, B: tint.B, A: pixelAlpha})
		}
	}
	var output bytes.Buffer
	if err := png.Encode(&output, tintedImage); err != nil {
		return nil, err
	}
	return output.Bytes(), nil
}

func tintSVGIcon(resource fyne.Resource, tint color.NRGBA) fyne.Resource {
	content := string(resource.Content())
	attribute := `stroke="`
	start := strings.Index(content, attribute)
	if start < 0 {
		return resource
	}
	start += len(attribute)
	end := strings.IndexByte(content[start:], '"')
	if end < 0 {
		return resource
	}
	end += start
	stroke := fmt.Sprintf("#%02X%02X%02X", tint.R, tint.G, tint.B)
	content = content[:start] + stroke + content[end:]
	return fyne.NewStaticResource(resource.Name(), []byte(content))
}
