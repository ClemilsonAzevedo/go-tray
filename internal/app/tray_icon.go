package app

import (
	"fmt"
	"runtime"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
	"github.com/clemilsonazevedo/look-news/go-tray/internal/native"
	"github.com/clemilsonazevedo/look-news/go-tray/internal/ui"
)

const (
	trayIconAnimationDelay = 220 * time.Millisecond
	trayIconFrameInterval  = 60 * time.Millisecond
	trayMotionPollInterval = 500 * time.Millisecond
)

var trayPupilPositions = [...]float32{
	12, 11, 10, 9.5, 9, 9.5, 10, 11,
	12, 13, 14, 14.5, 15, 14.5, 14, 13,
}

type trayIconController struct {
	mu                 sync.Mutex
	supported          bool
	ready              bool
	state              ui.TrayState
	setIcon            func(fyne.Resource)
	shouldReduceMotion func() bool
	dispatch           func(func())
	startDelay         time.Duration
	frameInterval      time.Duration
	motionPollInterval time.Duration
	startTimer         *time.Timer
	frameTimer         *time.Timer
	motionTimer        *time.Timer
	generation         uint64
	frame              int
	animating          bool
	reducedMotionShown bool
}

func newTrayIconController() *trayIconController {
	return &trayIconController{
		supported:          supportsDynamicTrayIcon(runtime.GOOS),
		shouldReduceMotion: shouldReduceTrayMotion,
		dispatch:           func(run func()) { fyne.Do(run) },
		startDelay:         trayIconAnimationDelay,
		frameInterval:      trayIconFrameInterval,
		motionPollInterval: trayMotionPollInterval,
	}
}

func supportsDynamicTrayIcon(goos string) bool {
	return goos == "darwin" || goos == "windows"
}

func shouldReduceTrayMotion() bool {
	if app := fyne.CurrentApp(); app != nil && !app.Settings().ShowAnimations() {
		return true
	}
	return native.ShouldReduceMotion()
}

func (c *trayIconController) UpdateState(state ui.TrayState) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.state == state {
		return
	}
	wasLoading := c.state.Loading
	wasReduced := c.reducedMotionShown
	c.state = state
	if !c.supported || !c.ready {
		return
	}
	if !state.Loading {
		c.cancelTimersLocked()
		c.frame = 0
		c.emitLocked(state, 0, false)
		return
	}
	if c.shouldReduceMotion() {
		c.showReducedMotionLocked()
		return
	}
	if wasReduced {
		c.reducedMotionShown = false
		c.stopTimerLocked(&c.motionTimer)
		c.emitLocked(ui.TrayState{HasUnread: state.HasUnread}, 0, false)
		c.scheduleStartLocked()
		return
	}
	if c.animating {
		c.emitLocked(state, c.frame, false)
		return
	}
	if c.startTimer != nil {
		c.emitLocked(ui.TrayState{HasUnread: state.HasUnread}, 0, false)
		return
	}
	if !wasLoading {
		c.beginLoadingLocked()
	}
}

func (c *trayIconController) Attach(setIcon func(fyne.Resource)) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.supported || setIcon == nil {
		return
	}
	c.setIcon = setIcon
	c.ready = true
	if c.state.Loading {
		c.beginLoadingLocked()
		return
	}
	c.emitLocked(c.state, 0, false)
}

func (c *trayIconController) Close() {
	c.mu.Lock()
	c.cancelTimersLocked()
	c.ready = false
	c.setIcon = nil
	c.mu.Unlock()
}

func (c *trayIconController) beginLoadingLocked() {
	if c.shouldReduceMotion() {
		c.showReducedMotionLocked()
		return
	}
	if c.state.HasUnread {
		c.emitLocked(ui.TrayState{HasUnread: true}, 0, false)
	}
	c.scheduleStartLocked()
}

func (c *trayIconController) showReducedMotionLocked() {
	c.stopTimerLocked(&c.startTimer)
	c.stopTimerLocked(&c.frameTimer)
	c.animating = false
	c.frame = 0
	// Emit on every state update so unread changes remain visible during a
	// reduced-motion search.
	c.emitLocked(c.state, 0, true)
	c.reducedMotionShown = true
	c.scheduleMotionPollLocked()
}

