package app

import (
	"bytes"
	"image/png"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	fyneTest "fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"github.com/clemilsonazevedo/look-news/go-tray/internal/ui"
)

func newTrayIconControllerForTests(reduceMotion bool) *trayIconController {
	return &trayIconController{
		supported:          true,
		shouldReduceMotion: func() bool { return reduceMotion },
		dispatch:           func(run func()) { run() },
		startDelay:         trayIconAnimationDelay,
		frameInterval:      trayIconFrameInterval,
		motionPollInterval: trayMotionPollInterval,
	}
}

func TestDynamicTrayIconsAreSupportedOnlyOnMacOS(t *testing.T) {
	for _, test := range []struct {
		goos string
		want bool
	}{
		{goos: "darwin", want: true},
		{goos: "windows", want: false},
		{goos: "linux", want: false},
	} {
		if got := supportsDynamicTrayIcon(test.goos); got != test.want {
			t.Errorf("dynamic tray support for %s = %v, want %v", test.goos, got, test.want)
		}
	}
}

func TestTrayIconSVGCombinesUnreadAndLoadingIndicators(t *testing.T) {
	idle := trayIconSVG(ui.TrayState{}, 0, false)
	unread := trayIconSVG(ui.TrayState{HasUnread: true}, 0, false)
	loading := trayIconSVG(ui.TrayState{Loading: true}, 0, false)
	loadingUnread := trayIconSVG(ui.TrayState{Loading: true, HasUnread: true}, 0, false)

	if !strings.Contains(idle, `width="26" height="26" viewBox="0 0 24 24"`) {
		t.Error("tray icon should use a slightly larger 26-pixel canvas")
	}
	if strings.Contains(idle, `class="unread-indicator"`) || strings.Contains(idle, `class="search-indicator"`) {
		t.Error("idle tray icon should contain only the eye")
	}
	if !strings.Contains(unread, `class="unread-indicator"`) {
		t.Error("unread tray icon should include a dot")
	}
	if strings.Contains(loading, `class="unread-indicator"`) || !strings.Contains(loading, `class="pupil"`) {
		t.Error("loading tray icon should animate the pupil without an unread dot")
	}
	if !strings.Contains(loadingUnread, `class="unread-indicator"`) || !strings.Contains(loadingUnread, `class="pupil"`) {
		t.Error("loading with unread articles should combine the pupil and dot")
	}
}

func TestWindowsAppAndTrayIconsUseTheRoundedPNGIdentity(t *testing.T) {
	for name, resource := range map[string]fyne.Resource{
		"app":  appIconForPlatform("windows"),
		"tray": trayIconForPlatform("windows"),
	} {
		if got, want := resource.Name(), "windows-icon.png"; got != want {
			t.Errorf("Windows %s icon resource = %q, want %q", name, got, want)
		}
		iconImage, err := png.Decode(bytes.NewReader(resource.Content()))
		if err != nil {
			t.Fatalf("decode Windows %s icon: %v", name, err)
		}
		if got, want := iconImage.Bounds().Dx(), 1024; got != want {
			t.Errorf("Windows %s icon width = %d, want %d", name, got, want)
		}
		_, _, _, cornerAlpha := iconImage.At(0, 0).RGBA()
		if cornerAlpha != 0 {
			t.Errorf("Windows %s icon corner alpha = %04x, want transparent rounded corner", name, cornerAlpha)
		}
		_, _, _, centerAlpha := iconImage.At(iconImage.Bounds().Dx()/2, iconImage.Bounds().Dy()/2).RGBA()
		if centerAlpha != 0xFFFF {
			t.Errorf("Windows %s icon center alpha = %04x, want opaque", name, centerAlpha)
		}
	}
	if got, want := appIconForPlatform("darwin").Name(), "icon.png"; got != want {
		t.Errorf("macOS app icon resource = %q, want unchanged %q", got, want)
	}
}

func TestWindowsInitialTrayIconWaitsForStartup(t *testing.T) {
	var icons []fyne.Resource
	onStarted := setupInitialTrayIcon("windows", func(icon fyne.Resource) {
		icons = append(icons, icon)
	})

	if len(icons) != 0 {
		t.Fatalf("Windows tray icons before startup = %d, want none", len(icons))
	}
	if onStarted == nil {
		t.Fatal("Windows tray icon should be scheduled for startup")
	}

	onStarted()
	if len(icons) != 1 || icons[0].Name() != "windows-icon.png" {
		t.Fatalf("Windows tray icons after startup = %v, want the fixed Windows icon", icons)
	}
}

func TestMacOSTrayIconRemainsImmediate(t *testing.T) {
	var icons []fyne.Resource
	onStarted := setupInitialTrayIcon("darwin", func(icon fyne.Resource) {
		icons = append(icons, icon)
	})

	if onStarted != nil {
		t.Fatal("macOS tray icon should not be deferred")
	}
	if len(icons) != 1 {
		t.Fatalf("macOS tray icons during setup = %d, want one", len(icons))
	}
}

