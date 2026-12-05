package app

import (
	"log"
	"runtime"

	"github.com/egoist/mygo"
)

// The keyboard's media keys, which Windows sends to the one player it
// considers current: another player that claimed it, as NetEase Cloud Music
// does, keeps them even while it plays nothing. Taking them as global
// shortcuts has them control this app whatever that player says.

// mediaShortcut is a global shortcut that takes a media key.
type mediaShortcut struct {
	acc string
	do  func()
}

// mediaShortcuts are the media keys the app takes, and what each does: play
// or pause, the next song, and the previous one.
func (a *app) mediaShortcuts() []mediaShortcut {
	if a.pl == nil {
		return nil
	}
	return []mediaShortcut{
		{"MediaPlayPause", a.pl.TogglePlay},
		{"MediaNextTrack", a.pl.Next},
		{"MediaPreviousTrack", a.pl.Prev},
	}
}

// registerShortcut and unregisterShortcut are mygo's global shortcuts, which
// tests replace. Before the app runs they do nothing: registering one then
// would wait for a main thread that isn't there yet.
var (
	registerShortcut = func(acc string, do func()) error {
		if !mygo.App.IsReady() {
			return nil
		}
		return mygo.GlobalShortcut.Register(acc, do)
	}
	unregisterShortcut = func(acc string) {
		if !mygo.App.IsReady() {
			return
		}
		mygo.GlobalShortcut.Unregister(acc)
	}
)

// applyMediaKeys takes the media keys or gives them back, as the settings say:
// on Windows only, the system whose keys go to one player alone.
func (a *app) applyMediaKeys() {
	a.setMediaKeys(runtime.GOOS == "windows" && a.settings.MediaKeys)
}

// setMediaKeys takes the media keys from the system, or gives them back.
// Asked for what it already does, it changes nothing: another setting being
// changed applies them all, and taking a key twice would fail.
func (a *app) setMediaKeys(take bool) {
	if a.pl == nil || take == a.mediaKeys {
		return
	}
	a.mediaKeys = take
	if !take {
		for _, k := range a.mediaShortcuts() {
			unregisterShortcut(k.acc)
		}
		return
	}
	for _, k := range a.mediaShortcuts() {
		// A key another app registered before this one stays there: the
		// others still work, and the system routes the one that didn't.
		if err := registerShortcut(k.acc, k.do); err != nil {
			log.Printf("media keys: %v", err)
		}
	}
}
