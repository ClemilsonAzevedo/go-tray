package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

type namedIconButton struct {
	*widget.Button
	label string
}

func newNamedIconButton(label string, icon fyne.Resource, onTap func()) *namedIconButton {
	return &namedIconButton{
		Button: newActionButton("", icon, onTap),
		label:  label,
	}
}

func newActionButton(label string, icon fyne.Resource, onTap func()) *widget.Button {
	button := widget.NewButtonWithIcon(label, icon, onTap)
	button.Importance = widget.LowImportance
	return button
}

func (b *namedIconButton) AccessibilityLabel() string { return b.label }

func (b *namedIconButton) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleButton }
