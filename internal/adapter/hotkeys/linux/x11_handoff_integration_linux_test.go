//go:build integration && linux && cgo

package linux

import (
	"context"
	"os"
	"os/exec"
	"testing"
	"time"

	eventtaplinux "github.com/y3owk1n/neru/internal/adapter/eventtap/linux"
	"github.com/y3owk1n/neru/internal/adapter/platform"
)

// x11HandoffWait bounds each wait for a callback or a dispatched key.
const x11HandoffWait = 2 * time.Second

// TestManager_RegisterWithHandoff_LetsAModeTakeTheKeyboardWhileTheKeyIsHeld
// pins what --hold needs from X11. XGrabKey keeps the whole keyboard for the
// grabbing client from the press to the release, so without the handoff the
// mode's tap gets nothing until the key is up. With it the tap takes the
// keyboard while the key is still held, and the release is still reported
// although its KeyRelease went to the tap.
//
// It presses keys on the X server with xdotool, so it runs only in the
// desktop tier.
func TestManager_RegisterWithHandoff_LetsAModeTakeTheKeyboardWhileTheKeyIsHeld(t *testing.T) {
	if os.Getenv("NERU_DESKTOP_TESTS") == "" {
		t.Skip("skipping desktop-driving test; run `just test-desktop` to include it")
	}

	if os.Getenv("DISPLAY") == "" || platform.DetectLinuxBackend().IsWayland() {
		t.Skip("skipping: no X11 session; this drives the X11 keyboard grab")
	}

	_, lookErr := exec.LookPath("xdotool")
	if lookErr != nil {
		t.Skip("skipping: xdotool is not installed")
	}

	manager := NewManager(nil)
	t.Cleanup(manager.UnregisterAll)

	pressed := make(chan struct{}, 1)
	released := make(chan struct{}, 1)

	_, err := manager.RegisterWithHandoff(
		"F8",
		func() { pressed <- struct{}{} },
		func() { released <- struct{}{} },
	)
	if err != nil {
		t.Fatalf("RegisterWithHandoff() error = %v", err)
	}

	xdotool(t, "keydown", "F8")
	t.Cleanup(func() {
		_ = exec.CommandContext(context.Background(), "xdotool", "keyup", "F8").Run()
	})

	waitX11Handoff(t, pressed, "the press callback")

	keys := make(chan string, 64)
	eventTap := eventtaplinux.NewEventTap(func(key string) { keys <- key }, nil)

	eventTap.Enable()
	t.Cleanup(eventTap.Destroy)

	// The tap retries its grab every 10ms, so pressing too early only types
	// into the root window. Keep pressing until it reads one.
	deadline := time.Now().Add(x11HandoffWait)

	for got := false; !got; {
		if time.Now().After(deadline) {
			t.Fatal("the tap read no key while F8 was held, so the hotkey grab kept the keyboard")
		}

		xdotool(t, "key", "q")

		select {
		case key := <-keys:
			got = key == "q"
		case <-time.After(50 * time.Millisecond):
		}
	}

	select {
	case <-released:
		t.Fatal("the release callback fired while F8 was still held")
	default:
	}

	xdotool(t, "keyup", "F8")
	waitX11Handoff(t, released, "the release callback")
}

// xdotool runs one xdotool command on the X server in DISPLAY.
func xdotool(t *testing.T, args ...string) {
	t.Helper()

	output, err := exec.CommandContext(t.Context(), "xdotool", args...).CombinedOutput()
	if err != nil {
		t.Fatalf("xdotool %v: %v: %s", args, err, output)
	}
}

// waitX11Handoff waits for one signal on done.
func waitX11Handoff(t *testing.T, done <-chan struct{}, what string) {
	t.Helper()

	select {
	case <-done:
	case <-time.After(x11HandoffWait):
		t.Fatalf("timed out waiting for %s", what)
	}
}
