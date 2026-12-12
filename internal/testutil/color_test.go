package testutil

import (
	"image/color"
	"math"
	"testing"
)

func TestContrastRatio(t *testing.T) {
	black := color.NRGBA{A: 0xFF}
	white := color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF}
	tests := []struct {
		name  string
		first color.NRGBA
		last  color.NRGBA
		want  float64
	}{
		{name: "black and white", first: black, last: white, want: 21},
		{name: "identical colors", first: black, last: black, want: 1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := ContrastRatio(test.first, test.last); math.Abs(got-test.want) > 0.001 {
				t.Errorf("ContrastRatio() = %.3f, want %.3f", got, test.want)
			}
		})
	}
}
