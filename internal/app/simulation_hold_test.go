package app_test

import (
	"image"
	"testing"
	"time"

	"github.com/y3owk1n/neru/internal/config"
	"github.com/y3owk1n/neru/internal/domain"
	"github.com/y3owk1n/neru/internal/domain/action"
	"github.com/y3owk1n/neru/internal/domain/keyvocab"
)

// holdHotkey opens recursive grid with --hold. It is a modifier chord on
// purpose, because a chord's autorepeat is what can reach the global binding
// fallback while the mode is open.
const holdHotkey = "Primary+Shift+H"

// holdGridHotkey opens grid with --hold.
const holdGridHotkey = "Primary+Shift+J"

// holdBareHotkey opens recursive grid with --hold and no action.
const holdBareHotkey = "Primary+Shift+K"

// holdNeverWindow is how long a journey watches for something a release must
// not cause.
const holdNeverWindow = 150 * time.Millisecond

func holdConfig() *config.Config {
	cfg := simConfig()
	cfg.Hotkeys.Bindings[holdHotkey] = []string{"recursive_grid --hold --action left_click"}
	cfg.Hotkeys.Bindings[holdGridHotkey] = []string{"grid --hold --action left_click"}
	cfg.Hotkeys.Bindings[holdBareHotkey] = []string{"recursive_grid --hold"}

	return cfg
}

// topLeftThird is the region "r" zooms recursive grid into.
var topLeftThird = image.Rect(0, 0, simScreen.Dx()/3+1, simScreen.Dy()/3+1)

// TestSimulation_HoldReleaseClicksTheZoomedRegion covers the journey --hold
// exists for: hold the key, zoom with a cell key, let go, and the action runs
// on the region zoomed to before the mode exits.
func TestSimulation_HoldReleaseClicksTheZoomedRegion(t *testing.T) {
	sim := newSimHarness(t, holdConfig(), nil)

	sim.pressHotkey(holdHotkey)
	sim.waitMode(domain.ModeRecursiveGrid)

	sim.press("r")
	sim.waitFor("grid zoomed into the top-left cell", func() bool {
		bounds, ok := sim.overlay.lastRecursiveGridBounds()

		return ok && bounds.In(topLeftThird)
	})

	if clicks := sim.ax.recordedClicks(); len(clicks) != 0 {
		t.Fatalf("clicked %d times before the release, want 0", len(clicks))
	}

	sim.releaseHotkey(holdHotkey)
	sim.waitMode(domain.ModeIdle)

	sim.waitFor("one click", func() bool { return len(sim.ax.recordedClicks()) == 1 })

	click := sim.ax.recordedClicks()[0]
	if click.action != action.TypeLeftClick || !click.point.In(topLeftThird) {
		t.Fatalf("release clicked %v at %v, want a left click in %v",
			click.action, click.point, topLeftThird)
	}
}

// TestSimulation_HoldReleaseClicksTheGridCell is the same journey in grid,
// where a picked cell opens its subgrid and the release clicks the cell.
func TestSimulation_HoldReleaseClicksTheGridCell(t *testing.T) {
	sim := newSimHarness(t, holdConfig(), nil)

	sim.pressHotkey(holdGridHotkey)
	sim.waitMode(domain.ModeGrid)

	sim.waitFor("grid drawn", func() bool { return sim.overlay.lastGrid() != nil })

	cell := sim.overlay.lastGrid().Cells()[0]
	sim.typeLabel(cell.Coordinate())
	sim.waitFor("subgrid open", func() bool { return sim.overlay.subgridCount() > 0 })

	sim.releaseHotkey(holdGridHotkey)
	sim.waitMode(domain.ModeIdle)

	sim.waitFor("one click", func() bool { return len(sim.ax.recordedClicks()) == 1 })

	click := sim.ax.recordedClicks()[0]
	if !click.point.In(cell.Bounds()) {
		t.Fatalf(
			"release clicked at %v, want inside the picked cell %v",
			click.point,
			cell.Bounds(),
		)
	}
}

