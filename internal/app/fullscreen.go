package app

import "github.com/egoist/mygo/ui"

const npTopGap = 4

// The window can take the whole screen, the taskbar too: F11, from any
// page, or the button at Now Playing's top right go in and out, as Escape
// goes out. Hiding the window or quitting leaves it, so that it never
// comes back covering the screen.

var (
	iconFullScreen = strokeIcon(`<path d="M15 3h6v6"/><path d="M9 21H3v-6"/><path d="M21 3l-7 7"/><path d="M3 21l7-7"/>`)
	iconLeaveFull  = strokeIcon(`<path d="M4 14h6v6"/><path d="M20 10h-6V4"/><path d="M14 10l7-7"/><path d="M3 21l7-7"/>`)
)

// setNpFull puts the main window in full screen, or takes it out.
func (a *app) setNpFull(v bool) {
	if a.npFull == v {
		return
	}
	a.npFull = v
	if a.win != nil {
		a.win.SetFullScreen(v)
	}
}

// hideMain hides the main window, out of full screen first, so that it
// does not come back covering the screen.
func (a *app) hideMain() {
	a.closeSongRecognition()
	a.closePrivateMessages()
	a.setNpFull(false)
	if a.win != nil {
		a.win.Hide()
	}
}

// fullScreenButton is the button at Now Playing's top right that goes in
// and out of full screen, left of the window's own buttons.
func (a *app) fullScreenButton(c *ui.Context, shown bool) {
	icon, label := iconFullScreen, "全屏 (F11)"
	if a.npFull {
		icon, label = iconLeaveFull, "退出全屏 (Esc)"
	}
	right := c.TitleBar().Right + 14
	reveal(ui.Row(c.Key("full-reveal")).Absolute().Top(0).Right(right).Height(topBar(c)).Gap(npTopGap).AlignItems(ui.Center), shown).Children(func() {
		if iconButton(c.Key("full"), icon, 18, white.Alpha(0.7), label).Tooltip(label).Clicked() {
			a.setNpFull(!a.npFull)
		}
		gear := iconButton(c.Key("np-settings"), iconSettings, 18, white.Alpha(0.7), "设置").Tooltip("设置")
		if gear.Clicked() {
			a.growFrom("settings", gear, 14)
			a.openSettingsAt(a.npSettingsAt())
			a.settingsView.fromNp = true
		}
	})
}

// npSettingsAt is the category Now Playing's gear opens. Once the listener
// chooses 播放页 or 歌词 from that entry point, keep using it next time.
func (a *app) npSettingsAt() settingsCategory {
	switch a.settings.NpGear {
	case "nowPlaying":
		return settingsNowPlaying
	case "lyrics":
		return settingsLyrics
	}
	return npSettingsFor(a.npPane)
}

func (a *app) keepNpGear(tab settingsCategory) {
	if !a.settingsView.fromNp {
		return
	}
	was := a.settings.NpGear
	switch tab {
	case settingsNowPlaying:
		a.settings.NpGear = "nowPlaying"
	case settingsLyrics:
		a.settings.NpGear = "lyrics"
	}
	if a.settings.NpGear != was {
		a.settings.save()
	}
}

func npSettingsFor(pane int) settingsCategory {
	switch pane {
	case paneLyrics, paneStage:
		return settingsLyrics
	}
	return settingsNowPlaying
}
