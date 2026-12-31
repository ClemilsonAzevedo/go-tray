package native

import "math"

const darwinPopoverCursorGap = 36.0

type darwinPopoverBounds struct {
	minX, maxX float64
	minY, maxY float64
}

type darwinPopoverSize struct {
	width, height float64
}

type darwinPopoverPoint struct {
	x, y float64
}

func calculateDarwinPopoverOrigin(cursorX, cursorY, screenMidY float64, available darwinPopoverBounds, window darwinPopoverSize) (darwinPopoverPoint, bool) {
	metrics := [...]float64{
		cursorX,
		cursorY,
		screenMidY,
		available.minX,
		available.maxX,
		available.minY,
		available.maxY,
		window.width,
		window.height,
	}
	for _, metric := range metrics {
		if math.IsNaN(metric) || math.IsInf(metric, 0) {
			return darwinPopoverPoint{}, false
		}
	}
	if available.maxX <= available.minX || available.maxY <= available.minY || window.width <= 0 || window.height <= 0 {
		return darwinPopoverPoint{}, false
	}

	x := cursorX - window.width/2
	maxX := max(available.minX, available.maxX-window.width)
	x = max(available.minX, min(x, maxX))

	minY := available.minY
	maxY := max(minY, available.maxY-window.height)
	desiredY := minY + darwinPopoverCursorGap
	if cursorY > screenMidY {
		desiredY = available.maxY - window.height - darwinPopoverCursorGap
	}
	y := max(minY, min(desiredY, maxY))

	return darwinPopoverPoint{x: x, y: y}, true
}
