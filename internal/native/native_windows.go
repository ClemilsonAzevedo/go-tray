//go:build windows

package native

import (
	"image/color"
	"syscall"
	"time"
	"unsafe"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver"
)

const (
	monitorDefaultToNearest   = 2
	abmGetState               = 4
	abmGetTaskbarPosition     = 5
	abmGetAutoHideBarEx       = 11
	absAutoHide               = 1
	windowsColorHighlight     = 13
	spiGetClientAreaAnimation = 0x1042
	setWindowNoSize           = 0x0001
	setWindowNoMove           = 0x0002
	setWindowNoZOrder         = 0x0004
	setWindowNoActivate       = 0x0010
	focusGrace                = 400 * time.Millisecond
	toggleGrace               = 500 * time.Millisecond
	popoverIdlePollInterval   = 100 * time.Millisecond
	popoverOpenPollInterval   = 40 * time.Millisecond
)

var (
	user32DLL  = syscall.NewLazyDLL("user32.dll")
	shell32DLL = syscall.NewLazyDLL("shell32.dll")
	shcoreDLL  = syscall.NewLazyDLL("shcore.dll")

	getCursorPositionProc    = user32DLL.NewProc("GetCursorPos")
	getForegroundWindowProc  = user32DLL.NewProc("GetForegroundWindow")
	getMonitorInfoProc       = user32DLL.NewProc("GetMonitorInfoW")
	getWindowRectProc        = user32DLL.NewProc("GetWindowRect")
	isWindowVisibleProc      = user32DLL.NewProc("IsWindowVisible")
	monitorFromRectProc      = user32DLL.NewProc("MonitorFromRect")
	monitorFromWindowProc    = user32DLL.NewProc("MonitorFromWindow")
	setWindowPositionProc    = user32DLL.NewProc("SetWindowPos")
	shellAppBarMessageProc   = shell32DLL.NewProc("SHAppBarMessage")
	getSystemColorProc       = user32DLL.NewProc("GetSysColor")
	systemParametersInfoProc = user32DLL.NewProc("SystemParametersInfoW")
	getMonitorDPIProc        = shcoreDLL.NewProc("GetDpiForMonitor")
	getWindowDPIProc         = user32DLL.NewProc("GetDpiForWindow")
)

type windowsRect struct {
	left, top, right, bottom int32
}

type windowsPoint struct {
	x, y int32
}

type windowsMonitorInfo struct {
	size    uint32
	monitor windowsRect
	work    windowsRect
	flags   uint32
}

type windowsAppBarData struct {
	size            uint32
	window          uintptr
	callbackMessage uint32
	edge            uint32
	rect            windowsRect
	data            uintptr
	monitor         uintptr
}

type windowsTaskbarGeometry struct {
	bounds   pixelRect
	autoHide bool
}

// ActivateApp is not required for Windows secondary windows.
func ActivateApp() {}

// StartPopoverPositioner anchors the Fyne tray window to the active taskbar and hides it on blur.
func StartPopoverPositioner(w fyne.Window, onShow func(fyne.Size), onHide func()) {
	nativeWindow, ok := w.(driver.NativeWindow)
	if !ok {
		return
	}

	go func() {
		var (
			wasVisible            bool
			wasTopmost            bool
			shownAt, blurHiddenAt time.Time
		)
		timer := time.NewTimer(popoverIdlePollInterval)
		defer timer.Stop()
		for range timer.C {
			visibleNow := false
			fyne.DoAndWait(func() {
				nativeWindow.RunNative(func(context any) {
					windowContext, ok := context.(driver.WindowsWindowContext)
					if !ok || windowContext.HWND == 0 {
						return
					}
					hwnd := windowContext.HWND
					visible := nativeWindowIsVisible(hwnd)

					if visible && !wasVisible {
						if time.Since(blurHiddenAt) < toggleGrace {
							w.Hide()
							visible = false
						} else {
							wasTopmost = positionPopover(hwnd, w, onShow)
							shownAt = time.Now()
						}
					}

					if visible && time.Since(shownAt) > focusGrace && !nativeWindowIsFocused(hwnd) {
						w.Hide()
						visible = false
						blurHiddenAt = time.Now()
					}

					if wasVisible && !visible && onHide != nil {
						if wasTopmost {
							nativeSetWindowTopmost(hwnd, false)
							wasTopmost = false
						}
						onHide()
					} else if wasVisible && !visible && wasTopmost {
						nativeSetWindowTopmost(hwnd, false)
						wasTopmost = false
					}
					wasVisible = visible
					visibleNow = visible
				})
			})

			interval := popoverIdlePollInterval
			if visibleNow {
				interval = popoverOpenPollInterval
			}
			timer.Reset(interval)
		}
	}()
}

