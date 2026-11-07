package modes

import (
	"image"

	"github.com/y3owk1n/neru/internal/domain/keyvocab"
	"github.com/y3owk1n/neru/internal/domain/modecmd"
)

// ArmHold records that the global hotkey key is about to run a binding that
// opens a mode with --hold. The activation it runs claims the key, so the
// key's release can end that session and its autorepeat cannot reach the mode.
//
// The binder calls it synchronously before the binding's steps run, the way it
// calls SuppressModifiersForHotkey, and calls ReleaseHold with the same key
// once they have run and the key is up.
func (h *Handler) ArmHold(key string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.armedHoldKey = key
}

// ReleaseHold ends the session key holds open, as a completed selection would.
// It disarms key either way, so an activation that never claimed it (a refused
// or disabled mode) cannot pass it to a later one.
func (h *Handler) ReleaseHold(key string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.armedHoldKey == key {
		h.armedHoldKey = ""
	}

	if h.heldBy == "" || h.heldBy != key {
		return
	}

	h.heldBy = ""

	releaser, ok := activeModeEffect[holdReleaser](&h.handlerState, extensionHoldRelease)
	if !ok {
		h.exitMode()

		return
	}

	releaser.ReleaseHold()
}

// claimHold hands the armed key to the session an activation just opened. An
// activation without --hold, or one that left no mode open, claims nothing.
// Caller must hold h.mu.
func (h *handlerState) claimHold(activation modecmd.Activation) {
	// Nothing armed is --hold with no key to release: from the CLI, a mode's
	// own table, or on Linux a [hotkeys] chord pressed inside another mode,
	// which the mode's global fallback runs without the binder. The mode
	// opens as without it, and a hold already open keeps its key.
	if activation.Hold == nil || !*activation.Hold || h.armedHoldKey == "" ||
		h.appState.CurrentMode() != activation.Mode {
		return
	}

	h.heldBy = h.armedHoldKey
	h.armedHoldKey = ""
}

// isHoldRepeat reports whether key is the autorepeat of the hotkey holding the
// session open. On Linux the mode's capture sees those repeats, and a modifier
// chord would otherwise reach the global binding fallback and reopen the mode.
// Caller must hold h.mu.
func (h *handlerState) isHoldRepeat(key string) bool {
	return h.heldBy != "" &&
		keyvocab.NormalizeKeyForComparison(key) == keyvocab.NormalizeKeyForComparison(h.heldBy)
}

// finishHold ends a held session on its current selection. Nothing picked, or
// no --action to run, leaves the mode as Escape does. Otherwise the action runs
// at point and the mode exits, never repeating, since the key that would keep
// it open is up. Caller must hold h.mu.
func (h *handlerState) finishHold(
	picked bool,
	point image.Point,
	pendingAction, pendingModifier *string,
) {
	if !picked || pendingAction == nil {
		h.exitMode()

		return
	}

	h.moveCursorAndHandleAction(point, pendingAction, pendingModifier, false, nil)
}

// ReleaseHold finishes the grid session on the cell picked so far.
func (m *GridMode) ReleaseHold() {
	handler := m.handler

	if handler.grid == nil || handler.grid.Context == nil {
		handler.exitMode()

		return
	}

	_, picked := m.SelectionRegion()
	point, hasPoint := handler.grid.Context.SelectionPoint()

	handler.finishHold(
		picked && hasPoint,
		point,
		handler.grid.Context.PendingAction(),
		handler.grid.Context.PendingModifier(),
	)
}

// ReleaseHold finishes the recursive-grid session on the region zoomed to so
// far.
func (m *RecursiveGridMode) ReleaseHold() {
	handler := m.handler

	if handler.recursiveGrid == nil || handler.recursiveGrid.Context == nil {
		handler.exitMode()

		return
	}

	_, picked := m.SelectionRegion()
	point, hasPoint := handler.recursiveGrid.Context.SelectionPoint()

	handler.finishHold(
		picked && hasPoint,
		point,
		handler.recursiveGrid.Context.PendingAction(),
		handler.recursiveGrid.Context.PendingModifier(),
	)
}
