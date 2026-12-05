package app

import (
	"slices"
	"testing"
)

// Taking over the media keys takes the three of them once, and gives them back
// when it is turned off: another setting changing applies them all again, and
// a key taken twice would fail.
func TestTakeOverTheMediaKeys(t *testing.T) {
	a := newTestApp()
	var registered, unregistered []string
	register, unregister := registerShortcut, unregisterShortcut
	defer func() { registerShortcut, unregisterShortcut = register, unregister }()
	registerShortcut = func(acc string, do func()) error {
		registered = append(registered, acc)
		return nil
	}
	unregisterShortcut = func(acc string) { unregistered = append(unregistered, acc) }

	// Off: the keys stay the system's.
	a.setMediaKeys(false)
	if len(registered) != 0 {
		t.Fatalf("took %v while off", registered)
	}
	a.setMediaKeys(true)
	a.setMediaKeys(true) // as another setting changing does
	a.setMediaKeys(false)
	a.setMediaKeys(false)

	want := []string{"MediaPlayPause", "MediaNextTrack", "MediaPreviousTrack"}
	if !slices.Equal(registered, want) {
		t.Errorf("took %v, want %v", registered, want)
	}
	if !slices.Equal(unregistered, want) {
		t.Errorf("gave back %v, want %v", unregistered, want)
	}
}
