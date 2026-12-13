package native

import "testing"

func TestCalculatePopoverPlacementForTaskbarEdges(t *testing.T) {
	monitor := pixelRect{left: 0, top: 0, right: 1920, bottom: 1080}
	preferred := pixelSize{width: 400, height: 500}
	tests := []struct {
		name    string
		work    pixelRect
		taskbar pixelRect
		cursor  pixelPoint
		want    pixelPoint
	}{
		{
			name:    "bottom taskbar",
			work:    pixelRect{left: 0, top: 0, right: 1920, bottom: 1040},
			taskbar: pixelRect{left: 0, top: 1040, right: 1920, bottom: 1080},
			cursor:  pixelPoint{x: 1800, y: 1060},
			want:    pixelPoint{x: 1520, y: 540},
		},
		{
			name:    "top taskbar",
			work:    pixelRect{left: 0, top: 40, right: 1920, bottom: 1080},
			taskbar: pixelRect{left: 0, top: 0, right: 1920, bottom: 40},
			cursor:  pixelPoint{x: 50, y: 20},
			want:    pixelPoint{x: 0, y: 40},
		},
		{
			name:    "left taskbar",
			work:    pixelRect{left: 40, top: 0, right: 1920, bottom: 1080},
			taskbar: pixelRect{left: 0, top: 0, right: 40, bottom: 1080},
			cursor:  pixelPoint{x: 20, y: 800},
			want:    pixelPoint{x: 40, y: 550},
		},
		{
			name:    "right taskbar",
			work:    pixelRect{left: 0, top: 0, right: 1880, bottom: 1080},
			taskbar: pixelRect{left: 1880, top: 0, right: 1920, bottom: 1080},
			cursor:  pixelPoint{x: 1900, y: 800},
			want:    pixelPoint{x: 1480, y: 550},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, gotSize, ok := calculatePopoverPlacement(monitor, test.work, test.taskbar, test.cursor, preferred)
			if !ok {
				t.Fatal("placement was rejected for valid taskbar geometry")
			}
			if got != test.want {
				t.Errorf("placement = %+v, want %+v", got, test.want)
			}
			if gotSize != preferred {
				t.Errorf("window size = %+v, want %+v", gotSize, preferred)
			}
		})
	}
}

func TestCalculatePopoverPlacementStaysOutsideAutoHiddenTaskbar(t *testing.T) {
	monitor := pixelRect{left: 0, top: 0, right: 1920, bottom: 1080}
	preferred := pixelSize{width: 400, height: 500}
	tests := []struct {
		name    string
		taskbar pixelRect
		cursor  pixelPoint
		want    pixelPoint
	}{
		{
			name:    "bottom taskbar",
			taskbar: pixelRect{left: 0, top: 1040, right: 1920, bottom: 1080},
			cursor:  pixelPoint{x: 900, y: 1060},
			want:    pixelPoint{x: 700, y: 540},
		},
		{
			name:    "top taskbar",
			taskbar: pixelRect{left: 0, top: 0, right: 1920, bottom: 40},
			cursor:  pixelPoint{x: 900, y: 20},
			want:    pixelPoint{x: 700, y: 40},
		},
		{
			name:    "left taskbar",
			taskbar: pixelRect{left: 0, top: 0, right: 40, bottom: 1080},
			cursor:  pixelPoint{x: 20, y: 800},
			want:    pixelPoint{x: 40, y: 550},
		},
		{
			name:    "right taskbar",
			taskbar: pixelRect{left: 1880, top: 0, right: 1920, bottom: 1080},
			cursor:  pixelPoint{x: 1900, y: 800},
			want:    pixelPoint{x: 1480, y: 550},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, _, ok := calculatePopoverPlacement(monitor, monitor, test.taskbar, test.cursor, preferred)
			if !ok {
				t.Fatal("placement was rejected for valid auto-hidden taskbar geometry")
			}
			if got != test.want {
				t.Errorf("placement = %+v, want outside hidden taskbar at %+v", got, test.want)
			}
		})
	}
}

