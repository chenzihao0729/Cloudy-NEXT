package app

import (
	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/netease"
)

// A song's row, under the pointer, shows what can be done with it without
// playing it, after its title, as NetEase's own app does (#245): download
// it, add it to a playlist, or read its comments. The row's context menu
// opens on right-click. The buttons keep their room in the row, which they
// come into as it is looked at, and stay while a menu one of them opened is open.

// The icons of a row's buttons, drawn round as NetEase draws them.
var (
	iconRowDownload   = strokeIcon(`<circle cx="12" cy="12" r="9"/><path d="M12 7.5v8"/><path d="m8.5 12.5 3.5 3.5 3.5-3.5"/>`)
	iconRowDownloaded = strokeIcon(`<circle cx="12" cy="12" r="9"/><path d="m8 12.4 2.8 2.8 5.2-5.6"/>`)
	iconRowAdd        = strokeIcon(`<rect x="3.5" y="3.5" width="17" height="17" rx="4.5"/><path d="M12 8.5v7"/><path d="M8.5 12h7"/>`)
	// iconBarAdd is iconRowAdd for the player bar, its lines on whole units
	// so that crisp draws them on whole pixels at 150 % (TestBarToolsCrisp).
	iconBarAdd = strokeIcon(`<rect x="4" y="4" width="16" height="16" rx="4.5"/><path d="M12 8v8"/><path d="M8 12h8"/>`)
)

// rowActsSize is how large a row's icons are, and rowActsW how wide its
// three buttons are together: each the icon and 12 round it, 2 apart.
const (
	rowActsSize  = 16
	rowActsW     = 3*(rowActsSize+12) + 2*2
	rowActsInset = 16
	rowActsShift = -6
)

// rowActsFit reports whether a page w wide has room for a row's buttons.
func rowActsFit(w float32) bool { return w >= 640 }

// rowActsHeld reports whether a menu one of tr's row's buttons opened is
// open: the row keeps them, and its hover.
func (a *app) rowActsHeld(tr *netease.Track) bool {
	return a.menu.open && a.more.rowActs == tr.ID && tr.ID != 0
}

// rowActs are tr's buttons in its row, listed in pid if set, shown as far
// as shown says, 0 to 1. A file NetEase knows nothing of has its menu only.
func (a *app) rowActs(c *ui.Context, row ui.Element, tr *netease.Track, pid int64, show bool) {
	p := a.pal
	k := b2f(show)
	if a.motion != motionOff {
		k = row.AnimateTo("acts", k, motionHover)
	}
	// The slot is a full row high, between the song details and album. Its
	// controls stay centered in the row and clear of the album column.
	slot := ui.Box(c.Key("acts-slot")).Width(rowActsW + rowActsInset).Height(songRowH).Shrink(0)
	ink := p.muted
	song := *tr
	// A right click on one of them is on the row: its menu.
	menu := func(b ui.Element) ui.Element {
		a.songContext(b, &song, pid)
		return b
	}
	slot.Children(func() {
		acts := ui.Row(c.Key("acts")).Absolute().Right(rowActsInset).Top((songRowH - (rowActsSize + 12)) / 2).
			Width(rowActsW).Height(rowActsSize + 12).Gap(2).AlignItems(ui.Center).Justify(ui.End)
		acts.Translate(rowActsShift, 0)
		if k < 0.999 {
			acts.Opacity(k)
		}
		if !show {
			// Away, they take no clicks: the row's are its own.
			acts.PassThrough()
		}
		if k < 0.005 {
			// Gone, they are not built, their room kept: a long list's rows
			// would have three buttons each, read out and clicked by name.
			acts.Children(func() {})
			return
		}
		acts.Children(func() {
			netEase := tr.ID > 0 && tr.ProgramID == 0
			if netEase {
				if a.downloadedSong(tr) {
					done := menu(iconButton(c.Key("downloaded"), iconRowDownloaded, rowActsSize, p.accent.Alpha(0.85), "已下载"))
					done.Tooltip("已下载")
				} else if b := menu(iconButton(c.Key("download"), iconRowDownload, rowActsSize, ink, "下载")).Tooltip("下载"); b.Clicked() {
					a.startDownload(song)
				}
				add := menu(iconButton(c.Key("add"), iconRowAdd, rowActsSize, ink, "添加到歌单")).Tooltip("添加到歌单")
				if add.Clicked() {
					a.rowAddTo(add, song, pid)
				}
			} else {
				// Their room kept, the rows' columns stay in line.
				ui.Box(c).Size(2*(rowActsSize+12)+2, rowActsSize+12)
			}
			if commentable(tr) {
				cm := menu(iconButton(c.Key("comments"), iconComment, rowActsSize-1, ink, "查看评论")).Tooltip("评论")
				if a.songCommentsOut(tr.ID) {
					cm.TextColor(p.text)
				}
				if cm.Clicked() {
					a.toggleSongComments(song)
				}
			} else {
				ui.Box(c).Size(rowActsSize+12, rowActsSize+12)
			}
		})
	})
}

// downloadedSong reports whether tr is downloaded, its file in the
// downloads.
func (a *app) downloadedSong(tr *netease.Track) bool {
	if tr.LocalPath != "" {
		return a.inDownloads(tr.LocalPath)
	}
	return a.downloaded(tr.ID)
}

// rowAddTo opens, under b, the playlists to add tr to, as 添加到歌单 of its
// menu lists them; signed out, it asks to sign in.
func (a *app) rowAddTo(b ui.Element, tr netease.Track, pid int64) {
	if a.profile == nil {
		a.toast = "登录后才能添加到歌单"
		a.openLogin()
		return
	}
	for _, act := range a.playlistActions(&tr, pid) {
		if act.sub != nil {
			a.more.rowActs = tr.ID
			a.menuBelow(b, false, act.sub, a.songHead(&tr))
			return
		}
	}
}

// withComments adds 查看评论 to group, a group of tr's menu: its comments
// come out over the page. The song playing has none: the bar and Now
// Playing have its comments' button, and the bar's menu, a row longer, no
// longer fit a short window. On Now Playing, another song's drawer would
// come out behind it.
func (a *app) withComments(group []menuAction, tr netease.Track) []menuAction {
	if !commentable(&tr) || a.nowPlaying {
		return group
	}
	if cur := a.pl.Current(); cur != nil && cur.ID == tr.ID {
		return group
	}
	return append(group, menuAction{label: "查看评论", icon: iconComment, do: func() { a.openSongComments(tr) }})
}

// openSongComments brings the comments of tr out over the page.
func (a *app) openSongComments(tr netease.Track) {
	if !a.songCommentsOut(tr.ID) {
		a.toggleSongComments(tr)
	}
}

// commentAbout keys the line of the comments' drawer saying whose they
// are (drawComments).
type commentAbout struct{ text string }
