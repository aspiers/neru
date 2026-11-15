//go:build linux

package linux

import "testing"

// A held hotkey reaches the binder as one press and one release. The server
// reports the hold as repeated KeyPress events (detectable autorepeat), and
// the release may arrive after the chord's modifier has come up.
func TestX11HeldHotkeys_AHoldIsOnePressAndOneRelease(t *testing.T) {
	t.Parallel()

	const keycode = 47

	held := x11HeldHotkeys{}

	if !held.press(keycode, 1) {
		t.Fatal("the first press was not reported as a new hold")
	}

	for range 3 {
		if held.press(keycode, 1) {
			t.Fatal(
				"an autorepeat press was reported as a new hold; the binder would restart its repeat",
			)
		}
	}

	id, down := held.release(keycode)
	if !down || id != 1 {
		t.Fatalf("release = (%d, %v), want (1, true)", id, down)
	}

	if _, down := held.release(keycode); down {
		t.Fatal("a second release found the key still down")
	}

	if !held.press(keycode, 1) {
		t.Fatal("a press after the release was not a new hold")
	}
}

// A handed-off key's release is read from the keymap bit vector, one bit per
// keycode, eight to a byte, low bit first.
func TestX11Keymap_Down_ReadsTheKeycodesBit(t *testing.T) {
	t.Parallel()

	var keymap x11Keymap

	keymap[74/8] = 1 << (74 % 8)

	for _, test := range []struct {
		keycode uint32
		want    bool
	}{
		{keycode: 74, want: true},
		{keycode: 73, want: false},
		{keycode: 75, want: false},
		{keycode: 255, want: false},
		{keycode: 256, want: false},
	} {
		if got := keymap.down(test.keycode); got != test.want {
			t.Errorf("down(%d) = %v, want %v", test.keycode, got, test.want)
		}
	}
}