func TestAutoHideTaskbarChoosesLargerGeometry(t *testing.T) {
	monitor := pixelRect{left: 0, top: 0, right: 1920, bottom: 1080}
	visibleStrip := pixelRect{left: 0, top: 1078, right: 1920, bottom: 1080}
	fullBounds := pixelRect{left: 0, top: 1040, right: 1920, bottom: 1080}

	taskbar, ok := preferredTaskbarRect(true, visibleStrip, true, fullBounds, true)
	if !ok || taskbar != fullBounds {
		t.Fatalf("auto-hide taskbar bounds = %+v, %t; want full auto-hide bounds %+v", taskbar, ok, fullBounds)
	}

	fallback, ok := preferredTaskbarRect(true, visibleStrip, true, fullBounds, false)
	if !ok || fallback != visibleStrip {
		t.Fatalf("auto-hide fallback bounds = %+v, %t; want Shell bounds %+v", fallback, ok, visibleStrip)
	}
	shellBounds, ok := preferredTaskbarRect(true, fullBounds, true, visibleStrip, true)
	if !ok || shellBounds != fullBounds {
		t.Fatalf("auto-hide taskbar bounds = %+v, %t; want the larger Shell bounds %+v", shellBounds, ok, fullBounds)
	}

	position, _, ok := calculatePopoverPlacement(monitor, monitor, taskbar, pixelPoint{x: 900, y: 1060}, pixelSize{width: 400, height: 500})
	if !ok {
		t.Fatal("popover placement should succeed with full auto-hide taskbar bounds")
	}
	if want := (pixelPoint{x: 700, y: 540}); position != want {
		t.Errorf("popover position = %+v, want above the full auto-hide taskbar at %+v", position, want)
	}
}

func TestTaskbarRectAtEdgeProvidesAutoHideFallback(t *testing.T) {
	monitor := pixelRect{left: -1920, top: -100, right: 0, bottom: 980}
	tests := []struct {
		name string
		edge uint32
		want pixelRect
	}{
		{name: "left", edge: taskbarEdgeLeft, want: pixelRect{left: -1920, top: -100, right: -1919, bottom: 980}},
		{name: "top", edge: taskbarEdgeTop, want: pixelRect{left: -1920, top: -100, right: 0, bottom: -99}},
		{name: "right", edge: taskbarEdgeRight, want: pixelRect{left: -1, top: -100, right: 0, bottom: 980}},
		{name: "bottom", edge: taskbarEdgeBottom, want: pixelRect{left: -1920, top: 979, right: 0, bottom: 980}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, ok := taskbarRectAtEdge(monitor, test.edge)
			if !ok || got != test.want {
				t.Errorf("fallback taskbar rect = %+v, %t; want %+v, true", got, ok, test.want)
			}
		})
	}

	if _, ok := taskbarRectAtEdge(monitor, 4); ok {
		t.Error("fallback should reject an unknown taskbar edge")
	}
}

func TestNormalizeAutoHideTaskbarRectRestoresOffscreenBounds(t *testing.T) {
	monitor := pixelRect{left: -1920, top: -200, right: 0, bottom: 880}
	tests := []struct {
		name string
		edge uint32
		rect pixelRect
		want pixelRect
	}{
		{
			name: "left",
			edge: taskbarEdgeLeft,
			rect: pixelRect{left: -1960, top: -200, right: -1920, bottom: 880},
			want: pixelRect{left: -1920, top: -200, right: -1880, bottom: 880},
		},
		{
			name: "top",
			edge: taskbarEdgeTop,
			rect: pixelRect{left: -1920, top: -240, right: 0, bottom: -200},
			want: pixelRect{left: -1920, top: -200, right: 0, bottom: -160},
		},
		{
			name: "right",
			edge: taskbarEdgeRight,
			rect: pixelRect{left: 0, top: -200, right: 40, bottom: 880},
			want: pixelRect{left: -40, top: -200, right: 0, bottom: 880},
		},
		{
			name: "bottom",
			edge: taskbarEdgeBottom,
			rect: pixelRect{left: -1920, top: 880, right: 0, bottom: 920},
			want: pixelRect{left: -1920, top: 840, right: 0, bottom: 880},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, ok := normalizeAutoHideTaskbarRect(monitor, test.rect, test.edge)
			if !ok || got != test.want {
				t.Fatalf("normalized auto-hide taskbar = %+v, %t; want %+v, true", got, ok, test.want)
			}
		})
	}

	bottomTaskbar, ok := normalizeAutoHideTaskbarRect(
		monitor,
		pixelRect{left: -1920, top: 880, right: 0, bottom: 920},
		taskbarEdgeBottom,
	)
	if !ok {
		t.Fatal("bottom auto-hide taskbar bounds should be normalized")
	}
	position, _, ok := calculatePopoverPlacement(monitor, monitor, bottomTaskbar, pixelPoint{x: -500, y: 860}, pixelSize{width: 400, height: 500})
	if !ok {
		t.Fatal("popover placement should succeed with a normalized auto-hide taskbar")
	}
	if want := (pixelPoint{x: -700, y: 340}); position != want {
		t.Errorf("popover position = %+v, want above the full taskbar bounds at %+v", position, want)
	}
}

