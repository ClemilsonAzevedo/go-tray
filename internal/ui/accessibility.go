package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

type accessibleActionButton struct {
	*widget.Button
	label string
}

func newAccessibleActionButton(label string, icon fyne.Resource, onTap func()) *accessibleActionButton {
	return &accessibleActionButton{
		Button: newActionButton(label, icon, onTap),
		label:  label,
	}
}

func newActionButton(label string, icon fyne.Resource, onTap func()) *widget.Button {
	button := widget.NewButtonWithIcon(label, icon, onTap)
	button.Importance = widget.LowImportance
	return button
}

func (b *accessibleActionButton) AccessibilityLabel() string { return b.label }

func (b *accessibleActionButton) AccessibilityRole() fyne.AccessibleRole {
	return fyne.AccessibleRoleButton
}
