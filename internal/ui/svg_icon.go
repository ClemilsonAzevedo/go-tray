package ui

import (
	"fmt"

	"fyne.io/fyne/v2"
)

// ---------------------------------------------------------------- ícones SVG

func svgIcon(name, stroke, body string) fyne.Resource {
	return svgIconWithViewBox(name, stroke, "0 0 24 24", "2", body)
}

func svgIconWithViewBox(name, stroke, viewBox, strokeWidth, body string) fyne.Resource {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="` + viewBox + `" fill="none" stroke="` + stroke +
		`" stroke-width="` + strokeWidth + `" stroke-linecap="round" stroke-linejoin="round">` + body + `</svg>`
	return fyne.NewStaticResource(name+".svg", []byte(svg))
}

func smallSVGIcon(name, stroke, body string) fyne.Resource {
	return svgIconWithViewBox(name, stroke, "-5.14 -5.14 34.28 34.28", "1.5", body)
}

func refreshIconFrames() []fyne.Resource {
	const (
		frameCount = 12
		path       = `<path d="M23 4v6h-6"/><path d="M20.5 15a9 9 0 1 1-2.1-9.4L23 10"/>`
	)
	frames := make([]fyne.Resource, frameCount)
	for frame := range frameCount {
		angle := frame * 360 / frameCount
		body := fmt.Sprintf(`<g transform="rotate(%d 12 12)">%s</g>`, angle, path)
		frames[frame] = svgIconWithViewBox(
			fmt.Sprintf("refresh-%d", angle),
			"#85858D",
			"-5.14 -5.14 34.28 34.28",
			"1.5",
			body,
		)
	}
	return frames
}

var (
	icEye = svgIcon(
		"eye",
		"#F5F5F7",
		`<path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"/><circle cx="12" cy="12" r="3"/>`,
	)
	icEyeLight = svgIcon(
		"eye-light",
		"#625953",
		`<path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"/><circle cx="12" cy="12" r="3"/>`,
	)
	icEyePeach = svgIcon(
		"eye-peach",
		"#EDB299",
		`<path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"/><circle cx="12" cy="12" r="3"/>`,
	)
	icEyePeachLight = svgIcon(
		"eye-peach-light",
		"#E8AA90",
		`<path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"/><circle cx="12" cy="12" r="3"/>`,
	)
	icRefresh  = smallSVGIcon("refresh", "#85858D", `<path d="M23 4v6h-6"/><path d="M20.5 15a9 9 0 1 1-2.1-9.4L23 10"/>`)
	icSettings = smallSVGIcon(
		"settings",
		"#85858D",
		`<line x1="4" y1="6" x2="20" y2="6"/><circle cx="9" cy="6" r="2"/><line x1="4" y1="12" x2="20" y2="12"/><circle cx="15" cy="12" r="2"/><line x1="4" y1="18" x2="20" y2="18"/><circle cx="11" cy="18" r="2"/>`,
	)
	icBack         = smallSVGIcon("back", "#85858D", `<path d="m15 18-6-6 6-6"/>`)
	icChevronRight = smallSVGIcon("chevron-right", "#85858D", `<path d="m9 6 6 6-6 6"/>`)
	icAdd          = smallSVGIcon("add", "#EDB299", `<path d="M12 5v14"/><path d="M5 12h14"/>`)
	//icDone     = smallSVGIcon("done", "#EDB299", `<path d="m5 12 4 4L19 6"/>`)
	icClose    = smallSVGIcon("close", "#85858D", `<path d="m18 6-12 12"/><path d="m6 6 12 12"/>`)
	icExternal = smallSVGIcon(
		"external",
		"#85858D",
		`<path d="M7 17 17 7"/><path d="M7 7h10v10"/>`,
	)
	icCopy = smallSVGIcon(
		"copy",
		"#85858D",
		`<rect x="8" y="8" width="13" height="13" rx="2"/><path d="M16 8V5a2 2 0 0 0-2-2H5a2 2 0 0 0-2 2v9a2 2 0 0 0 2 2h3"/>`,
	)
	icRead = smallSVGIcon(
		"read",
		"#85858D",
		`<circle cx="12" cy="12" r="9"/><path d="m8 12 2.5 2.5L16 9"/>`,
	)
	icDelete = smallSVGIcon(
		"delete",
		"#85858D",
		`<path d="M3 6h18"/><path d="M8 6V4h8v2"/><path d="M19 6l-1 14H6L5 6"/><path d="M10 11v5"/><path d="M14 11v5"/>`,
	)
	icWarning = svgIcon(
		"warning",
		"#85858D",
		`<path d="m10.3 3.9-8 14a2 2 0 0 0 1.7 3h16a2 2 0 0 0 1.7-3l-8-14a2 2 0 0 0-3.4 0Z"/><path d="M12 9v4"/><path d="M12 17h.01"/>`,
	)
	icInfo = svgIcon(
		"info",
		"#A1A1A6",
		`<circle cx="12" cy="12" r="10"/><line x1="12" y1="16" x2="12" y2="12"/><line x1="12" y1="8" x2="12.01" y2="8"/>`,
	)
	icInfoLight = svgIcon(
		"info-light",
		"#786F69",
		`<circle cx="12" cy="12" r="10"/><line x1="12" y1="16" x2="12" y2="12"/><line x1="12" y1="8" x2="12.01" y2="8"/>`,
	)
)