func positionPopover(hwnd uintptr, w fyne.Window, onShow func(fyne.Size)) bool {
	monitor, workArea, taskbar, cursor, monitorHandle, ok := nativeMonitorGeometry(hwnd)
	if !ok {
		if onShow != nil {
			onShow(fyne.Size{})
		}
		return false
	}

	scale := nativeMonitorScale(hwnd, monitorHandle, w)
	if taskbar.autoHide {
		minimumInset := int(float32(autoHideTaskbarSafeInsetDIP)*scale + 0.5)
		taskbar.bounds = ensureAutoHideTaskbarInset(monitor, taskbar.bounds, minimumInset)
	}

	place := func(size pixelSize) {
		position, _, valid := calculatePopoverPlacement(monitor, workArea, taskbar.bounds, cursor, size)
		if valid {
			nativeSetWindowPosition(hwnd, position, taskbar.autoHide)
		}
	}

	place(nativeWindowSize(hwnd, w, scale))
	availableArea := reserveAutoHideTaskbarArea(monitor, workArea, taskbar.bounds)
	available := fyne.NewSize(float32(availableArea.right-availableArea.left)/scale, float32(availableArea.bottom-availableArea.top)/scale)
	if onShow != nil {
		onShow(available)
	}
	place(nativeWindowSize(hwnd, w, scale))
	return taskbar.autoHide
}

func nativeMonitorGeometry(hwnd uintptr) (pixelRect, pixelRect, windowsTaskbarGeometry, pixelPoint, uintptr, bool) {
	cursor, hasCursor := nativeCursorPosition()
	monitorHandle := uintptr(0)
	if hasCursor {
		pointRect := windowsRect{
			left: int32(cursor.x), top: int32(cursor.y),
			right: int32(cursor.x + 1), bottom: int32(cursor.y + 1),
		}
		monitorHandle, _, _ = monitorFromRectProc.Call(uintptr(unsafe.Pointer(&pointRect)), monitorDefaultToNearest)
	}
	if monitorHandle == 0 {
		monitorHandle, _, _ = monitorFromWindowProc.Call(hwnd, monitorDefaultToNearest)
	}
	if monitorHandle == 0 {
		return pixelRect{}, pixelRect{}, windowsTaskbarGeometry{}, pixelPoint{}, 0, false
	}

	info := windowsMonitorInfo{size: uint32(unsafe.Sizeof(windowsMonitorInfo{}))}
	result, _, _ := getMonitorInfoProc.Call(monitorHandle, uintptr(unsafe.Pointer(&info)))
	if result == 0 {
		return pixelRect{}, pixelRect{}, windowsTaskbarGeometry{}, pixelPoint{}, 0, false
	}
	monitor := pixelRect{left: int(info.monitor.left), top: int(info.monitor.top), right: int(info.monitor.right), bottom: int(info.monitor.bottom)}
	workArea := pixelRect{left: int(info.work.left), top: int(info.work.top), right: int(info.work.right), bottom: int(info.work.bottom)}
	if !validPixelRect(monitor) || !validPixelRect(workArea) {
		return pixelRect{}, pixelRect{}, windowsTaskbarGeometry{}, pixelPoint{}, 0, false
	}
	if !hasCursor {
		cursor = pixelPoint{x: (workArea.left + workArea.right) / 2, y: (workArea.top + workArea.bottom) / 2}
	}

	taskbar := nativeTaskbarGeometry(monitorHandle, monitor)
	return monitor, workArea, taskbar, cursor, monitorHandle, true
}