func (c *trayIconController) scheduleStartLocked() {
	if c.startTimer != nil {
		return
	}
	generation := c.generation
	c.startTimer = time.AfterFunc(c.startDelay, func() {
		c.dispatch(func() { c.startAnimation(generation) })
	})
}

func (c *trayIconController) startAnimation(generation uint64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if generation != c.generation || !c.ready || !c.state.Loading {
		return
	}
	c.startTimer = nil
	if c.shouldReduceMotion() {
		c.showReducedMotionLocked()
		return
	}
	c.animating = true
	c.frame = 1
	c.emitLocked(c.state, c.frame, false)
	c.scheduleFrameLocked(generation)
}

func (c *trayIconController) scheduleFrameLocked(generation uint64) {
	c.frameTimer = time.AfterFunc(c.frameInterval, func() {
		c.dispatch(func() { c.advanceFrame(generation) })
	})
}

func (c *trayIconController) advanceFrame(generation uint64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if generation != c.generation || !c.ready || !c.state.Loading {
		return
	}
	c.frameTimer = nil
	if c.shouldReduceMotion() {
		c.showReducedMotionLocked()
		return
	}
	c.frame = (c.frame + 1) % len(trayPupilPositions)
	c.emitLocked(c.state, c.frame, false)
	c.scheduleFrameLocked(generation)
}

func (c *trayIconController) scheduleMotionPollLocked() {
	if c.motionTimer != nil {
		return
	}
	generation := c.generation
	c.motionTimer = time.AfterFunc(c.motionPollInterval, func() {
		c.dispatch(func() { c.pollMotionPreference(generation) })
	})
}

func (c *trayIconController) pollMotionPreference(generation uint64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if generation != c.generation || !c.ready || !c.state.Loading {
		return
	}
	c.motionTimer = nil
	if c.shouldReduceMotion() {
		c.scheduleMotionPollLocked()
		return
	}
	c.reducedMotionShown = false
	c.emitLocked(ui.TrayState{HasUnread: c.state.HasUnread}, 0, false)
	c.scheduleStartLocked()
}

func (c *trayIconController) emitLocked(state ui.TrayState, frame int, reducedMotion bool) {
	if c.ready && c.setIcon != nil {
		c.setIcon(trayIconResource(state, frame, reducedMotion))
	}
}

func (c *trayIconController) cancelTimersLocked() {
	c.generation++
	c.stopTimerLocked(&c.startTimer)
	c.stopTimerLocked(&c.frameTimer)
	c.stopTimerLocked(&c.motionTimer)
	c.animating = false
	c.reducedMotionShown = false
}

func (c *trayIconController) stopTimerLocked(timer **time.Timer) {
	if *timer != nil {
		(*timer).Stop()
		*timer = nil
	}
}

func trayIconResource(state ui.TrayState, frame int, reducedMotion bool) fyne.Resource {
	source := fyne.NewStaticResource("look-news-tray.svg", []byte(trayIconSVG(state, frame, reducedMotion)))
	return theme.NewThemedResource(source)
}

func trayIconSVG(state ui.TrayState, frame int, reducedMotion bool) string {
	pupilX := float32(12)
	if state.Loading && !reducedMotion {
		pupilX = trayPupilPositions[frame%len(trayPupilPositions)]
	}
	searchIndicator := ""
	if state.Loading && reducedMotion {
		searchIndicator = `<path class="search-indicator" d="M10.2 2.6h3.6" fill="none" stroke="#000000" stroke-linecap="round" stroke-width="1.8"/>`
	}
	unreadIndicator := ""
	if state.HasUnread {
		unreadIndicator = `<circle class="unread-indicator" cx="20" cy="4.2" r="2.2" fill="#000000"/>`
	}
	return fmt.Sprintf(
		`<svg xmlns="http://www.w3.org/2000/svg" width="26" height="26" viewBox="0 0 24 24"><path d="M2.3 12s3.2-6.4 9.7-6.4 9.7 6.4 9.7 6.4-3.2 6.4-9.7 6.4S2.3 12 2.3 12Z" fill="none" stroke="#000000" stroke-linecap="round" stroke-linejoin="round" stroke-width="1.8"/><circle class="pupil" cx="%.1f" cy="12" r="2.5" fill="#000000"/>%s%s</svg>`,
		pupilX,
		searchIndicator,
		unreadIndicator,
	)
}