// TestSimulation_HoldTapCancels pins that a stray tap does nothing. Nothing
// was picked when the key came up, so the mode cancels instead of clicking the
// screen's center.
func TestSimulation_HoldTapCancels(t *testing.T) {
	sim := newSimHarness(t, holdConfig(), nil)

	sim.pressHotkey(holdHotkey)
	sim.releaseHotkey(holdHotkey)

	sim.waitMode(domain.ModeIdle)
	sim.neverMode(domain.ModeRecursiveGrid, holdNeverWindow)

	if clicks := sim.ax.recordedClicks(); len(clicks) != 0 {
		t.Fatalf("a tap clicked %d times, want 0", len(clicks))
	}
}

// TestSimulation_HoldReleaseBeforeItsPressStillCancels pins a tap whose
// release reaches the binder before its press, which the macOS backend allows
// by running each edge on its own goroutine. The release is kept for the press,
// so the mode still cancels rather than staying open until Escape.
func TestSimulation_HoldReleaseBeforeItsPressStillCancels(t *testing.T) {
	sim := newSimHarness(t, holdConfig(), nil)

	sim.waitFor("hold hotkey registered", func() bool {
		return sim.hotkeys.releaseFor(keyvocab.CanonicalHotkeyForPlatform(holdHotkey)) != nil
	})

	sim.releaseHotkey(holdHotkey)
	sim.pressHotkey(holdHotkey)

	sim.waitMode(domain.ModeIdle)
	sim.neverMode(domain.ModeRecursiveGrid, holdNeverWindow)

	if clicks := sim.ax.recordedClicks(); len(clicks) != 0 {
		t.Fatalf("an out-of-order tap clicked %d times, want 0", len(clicks))
	}
}

// TestSimulation_HoldWithoutActionOnlyLeaves pins that a release with no
// --action leaves the mode and runs nothing.
func TestSimulation_HoldWithoutActionOnlyLeaves(t *testing.T) {
	sim := newSimHarness(t, holdConfig(), nil)

	sim.pressHotkey(holdBareHotkey)
	sim.waitMode(domain.ModeRecursiveGrid)

	sim.press("r")
	sim.releaseHotkey(holdBareHotkey)
	sim.waitMode(domain.ModeIdle)

	if clicks := sim.ax.recordedClicks(); len(clicks) != 0 {
		t.Fatalf("release without --action clicked %d times, want 0", len(clicks))
	}
}

// TestSimulation_HoldEscapeCancelsAndTheReleaseIsIgnored pins that Escape
// still cancels during a hold, and that the release coming after it acts on
// nothing.
func TestSimulation_HoldEscapeCancelsAndTheReleaseIsIgnored(t *testing.T) {
	sim := newSimHarness(t, holdConfig(), nil)

	sim.pressHotkey(holdHotkey)
	sim.waitMode(domain.ModeRecursiveGrid)

	sim.press("r", "Escape")
	sim.waitMode(domain.ModeIdle)

	sim.releaseHotkey(holdHotkey)
	sim.neverMode(domain.ModeRecursiveGrid, holdNeverWindow)

	if clicks := sim.ax.recordedClicks(); len(clicks) != 0 {
		t.Fatalf("release after Escape clicked %d times, want 0", len(clicks))
	}
}

// TestSimulation_HoldKeyRepeatDoesNotReopenTheMode pins that the held chord's
// autorepeat, which the mode's own capture sees on Linux, is not run through
// the global binding fallback, where it would reopen the mode and throw the
// zoom away.
func TestSimulation_HoldKeyRepeatDoesNotReopenTheMode(t *testing.T) {
	sim := newSimHarness(t, holdConfig(), nil)

	sim.pressHotkey(holdHotkey)
	sim.waitMode(domain.ModeRecursiveGrid)

	sim.press("r")
	sim.waitFor("grid zoomed into the top-left cell", func() bool {
		bounds, ok := sim.overlay.lastRecursiveGridBounds()

		return ok && bounds.In(topLeftThird)
	})

	draws := sim.overlay.recursiveGridDrawCount()

	sim.press(holdHotkey, holdHotkey)

	if got := sim.overlay.recursiveGridDrawCount(); got != draws {
		t.Fatalf("autorepeat redrew the grid %d times, want 0", got-draws)
	}

	sim.releaseHotkey(holdHotkey)
	sim.waitMode(domain.ModeIdle)

	sim.waitFor("one click", func() bool { return len(sim.ax.recordedClicks()) == 1 })

	if click := sim.ax.recordedClicks()[0]; !click.point.In(topLeftThird) {
		t.Fatalf("release clicked at %v, want inside %v", click.point, topLeftThird)
	}
}
