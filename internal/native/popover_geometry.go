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

const autoHideTaskbarSafeInsetDIP = 48

func calculatePopoverPlacement(monitor, workArea, taskbar pixelRect, cursor pixelPoint, preferred pixelSize) (pixelPoint, pixelSize, bool) {
	if !validPixelRect(monitor) || !validPixelRect(workArea) || !containsPixelRect(monitor, workArea) || preferred.width <= 0 || preferred.height <= 0 {
		return pixelPoint{}, pixelSize{}, false
	}
	workArea = reserveAutoHideTaskbarArea(monitor, workArea, taskbar)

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

const (
	taskbarEdgeLeft uint32 = iota
	taskbarEdgeTop
	taskbarEdgeRight
	taskbarEdgeBottom
)

func reserveAutoHideTaskbarArea(monitor, workArea, taskbar pixelRect) pixelRect {
	if !validPixelRect(taskbar) {
		return workArea
	}

	reserved := workArea
	switch taskbarSideFor(monitor, workArea, taskbar) {
	case taskbarAtTop:
		if taskbar.top <= monitor.top && taskbar.bottom > workArea.top {
			reserved.top = max(reserved.top, taskbar.bottom)
		}
	case taskbarAtBottom:
		if taskbar.bottom >= monitor.bottom && taskbar.top < workArea.bottom {
			reserved.bottom = min(reserved.bottom, taskbar.top)
		}
	case taskbarAtLeft:
		if taskbar.left <= monitor.left && taskbar.right > workArea.left {
			reserved.left = max(reserved.left, taskbar.right)
		}
	case taskbarAtRight:
		if taskbar.right >= monitor.right && taskbar.left < workArea.right {
			reserved.right = min(reserved.right, taskbar.left)
		}
	}

	if !validPixelRect(reserved) || !containsPixelRect(monitor, reserved) {
		return workArea
	}
	return reserved
}

func taskbarRectAtEdge(monitor pixelRect, edge uint32) (pixelRect, bool) {
	if !validPixelRect(monitor) {
		return pixelRect{}, false
	}

	switch edge {
	case taskbarEdgeLeft:
		return pixelRect{left: monitor.left, top: monitor.top, right: monitor.left + 1, bottom: monitor.bottom}, true
	case taskbarEdgeTop:
		return pixelRect{left: monitor.left, top: monitor.top, right: monitor.right, bottom: monitor.top + 1}, true
	case taskbarEdgeRight:
		return pixelRect{left: monitor.right - 1, top: monitor.top, right: monitor.right, bottom: monitor.bottom}, true
	case taskbarEdgeBottom:
		return pixelRect{left: monitor.left, top: monitor.bottom - 1, right: monitor.right, bottom: monitor.bottom}, true
	default:
		return pixelRect{}, false
	}
}

func normalizeAutoHideTaskbarRect(monitor, taskbar pixelRect, edge uint32) (pixelRect, bool) {
	if !validPixelRect(monitor) || !validPixelRect(taskbar) {
		return pixelRect{}, false
	}

	width, height := taskbar.right-taskbar.left, taskbar.bottom-taskbar.top
	switch edge {
	case taskbarEdgeLeft:
		if width > monitor.right-monitor.left {
			return pixelRect{}, false
		}
		return pixelRect{left: monitor.left, top: monitor.top, right: monitor.left + width, bottom: monitor.bottom}, true
	case taskbarEdgeTop:
		if height > monitor.bottom-monitor.top {
			return pixelRect{}, false
		}
		return pixelRect{left: monitor.left, top: monitor.top, right: monitor.right, bottom: monitor.top + height}, true
	case taskbarEdgeRight:
		if width > monitor.right-monitor.left {
			return pixelRect{}, false
		}
		return pixelRect{left: monitor.right - width, top: monitor.top, right: monitor.right, bottom: monitor.bottom}, true
	case taskbarEdgeBottom:
		if height > monitor.bottom-monitor.top {
			return pixelRect{}, false
		}
		return pixelRect{left: monitor.left, top: monitor.bottom - height, right: monitor.right, bottom: monitor.bottom}, true
	default:
		return pixelRect{}, false
	}
}

func preferredTaskbarRect(autoHide bool, systemBounds pixelRect, hasSystemBounds bool, autoHideBounds pixelRect, hasAutoHideBounds bool) (pixelRect, bool) {
	if autoHide && hasSystemBounds && validPixelRect(systemBounds) && hasAutoHideBounds && validPixelRect(autoHideBounds) {
		if taskbarThickness(systemBounds) > taskbarThickness(autoHideBounds) {
			return systemBounds, true
		}
		return autoHideBounds, true
	}
	if autoHide && hasAutoHideBounds && validPixelRect(autoHideBounds) {
		return autoHideBounds, true
	}
	if hasSystemBounds && validPixelRect(systemBounds) {
		return systemBounds, true
	}
	return pixelRect{}, false
}

func taskbarThickness(taskbar pixelRect) int {
	return min(taskbar.right-taskbar.left, taskbar.bottom-taskbar.top)
}

func ensureAutoHideTaskbarInset(monitor, taskbar pixelRect, minimum int) pixelRect {
	if !validPixelRect(monitor) || !validPixelRect(taskbar) || minimum <= 0 {
		return taskbar
	}

	switch taskbarSideFor(monitor, monitor, taskbar) {
	case taskbarAtTop:
		minimum = min(minimum, monitor.bottom-monitor.top)
		taskbar.top = monitor.top
		taskbar.bottom = max(taskbar.bottom, monitor.top+minimum)
	case taskbarAtLeft:
		minimum = min(minimum, monitor.right-monitor.left)
		taskbar.left = monitor.left
		taskbar.right = max(taskbar.right, monitor.left+minimum)
	case taskbarAtRight:
		minimum = min(minimum, monitor.right-monitor.left)
		taskbar.right = monitor.right
		taskbar.left = min(taskbar.left, monitor.right-minimum)
	default:
		minimum = min(minimum, monitor.bottom-monitor.top)
		taskbar.bottom = monitor.bottom
		taskbar.top = min(taskbar.top, monitor.bottom-minimum)
	}
	return taskbar
}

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
