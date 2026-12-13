package native

import "testing"

func TestAutoHideTaskbarQueryIncludesMonitorBounds(t *testing.T) {
	monitor := pixelRect{left: -1920, top: -100, right: 0, bottom: 980}
	data := autoHideTaskbarQueryData(42, monitor, taskbarEdgeBottom)

	if data.monitor != 42 || data.edge != taskbarEdgeBottom {
		t.Fatalf("auto-hide query target = monitor %d, edge %d; want monitor 42, edge %d", data.monitor, data.edge, taskbarEdgeBottom)
	}
	if got, want := data.rect, (windowsRect{left: -1920, top: -100, right: 0, bottom: 980}); got != want {
		t.Errorf("auto-hide query bounds = %+v, want monitor bounds %+v", got, want)
	}
}
