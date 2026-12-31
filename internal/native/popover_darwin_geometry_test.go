package native

import "testing"

func TestCalculateDarwinPopoverOrigin(t *testing.T) {
	tests := []struct {
		name       string
		cursorX    float64
		cursorY    float64
		screenMidY float64
		available  darwinPopoverBounds
		window     darwinPopoverSize
		want       darwinPopoverPoint
	}{
		{
			name:       "above cursor in upper half",
			cursorX:    500,
			cursorY:    800,
			screenMidY: 500,
			available:  darwinPopoverBounds{minX: 20, maxX: 1020, minY: 20, maxY: 980},
			window:     darwinPopoverSize{width: 380, height: 520},
			want:       darwinPopoverPoint{x: 310, y: 424},
		},
		{
			name:       "below cursor in lower half",
			cursorX:    500,
			cursorY:    200,
			screenMidY: 500,
			available:  darwinPopoverBounds{minX: 20, maxX: 1020, minY: 20, maxY: 980},
			window:     darwinPopoverSize{width: 380, height: 520},
			want:       darwinPopoverPoint{x: 310, y: 56},
		},
		{
			name:       "clamps to horizontal and vertical bounds",
			cursorX:    10,
			cursorY:    950,
			screenMidY: 500,
			available:  darwinPopoverBounds{minX: 20, maxX: 400, minY: 20, maxY: 500},
			window:     darwinPopoverSize{width: 380, height: 520},
			want:       darwinPopoverPoint{x: 20, y: 20},
		},
	}

	for _, test := range tests {
		t.Run(
			test.name, func(t *testing.T) {
				got, ok := calculateDarwinPopoverOrigin(
					test.cursorX,
					test.cursorY,
					test.screenMidY,
					test.available,
					test.window,
				)
				if !ok {
					t.Fatal("calculateDarwinPopoverOrigin returned invalid placement")
				}
				if got != test.want {
					t.Errorf("popover origin = %+v, want %+v", got, test.want)
				}
			},
		)
	}
}

func TestCalculateDarwinPopoverOriginRejectsInvalidMetrics(t *testing.T) {
	_, ok := calculateDarwinPopoverOrigin(
		100,
		100,
		50,
		darwinPopoverBounds{minX: 20, maxX: 20, minY: 20, maxY: 500},
		darwinPopoverSize{width: 380, height: 520},
	)
	if ok {
		t.Fatal("calculateDarwinPopoverOrigin accepted an empty available area")
	}
}
