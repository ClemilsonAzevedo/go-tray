package native

type pixelRect struct {
	left, top, right, bottom int
}

type pixelPoint struct {
	x, y int
}

type pixelSize struct {
	width, height int
}

func calculatePopoverPlacement(monitor, workArea, taskbar pixelRect, cursor pixelPoint, preferred pixelSize) (pixelPoint, pixelSize, bool) {
	if !validPixelRect(monitor) || !validPixelRect(workArea) || !containsPixelRect(monitor, workArea) || preferred.width <= 0 || preferred.height <= 0 {
		return pixelPoint{}, pixelSize{}, false
	}

	workWidth, workHeight := workArea.right-workArea.left, workArea.bottom-workArea.top
	windowSize := pixelSize{width: min(preferred.width, workWidth), height: min(preferred.height, workHeight)}
	side := taskbarSideFor(monitor, workArea, taskbar)
	position := pixelPoint{}
	switch side {
	case taskbarAtTop:
		position.x = clampPixel(cursor.x-windowSize.width/2, workArea.left, workArea.right-windowSize.width)
		position.y = workArea.top
	case taskbarAtLeft:
		position.x = workArea.left
		position.y = clampPixel(cursor.y-windowSize.height/2, workArea.top, workArea.bottom-windowSize.height)
	case taskbarAtRight:
		position.x = workArea.right - windowSize.width
		position.y = clampPixel(cursor.y-windowSize.height/2, workArea.top, workArea.bottom-windowSize.height)
	default:
		position.x = clampPixel(cursor.x-windowSize.width/2, workArea.left, workArea.right-windowSize.width)
		position.y = workArea.bottom - windowSize.height
	}
	return position, windowSize, true
}

type taskbarSide uint8

const (
	taskbarAtBottom taskbarSide = iota
	taskbarAtTop
	taskbarAtLeft
	taskbarAtRight
)

func taskbarSideFor(monitor, workArea, taskbar pixelRect) taskbarSide {
	if validPixelRect(taskbar) {
		switch {
		case taskbar.bottom <= workArea.top:
			return taskbarAtTop
		case taskbar.top >= workArea.bottom:
			return taskbarAtBottom
		case taskbar.right <= workArea.left:
			return taskbarAtLeft
		case taskbar.left >= workArea.right:
			return taskbarAtRight
		}
		if taskbar.right-taskbar.left >= taskbar.bottom-taskbar.top {
			if pixelDistance(taskbar.top, monitor.top) <= pixelDistance(monitor.bottom, taskbar.bottom) {
				return taskbarAtTop
			}
			return taskbarAtBottom
		}
		if pixelDistance(taskbar.left, monitor.left) <= pixelDistance(monitor.right, taskbar.right) {
			return taskbarAtLeft
		}
		return taskbarAtRight
	}

	margins := []struct {
		size int
		side taskbarSide
	}{
		{size: workArea.top - monitor.top, side: taskbarAtTop},
		{size: monitor.bottom - workArea.bottom, side: taskbarAtBottom},
		{size: workArea.left - monitor.left, side: taskbarAtLeft},
		{size: monitor.right - workArea.right, side: taskbarAtRight},
	}
	largestMargin := 0
	side := taskbarAtBottom
	for _, margin := range margins {
		if margin.size > largestMargin {
			largestMargin = margin.size
			side = margin.side
		}
	}
	return side
}

func validPixelRect(rect pixelRect) bool {
	return rect.right > rect.left && rect.bottom > rect.top
}

func containsPixelRect(outer, inner pixelRect) bool {
	return inner.left >= outer.left && inner.top >= outer.top && inner.right <= outer.right && inner.bottom <= outer.bottom
}

func pixelDistance(a, b int) int {
	if a < b {
		return b - a
	}
	return a - b
}

func clampPixel(value, minimum, maximum int) int {
	return max(minimum, min(value, maximum))
}

func popoverScale(monitorDPI, windowDPI uint32, systemScale, canvasScale float32) float32 {
	if monitorDPI > 0 {
		return float32(monitorDPI) / 96
	}
	if windowDPI > 0 {
		return float32(windowDPI) / 96
	}
	if systemScale > 0 {
		return systemScale
	}
	if canvasScale > 0 {
		return canvasScale
	}
	return 1
}
