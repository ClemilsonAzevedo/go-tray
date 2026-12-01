package ui

import (
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
)

const pageTransitionDuration = 220 * time.Millisecond

type pageNavigator struct {
	content       *fyne.Container
	layout        *pageTransitionLayout
	current       fyne.CanvasObject
	animation     *fyne.Animation
	transitioning bool
	motionReduced func() bool
}

func newPageNavigator(initial fyne.CanvasObject) *pageNavigator {
	transitionLayout := &pageTransitionLayout{}
	return &pageNavigator{
		content:       container.New(transitionLayout, initial),
		layout:        transitionLayout,
		current:       initial,
		motionReduced: shouldReduceMotion,
	}
}

func (n *pageNavigator) navigate(next fyne.CanvasObject, forward bool) {
	if n.transitioning || next == nil || next == n.current {
		return
	}
	if n.motionReduced != nil && n.motionReduced() {
		n.current = next
		n.layout.progress = 0
		n.content.Objects = []fyne.CanvasObject{next}
		n.content.Refresh()
		return
	}

	n.transitioning = true
	n.layout.progress = 0
	n.layout.forward = forward
	n.content.Objects = []fyne.CanvasObject{n.current, next}
	n.content.Refresh()
	n.animation = fyne.NewAnimation(pageTransitionDuration, func(progress float32) {
		n.layout.progress = fyne.AnimationEaseInOut(progress)
		if progress == 1 {
			n.current = next
			n.content.Objects = []fyne.CanvasObject{next}
			n.layout.progress = 0
			n.transitioning = false
			n.animation = nil
		}
		n.content.Refresh()
	})
	n.animation.Start()
}

func (n *pageNavigator) reset(initial fyne.CanvasObject) {
	if n.animation != nil {
		n.animation.Stop()
		n.animation = nil
	}
	n.current = initial
	n.layout.progress = 0
	n.layout.forward = false
	n.transitioning = false
	n.content.Objects = []fyne.CanvasObject{initial}
	n.content.Refresh()
}

type pageTransitionLayout struct {
	progress float32
	forward  bool
}

func (l *pageTransitionLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	if len(objects) == 0 {
		return
	}
	for _, object := range objects {
		object.Resize(size)
	}
	if len(objects) == 1 {
		objects[0].Move(fyne.Position{})
		return
	}

	progress := l.progress
	oldX := -size.Width * progress
	newX := size.Width * (1 - progress)
	if !l.forward {
		oldX = size.Width * progress
		newX = -size.Width * (1 - progress)
	}
	objects[0].Move(fyne.NewPos(oldX, 0))
	objects[1].Move(fyne.NewPos(newX, 0))
}

func (*pageTransitionLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	var size fyne.Size
	for _, object := range objects {
		minimum := object.MinSize()
		if minimum.Width > size.Width {
			size.Width = minimum.Width
		}
		if minimum.Height > size.Height {
			size.Height = minimum.Height
		}
	}
	return size
}