func nativeTaskbarGeometry(activeMonitor uintptr, monitorBounds pixelRect) windowsTaskbarGeometry {
	autoHide := nativeTaskbarIsAutoHidden()
	var autoHideBounds pixelRect
	var hasAutoHideBounds bool
	if autoHide {
		autoHideBounds, hasAutoHideBounds = nativeAutoHideTaskbarRect(activeMonitor, monitorBounds)
	}

	systemBounds, hasSystemBounds := nativeSystemTaskbarRect(activeMonitor)
	bounds, ok := preferredTaskbarRect(autoHide, systemBounds, hasSystemBounds, autoHideBounds, hasAutoHideBounds)
	if autoHide && !ok {
		bounds, ok = taskbarRectAtEdge(monitorBounds, taskbarEdgeBottom)
	}
	return windowsTaskbarGeometry{bounds: bounds, autoHide: autoHide && ok}
}

func nativeSystemTaskbarRect(activeMonitor uintptr) (pixelRect, bool) {
	data := windowsAppBarData{size: uint32(unsafe.Sizeof(windowsAppBarData{}))}
	result, _, _ := shellAppBarMessageProc.Call(abmGetTaskbarPosition, uintptr(unsafe.Pointer(&data)))
	if result == 0 || !validWindowsRect(data.rect) {
		return pixelRect{}, false
	}
	monitorRect := data.rect
	monitor, _, _ := monitorFromRectProc.Call(uintptr(unsafe.Pointer(&monitorRect)), monitorDefaultToNearest)
	if monitor != activeMonitor {
		return pixelRect{}, false
	}
	return pixelRect{left: int(data.rect.left), top: int(data.rect.top), right: int(data.rect.right), bottom: int(data.rect.bottom)}, true
}

func nativeTaskbarIsAutoHidden() bool {
	data := windowsAppBarData{size: uint32(unsafe.Sizeof(windowsAppBarData{}))}
	state, _, _ := shellAppBarMessageProc.Call(abmGetState, uintptr(unsafe.Pointer(&data)))
	return state&absAutoHide != 0
}

func nativeAutoHideTaskbarRect(monitor uintptr, monitorBounds pixelRect) (pixelRect, bool) {
	for edge := taskbarEdgeLeft; edge <= taskbarEdgeBottom; edge++ {
		data := autoHideTaskbarQueryData(monitor, monitorBounds, edge)
		bar, _, _ := shellAppBarMessageProc.Call(abmGetAutoHideBarEx, uintptr(unsafe.Pointer(&data)))
		if bar == 0 {
			continue
		}

		var rect windowsRect
		if result, _, _ := getWindowRectProc.Call(bar, uintptr(unsafe.Pointer(&rect))); result != 0 && validWindowsRect(rect) {
			if normalized, ok := normalizeAutoHideTaskbarRect(monitorBounds, pixelRect{
				left: int(rect.left), top: int(rect.top), right: int(rect.right), bottom: int(rect.bottom),
			}, edge); ok {
				return normalized, true
			}
		}
		return taskbarRectAtEdge(monitorBounds, edge)
	}
	return pixelRect{}, false
}

func autoHideTaskbarQueryData(monitor uintptr, bounds pixelRect, edge uint32) windowsAppBarData {
	return windowsAppBarData{
		size:    uint32(unsafe.Sizeof(windowsAppBarData{})),
		edge:    edge,
		rect:    windowsRect{left: int32(bounds.left), top: int32(bounds.top), right: int32(bounds.right), bottom: int32(bounds.bottom)},
		monitor: monitor,
	}
}

func nativeCursorPosition() (pixelPoint, bool) {
	var point windowsPoint
	result, _, _ := getCursorPositionProc.Call(uintptr(unsafe.Pointer(&point)))
	return pixelPoint{x: int(point.x), y: int(point.y)}, result != 0
}

func nativeMonitorScale(hwnd, monitor uintptr, w fyne.Window) float32 {
	var windowDPI uint32
	if getWindowDPIProc.Find() == nil {
		if dpi, _, _ := getWindowDPIProc.Call(hwnd); dpi > 0 {
			windowDPI = uint32(dpi)
		}
	}
	var monitorDPI, dpiY uint32
	result, _, _ := getMonitorDPIProc.Call(monitor, 0, uintptr(unsafe.Pointer(&monitorDPI)), uintptr(unsafe.Pointer(&dpiY)))
	if result != 0 {
		monitorDPI = 0
	}
	return popoverScale(monitorDPI, windowDPI, fyne.CurrentDevice().SystemScaleForWindow(w), w.Canvas().Scale())
}

func nativeWindowSize(hwnd uintptr, w fyne.Window, scale float32) pixelSize {
	var rect windowsRect
	if result, _, _ := getWindowRectProc.Call(hwnd, uintptr(unsafe.Pointer(&rect))); result != 0 && validWindowsRect(rect) {
		return pixelSize{width: int(rect.right - rect.left), height: int(rect.bottom - rect.top)}
	}
	canvasSize := w.Canvas().Size()
	return pixelSize{width: int(canvasSize.Width*scale + 0.5), height: int(canvasSize.Height*scale + 0.5)}
}

func nativeSetWindowPosition(hwnd uintptr, position pixelPoint, topmost bool) {
	flags := setWindowNoSize | setWindowNoActivate
	insertAfter := uintptr(0)
	if topmost {
		insertAfter = ^uintptr(0)
	} else {
		flags |= setWindowNoZOrder
	}
	setWindowPositionProc.Call(
		hwnd,
		insertAfter,
		uintptr(uint32(int32(position.x))),
		uintptr(uint32(int32(position.y))),
		0,
		0,
		uintptr(flags),
	)
}

func nativeSetWindowTopmost(hwnd uintptr, topmost bool) {
	insertAfter := ^uintptr(1)
	if topmost {
		insertAfter = ^uintptr(0)
	}
	flags := setWindowNoMove | setWindowNoSize | setWindowNoActivate
	setWindowPositionProc.Call(hwnd, insertAfter, 0, 0, 0, 0, uintptr(flags))
}

func nativeWindowIsVisible(hwnd uintptr) bool {
	visible, _, _ := isWindowVisibleProc.Call(hwnd)
	return visible != 0
}

func nativeWindowIsFocused(hwnd uintptr) bool {
	foreground, _, _ := getForegroundWindowProc.Call()
	return foreground == hwnd
}

func validWindowsRect(rect windowsRect) bool {
	return rect.right > rect.left && rect.bottom > rect.top
}

// ResolveSemanticPalette adapts Windows semantic surfaces and the system selection accent.
func ResolveSemanticPalette(dark bool) (SemanticPalette, bool) {
	return windowsSemanticPalette(dark, nativeSystemAccent()), true
}

func nativeSystemAccent() color.Color {
	value, _, _ := getSystemColorProc.Call(windowsColorHighlight)
	return windowsAccentColor(value)
}

// ShouldReduceMotion follows the Windows client-area animation preference.
func ShouldReduceMotion() bool {
	var animationsEnabled int32
	result, _, _ := systemParametersInfoProc.Call(
		spiGetClientAreaAnimation,
		0,
		uintptr(unsafe.Pointer(&animationsEnabled)),
		0,
	)
	return result != 0 && animationsEnabled == 0
}

// RenderSymbolPNG reports that system SF Symbols are unavailable on Windows.
func RenderSymbolPNG(string) ([]byte, bool) { return nil, false }