func TestAutoHideTaskbarInsetKeepsPopoverAwayFromRevealStrip(t *testing.T) {
	monitor := pixelRect{left: 0, top: 0, right: 1920, bottom: 1080}
	preferred := pixelSize{width: 400, height: 500}
	tests := []struct {
		name    string
		taskbar pixelRect
		cursor  pixelPoint
		want    pixelPoint
	}{
		{
			name:    "bottom",
			taskbar: pixelRect{left: 0, top: 1078, right: 1920, bottom: 1080},
			cursor:  pixelPoint{x: 900, y: 1060},
			want:    pixelPoint{x: 700, y: 532},
		},
		{
			name:    "top",
			taskbar: pixelRect{left: 0, top: 0, right: 1920, bottom: 2},
			cursor:  pixelPoint{x: 900, y: 20},
			want:    pixelPoint{x: 700, y: 48},
		},
		{
			name:    "left",
			taskbar: pixelRect{left: 0, top: 0, right: 2, bottom: 1080},
			cursor:  pixelPoint{x: 20, y: 800},
			want:    pixelPoint{x: 48, y: 550},
		},
		{
			name:    "right",
			taskbar: pixelRect{left: 1918, top: 0, right: 1920, bottom: 1080},
			cursor:  pixelPoint{x: 1900, y: 800},
			want:    pixelPoint{x: 1472, y: 550},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			taskbar := ensureAutoHideTaskbarInset(monitor, test.taskbar, autoHideTaskbarSafeInsetDIP)
			position, _, ok := calculatePopoverPlacement(monitor, monitor, taskbar, test.cursor, preferred)
			if !ok {
				t.Fatal("popover placement should succeed with a reveal strip")
			}
			if position != test.want {
				t.Errorf("popover position = %+v, want %+v", position, test.want)
			}
		})
	}

	taskbar := ensureAutoHideTaskbarInset(monitor, tests[0].taskbar, 96)
	if got := taskbar.bottom - taskbar.top; got != 96 {
		t.Errorf("DPI-scaled taskbar inset = %d pixels, want 96", got)
	}
}

func TestCalculatePopoverPlacementSupportsNegativeMonitorCoordinates(t *testing.T) {
	monitor := pixelRect{left: -1920, top: 0, right: 0, bottom: 1080}
	workArea := pixelRect{left: -1920, top: 0, right: -40, bottom: 1080}
	taskbar := pixelRect{left: -40, top: 0, right: 0, bottom: 1080}
	cursor := pixelPoint{x: -20, y: 800}
	preferred := pixelSize{width: 400, height: 500}

	got, _, ok := calculatePopoverPlacement(monitor, workArea, taskbar, cursor, preferred)
	if !ok {
		t.Fatal("placement was rejected for a monitor with negative coordinates")
	}
	if want := (pixelPoint{x: -440, y: 550}); got != want {
		t.Errorf("placement = %+v, want %+v", got, want)
	}
}

