package app

import "testing"

// Now Playing has a button for full screen, beside the window's buttons.
func TestNowPlayingHasFullScreenButton(t *testing.T) {
	_, tt, _ := coverApp(t)
	if _, ok := tt.Find("全屏 (F11)"); !ok {
		t.Fatal("no full screen button in Now Playing")
	}
}

// Following the system, the accent is the desktop's, and the app's red
// where the desktop has none; a color chosen is that color.
func TestChosenAccent(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	if got := a.chosenAccent(); got != "" {
		t.Fatalf("default accent %q, want the app's red", got)
	}
	a.settings.Accent = "#3D7BD9"
	if got := a.chosenAccent(); got != "#3D7BD9" {
		t.Fatalf("chosen accent %q", got)
	}
	a.settings.Accent = accentSystem
	if got := a.chosenAccent(); got != "" {
		t.Fatalf("system accent with none known: %q", got)
	}
	a.sysAccent = "#0078D4"
	if got := a.chosenAccent(); got != "#0078D4" {
		t.Fatalf("system accent %q", got)
	}
}

// Closing Now Playing leaves full screen.
func TestClosingNowPlayingLeavesFullScreen(t *testing.T) {
	a, tt, _ := coverApp(t)
	a.npFull = true // as setNpFull would, with a window
	a.nowPlaying = false
	tt.Frame()
	if a.npFull {
		t.Fatal("still full screen with Now Playing closed")
	}
}