func TestTrayIconSVGAnimatesPupilOrShowsReducedMotionLine(t *testing.T) {
	first := trayIconSVG(ui.TrayState{Loading: true}, 0, false)
	second := trayIconSVG(ui.TrayState{Loading: true}, 1, false)
	if first == second {
		t.Error("animation frames should move the pupil")
	}

	static := trayIconSVG(ui.TrayState{Loading: true, HasUnread: true}, 0, true)
	if !strings.Contains(static, `class="search-indicator"`) {
		t.Error("reduced motion should show a short search line")
	}
	if strings.Contains(static, `class="unread-indicator"`) == false {
		t.Error("reduced-motion icon should retain the unread dot")
	}
	if static != trayIconSVG(ui.TrayState{Loading: true, HasUnread: true}, 4, true) {
		t.Error("reduced-motion frames should keep the pupil still")
	}
}

func TestTrayIconControllerKeepsLatestStateUntilTrayIsReady(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(ui.NewTheme())
	t.Cleanup(app.Quit)

	controller := newTrayIconControllerForTests(false)
	controller.UpdateState(ui.TrayState{Loading: true, HasUnread: true})
	var icons []fyne.Resource
	controller.Attach(func(icon fyne.Resource) { icons = append(icons, icon) })
	t.Cleanup(controller.Close)

	if len(icons) != 1 || !strings.Contains(string(icons[0].Content()), `cx="20" cy="4.2" r="2.2"`) {
		t.Fatalf("icon after tray readiness = %v, want current unread state", icons)
	}
}

func TestTrayIconControllerDelaysAndStopsQuickLoadingAnimation(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(ui.NewTheme())
	t.Cleanup(app.Quit)

	controller := newTrayIconControllerForTests(false)
	controller.startDelay = 35 * time.Millisecond
	controller.frameInterval = 10 * time.Millisecond
	var mu sync.Mutex
	var icons []string
	controller.Attach(func(icon fyne.Resource) {
		mu.Lock()
		icons = append(icons, string(icon.Content()))
		mu.Unlock()
	})
	t.Cleanup(controller.Close)

	controller.UpdateState(ui.TrayState{Loading: true})
	controller.UpdateState(ui.TrayState{})
	time.Sleep(60 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	if len(icons) != 2 {
		t.Fatalf("icon updates after a quick response = %d, want initial and restored idle icons", len(icons))
	}
	if strings.Contains(icons[len(icons)-1], `class="search-indicator"`) {
		t.Error("quick requests should never leave a loading indicator visible")
	}
}

func TestTrayIconControllerUsesStaticSearchLineWhenMotionIsReduced(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(ui.NewTheme())
	t.Cleanup(app.Quit)

	controller := newTrayIconControllerForTests(true)
	controller.motionPollInterval = 10 * time.Millisecond
	var mu sync.Mutex
	var icons []string
	controller.Attach(func(icon fyne.Resource) {
		mu.Lock()
		icons = append(icons, string(icon.Content()))
		mu.Unlock()
	})
	t.Cleanup(controller.Close)

	controller.UpdateState(ui.TrayState{Loading: true, HasUnread: true})
	time.Sleep(35 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	if len(icons) != 2 {
		t.Fatalf("icon updates with reduced motion = %d, want idle and static search states", len(icons))
	}
	if !strings.Contains(icons[1], `d="M10.2 2.6h3.6"`) || !strings.Contains(icons[1], `cx="20" cy="4.2" r="2.2"`) {
		t.Error("reduced-motion search should show the static line and retain the unread dot")
	}
}

func TestTrayIconControllerUpdatesUnreadMarkerDuringReducedMotionSearch(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(ui.NewTheme())
	t.Cleanup(app.Quit)

	controller := newTrayIconControllerForTests(true)
	var icons []string
	controller.Attach(func(icon fyne.Resource) { icons = append(icons, string(icon.Content())) })
	t.Cleanup(controller.Close)

	controller.UpdateState(ui.TrayState{Loading: true})
	controller.UpdateState(ui.TrayState{Loading: true, HasUnread: true})

	if len(icons) != 3 {
		t.Fatalf("icon updates during reduced-motion search = %d, want initial and two state updates", len(icons))
	}
	if !strings.Contains(icons[1], `d="M10.2 2.6h3.6"`) || strings.Contains(icons[1], `cx="20" cy="4.2" r="2.2"`) {
		t.Errorf("initial reduced-motion icon = %s, want search indicator without unread dot", icons[1])
	}
	if !strings.Contains(icons[2], `d="M10.2 2.6h3.6"`) || !strings.Contains(icons[2], `cx="20" cy="4.2" r="2.2"`) {
		t.Errorf("updated reduced-motion icon = %s, want search indicator and unread dot", icons[2])
	}
}

func TestTrayIconResourcesAreThemedOnMacOS(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(ui.NewTheme())
	t.Cleanup(app.Quit)

	resource := trayIconResource(ui.TrayState{HasUnread: true}, 0, false)
	_, themed := resource.(*theme.ThemedResource)
	if runtime.GOOS == "darwin" && !themed {
		t.Fatal("macOS tray icon should be a Fyne themed resource")
	}
	if !strings.Contains(string(resource.Content()), `cx="20" cy="4.2" r="2.2"`) {
		t.Error("themed tray resource should preserve the unread marker")
	}
}