func TestCalculatePopoverPlacementLimitsWindowToWorkArea(t *testing.T) {
	monitor := pixelRect{left: 0, top: 0, right: 1920, bottom: 1080}
	workArea := pixelRect{left: 0, top: 40, right: 1920, bottom: 1080}
	taskbar := pixelRect{left: 0, top: 0, right: 1920, bottom: 40}
	cursor := pixelPoint{x: 900, y: 20}
	preferred := pixelSize{width: 4000, height: 2000}

	gotPosition, gotSize, ok := calculatePopoverPlacement(monitor, workArea, taskbar, cursor, preferred)
	if !ok {
		t.Fatal("placement was rejected for valid geometry")
	}
	if want := (pixelSize{width: 1920, height: 1040}); gotSize != want {
		t.Errorf("window size = %+v, want bounded size %+v", gotSize, want)
	}
	if want := (pixelPoint{x: 0, y: 40}); gotPosition != want {
		t.Errorf("placement = %+v, want %+v", gotPosition, want)
	}
}

func TestCalculatePopoverPlacementFallsBackWhenTaskbarGeometryIsUnavailable(t *testing.T) {
	monitor := pixelRect{left: 0, top: 0, right: 1200, bottom: 700}
	workArea := pixelRect{left: 0, top: 0, right: 1200, bottom: 700}
	cursor := pixelPoint{x: 800, y: 650}
	preferred := pixelSize{width: 400, height: 500}

	got, _, ok := calculatePopoverPlacement(monitor, workArea, pixelRect{}, cursor, preferred)
	if !ok {
		t.Fatal("placement should fall back to the work area's bottom edge")
	}
	if want := (pixelPoint{x: 600, y: 200}); got != want {
		t.Errorf("fallback placement = %+v, want %+v", got, want)
	}
}

func TestCalculatePopoverPlacementInfersSecondaryTaskbarEdgeFromWorkArea(t *testing.T) {
	monitor := pixelRect{left: -1600, top: 0, right: 0, bottom: 900}
	workArea := pixelRect{left: -1560, top: 0, right: 0, bottom: 900}
	cursor := pixelPoint{x: -1580, y: 600}
	preferred := pixelSize{width: 400, height: 500}

	got, _, ok := calculatePopoverPlacement(monitor, workArea, pixelRect{}, cursor, preferred)
	if !ok {
		t.Fatal("placement was rejected when the work area identifies the secondary taskbar edge")
	}
	if want := (pixelPoint{x: -1560, y: 350}); got != want {
		t.Errorf("placement = %+v, want %+v", got, want)
	}
}

func TestCalculatePopoverPlacementRejectsInvalidWorkArea(t *testing.T) {
	monitor := pixelRect{left: 0, top: 0, right: 1920, bottom: 1080}
	workArea := pixelRect{left: 100, top: 100, right: 100, bottom: 900}

	if _, _, ok := calculatePopoverPlacement(monitor, workArea, pixelRect{}, pixelPoint{}, pixelSize{width: 400, height: 500}); ok {
		t.Fatal("placement should be rejected when the work area is empty")
	}
}

func TestPopoverScaleUsesTargetMonitorDPIAndFallsBack(t *testing.T) {
	for _, test := range []struct {
		name        string
		monitorDPI  uint32
		windowDPI   uint32
		systemScale float32
		canvasScale float32
		want        float32
	}{
		{name: "target monitor takes precedence", monitorDPI: 144, windowDPI: 192, systemScale: 1, canvasScale: 1, want: 1.5},
		{name: "window DPI fallback", windowDPI: 192, systemScale: 1, canvasScale: 1, want: 2},
		{name: "system scale fallback", systemScale: 1.25, canvasScale: 1, want: 1.25},
		{name: "canvas scale fallback", canvasScale: 1.5, want: 1.5},
		{name: "default scale", want: 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := popoverScale(test.monitorDPI, test.windowDPI, test.systemScale, test.canvasScale); got != test.want {
				t.Errorf("popover scale = %v, want %v", got, test.want)
			}
		})
	}
}
