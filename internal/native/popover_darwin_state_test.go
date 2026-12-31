//go:build darwin

package native

import (
	"testing"
	"time"
)

func TestPopoverSuppressesOnlyImmediateTrayReopenAfterBlur(t *testing.T) {
	now := time.Date(2026, time.December, 31, 12, 0, 0, 0, time.Local)
	tests := []struct {
		name       string
		visible    bool
		wasVisible bool
		blurHidden time.Time
		want       bool
	}{
		{name: "first open", visible: true, want: false},
		{name: "immediate reopen after blur", visible: true, blurHidden: now.Add(-100 * time.Millisecond), want: true},
		{name: "reopen after toggle grace", visible: true, blurHidden: now.Add(-toggleGrace), want: false},
		{name: "already visible", visible: true, wasVisible: true, blurHidden: now.Add(-100 * time.Millisecond), want: false},
		{name: "hidden", blurHidden: now.Add(-100 * time.Millisecond), want: false},
	}

	for _, test := range tests {
		t.Run(
			test.name, func(t *testing.T) {
				if got := shouldSuppressPopoverReopen(test.visible, test.wasVisible, now, test.blurHidden); got != test.want {
					t.Errorf("shouldSuppressPopoverReopen = %v, want %v", got, test.want)
				}
			},
		)
	}
}

func TestPopoverHidesOnlyAfterLosingFocusGrace(t *testing.T) {
	now := time.Date(2026, time.December, 31, 12, 0, 0, 0, time.Local)
	shownAt := now.Add(-focusGrace)
	tests := []struct {
		name    string
		visible bool
		focused bool
		shownAt time.Time
		want    bool
	}{
		{name: "hidden window", visible: false, want: false},
		{name: "focused window", visible: true, focused: true, shownAt: now.Add(-time.Second), want: false},
		{name: "focus grace has not elapsed", visible: true, focused: false, shownAt: now.Add(-focusGrace + time.Millisecond), want: false},
		{name: "blur after focus grace", visible: true, focused: false, shownAt: shownAt.Add(-time.Millisecond), want: true},
	}

	for _, test := range tests {
		t.Run(
			test.name, func(t *testing.T) {
				if got := shouldHidePopoverForBlur(test.visible, test.focused, now, test.shownAt); got != test.want {
					t.Errorf("shouldHidePopoverForBlur = %v, want %v", got, test.want)
				}
			},
		)
	}
}
