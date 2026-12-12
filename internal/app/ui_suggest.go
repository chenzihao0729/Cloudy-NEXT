package app

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/netease"
)

// suggestDelay is how long typing pauses before suggestions are asked for.
const suggestDelay = 220 * time.Millisecond

// suggestState is what a search may be after, as its query is typed.
type suggestState struct {
	gen     uint64 // changes even when the same query is typed again
	query   string // what they are for
	items   []suggestion
	loading bool
	failed  bool
	shown   bool        // this query's complete popup has been opened
	timer   *time.Timer // waiting for typing to pause
}

// suggestion is a page a query may be after: a song's search, or an
// artist's, album's or playlist's page.
type suggestion struct {
	key          string // its option in the popup
	name, detail string
	kind         string
	route        route
}

type searchInputKey struct{ gen uint64 }

// suggest asks for suggestions for q, once typing pauses.
func (a *app) suggest(q string) {
	s := &a.suggestions
	if q == s.query {
		return
	}
	a.dismissSuggestions()
	s.query, s.loading = q, true
	gen, fetch := s.gen, searchSuggest
	s.timer = time.AfterFunc(suggestDelay, func() {
		res, err := fetch(q)
		a.post(func() { s.receive(gen, res, err) })
	})
}

func (s *suggestState) receive(gen uint64, res netease.Suggestions, err error) {
	if gen != s.gen {
		return
	}
	s.timer, s.loading, s.failed = nil, false, err != nil
	s.items = suggestionList(res)
}

func (a *app) dismissSuggestions() {
	s := &a.suggestions
	if s.timer != nil {
		s.timer.Stop()
	}
	*s = suggestState{gen: s.gen + 1}
}

// suggestionList is the first ten suggestions, the kinds in the order
// chosen for them.
func suggestionList(res netease.Suggestions) []suggestion {
	byKind := map[string][]suggestion{}
	for _, t := range res.Songs {
		detail := t.ArtistNames()
		byKind["songs"] = append(byKind["songs"], suggestion{fmt.Sprint("song:", t.ID), t.Name, detail, "单曲",
			route{page: pageSearch, query: suggestionSearchText(t.Name, detail), kind: netease.SearchSongs}})
	}
	for _, ar := range res.Artists {
		byKind["artists"] = append(byKind["artists"], suggestion{fmt.Sprint("artist:", ar.ID), ar.Name, "", "歌手",
			route{page: pageArtist, id: ar.ID}})
	}
	for _, al := range res.Albums {
		byKind["albums"] = append(byKind["albums"], suggestion{fmt.Sprint("album:", al.ID), al.Name, al.ArtistNames(), "专辑",
			route{page: pageAlbum, id: al.ID}})
	}
	for _, pl := range res.Playlists {
		byKind["playlists"] = append(byKind["playlists"], suggestion{fmt.Sprint("playlist:", pl.ID), pl.Name, pl.Creator.Nickname, "歌单",
			route{page: pagePlaylist, id: pl.ID}})
	}
	var out []suggestion
	for _, kind := range append(res.Order, "songs", "artists", "albums", "playlists") {
		out = append(out, byKind[kind]...)
		delete(byKind, kind) // listed once, if also in the order
	}
	return out[:min(len(out), 10)]
}

func suggestionSearchText(name, detail string) string {
	if detail = strings.TrimSpace(detail); detail != "" {
		return strings.TrimSpace(name) + " " + detail
	}
	return strings.TrimSpace(name)
}

// searchField is the search field atop the sidebar, which suggests what
// its query may be after as it is typed, and, empty, lists the searches
// before.
func (a *app) searchField(c *ui.Context) {
	p := a.pal
	ui.Box(c.Key("search-dismiss-focus")).Absolute().Size(1, 1).FocusRing(false).FocusBind(&a.searchFocus, "dismiss")
	field := ui.Row(c).Height(34).Padding(0, 12, 0, 4).Gap(7).Radius(17).AlignItems(ui.Center).Margin(0, 0, 14, 0)
	if c.Focused(a.searchBox) {
		field.Background(p.bg).Shadow(0, 0, 0, 3, p.accent.Alpha(0.25)).Border(1, p.accent.Alpha(0.6))
	} else {
		field.Background(p.hover).Border(1, p.hairline)
	}
	field.Children(func() {
		platformOpen := a.searchPlatformPicker(c)
		in := ui.TextInputBase(c.Key(searchInputKey{a.searchInputGen}), &a.query).Bind(&a.searchBox).FocusBind(&a.searchFocus, "input").Grow(1).MinWidth(0).
			Placeholder("搜索歌曲、歌手、播客").FontSize(13).Label("搜索")
		a.songRecognitionButton(c)
		q := strings.TrimSpace(a.query)
		// With something typed, an ✕ takes it all away; the field keeps
		// the focus it had.
		if a.query != "" {
			iconButton(c.Key("clear-query"), iconX, 14, p.muted, "清除").Size(24, 28).KeepFocus().OnClick(func() {
				a.query = ""
			})
		}

		s := &a.suggestions
		focused := in.Focused()
		if focused && !platformOpen && q != "" {
			a.suggest(q)
		}
		// A non-empty popup opens only after its suggestions are complete.
		// Opening while the debounce or request is pending used to animate a
		// one-row menu, then jump taller when the results arrived.
		if q != "" && s.query == q {
			if s.loading {
				a.suggestOpen = false
			} else if focused && !s.shown {
				a.suggestOpen = true
				a.suggestAt = -1
				s.shown = true
			}
		}
		// Empty, it lists the searches before, if any.
		if q == "" && focused && !platformOpen && len(a.settings.SearchHistory) > 0 {
			if !a.suggestOpen {
				a.suggestAt = -1
			}
			a.suggestOpen = true
		}
		// It grows down out of the field's foot, as Spotlight's, from a
		// sliver under it as wide as it: over the field, it hid what is
		// typed. It goes back into it as rows built where it was, as it
		// last showed (growGhost): the combobox builds it no more.
		open := a.suggestOpen
		grown := a.growK(c, "suggest", open, growOpen)
		from := field.Bounds()
		from.Y, from.H = from.Y+from.H+8, 10
		var chosen string
		optionAt := 0
		var shown suggestShown
		popup := ui.PopoverBase(c.Key("search-suggestions"), field, &a.suggestOpen, func(panel ui.Element) {
			panel.AttachTo(field, ui.AnchorBottomStart, ui.AnchorTopStart).Width(360).Margin(8, 0, 0, 0)
			shown = suggestShown{q: q}
			if q == "" {
				panel.Label("搜索历史")
				shown.history = a.settings.SearchHistory
			} else {
				panel.Label("搜索建议")
				if s.query == q {
					shown.items = s.items
				}
			}
			a.suggestShown = shown
			a.growInside(c, panel, "suggest", grown, true, from, 8, 20, 360, 0, a.suggestList(c, shown, func(key, label string) ui.Element {
				row := ui.ButtonBase(c.Key(key)).Label(label).FocusRing(false)
				if row.Hovered() || optionAt == a.suggestAt {
					row.Background(p.hover)
				}
				if row.Clicked() {
					chosen = key
				}
				optionAt++
				return row
			}, func() {
				iconButton(c.Key("clear"), iconTrash, 14, p.muted, "清空搜索历史").OnClick(a.clearSearchHistory)
			}))
		})
		if popup.Dismissed() {
			// A popover dismisses on the first outside press. Clearing the
			// focus binding also ends text entry on that same interaction.
			a.searchFocus = "dismiss"
			a.dismissSuggestions()
			a.growShut("suggest")
			open = false
		}
		if !open {
			a.growGhost(c, "suggest", grown, from, 8, 20, 360, 0, a.suggestList(c, a.suggestShown, func(key, _ string) ui.Element {
				return ui.Row(c.Key(key))
			}, func() {
				ui.Box(c).Size(30, 30)
			}))
		}
		keys := suggestionKeys(shown)
		if open && len(keys) > 0 {
			if popup.OverlayShortcut(0, ui.KeyDown) {
				a.suggestAt = min(a.suggestAt+1, len(keys)-1)
			}
			if popup.OverlayShortcut(0, ui.KeyUp) {
				if a.suggestAt <= 0 {
					a.suggestAt = len(keys) - 1
				} else {
					a.suggestAt--
				}
			}
		}
		if chosen != "" {
			a.choose(chosen, q)
		} else if in.Submitted() && q != "" {
			if a.suggestAt >= 0 && a.suggestAt < len(keys) {
				a.choose(keys[a.suggestAt], q)
			} else {
				a.suggestOpen = false
				a.search(q)
			}
		} else if in.Submitted() && a.suggestAt >= 0 && a.suggestAt < len(keys) {
			a.choose(keys[a.suggestAt], q)
		}
	})
}

func suggestionKeys(shown suggestShown) []string {
	if shown.q == "" {
		keys := make([]string, len(shown.history))
		for i, history := range shown.history {
			keys[i] = "history:" + history
		}
		return keys
	}
	keys := make([]string, 1, len(shown.items)+1)
	keys[0] = "query"
	for _, item := range shown.items {
		keys = append(keys, item.key)
	}
	return keys
}

type searchPlatformOption struct {
	id, label, short string
}

var searchPlatformOptions = []searchPlatformOption{
	{"", "全部平台", ""},
	{"wy", "网易云音乐", "wy"},
	{"tx", "QQ音乐", "tx"},
	{"kg", "酷狗音乐", "kg"},
	{"kw", "酷我音乐", "kw"},
	{"mg", "咪咕音乐", "mg"},
}

// searchPlatformPicker keeps the source switch on the search icon, using
// the same growing pane and highlighted rows as the other app selects.
func (a *app) searchPlatformPicker(c *ui.Context) bool {
	p := a.pal
	before := a.searchPlatform
	sel := ui.SelectBase(c.Key("search-platform"), &a.searchPlatform)
	label := "搜索平台：全部平台"
	for _, option := range searchPlatformOptions {
		if option.id == a.searchPlatform {
			label = "搜索平台：" + option.label
			break
		}
	}
	trigger := sel.Trigger.Size(30, 26).Gap(3).Radius(999).Center().FocusRing(false).Label(label).
		Background(sel.Trigger.AnimateColor("bg", func() ui.Color {
			if sel.Trigger.Hovered() {
				return p.press
			}
			return ui.Transparent
		}(), motionHover)).Tooltip(label)
	trigger.Children(func() {
		searchPlatformMark(c, a.searchPlatform, 15).Shrink(0).TextColor(p.muted)
	})
	key := "search-platform"
	open := sel.Open()
	if a.platformOpen && !open {
		// Closing the source menu must not reveal history merely because the
		// menu kept the editor active. History returns on an explicit click.
		a.searchFocus = ""
		a.searchBox.CancelFocus(c)
		a.suggestOpen = false
		a.growShut("suggest")
	}
	a.platformOpen = open
	if open && a.suggestOpen {
		// The source menu and search history occupy the same area. Opening
		// the source menu dismisses the history on that same click, while
		// the query remains ready to type.
		a.suggestOpen = false
		a.dismissSuggestions()
		a.growShut("suggest")
		a.searchFocus = ""
	}
	grown := a.growK(c, key, open, growOpen)
	from := trigger.Bounds()
	const rowH, rowGap, pad, width = float32(32), float32(1), float32(6), float32(178)
	list := func(item func(searchPlatformOption) ui.Element) func(ui.Element) {
		return func(body ui.Element) {
			body.Padding(pad).Gap(rowGap).TextColor(p.text).Role(ui.RoleMenu).Label("搜索平台")
			body.Children(func() {
				for _, option := range searchPlatformOptions {
					row := item(option).Height(rowH).PaddingX(8).Gap(9).Radius(8).AlignItems(ui.Center).Label(option.label)
					row.Children(func() {
						badge := ui.Box(c).Size(20, 20).Radius(8).Center().Background(p.accent.Alpha(0.12))
						badge.Children(func() {
							searchPlatformMark(c, option.id, 13).TextColor(p.accent)
						})
						ui.Text(c, option.label).FontSize(12.5).SingleLine().Grow(1)
						if option.id == a.searchPlatform {
							ui.Icon(c, iconCheck).Size(13, 13).Shrink(0).TextColor(p.accent)
						}
					})
				}
			})
		}
	}
	sel.Popup(func(panel ui.Element) {
		panel.Width(width).Margin(6, 0, 0, 0).TextColor(p.text)
		a.growInside(c, panel, key, grown, true, from, 14, 18, width, 0, list(func(option searchPlatformOption) ui.Element {
			row := sel.Item(option.id)
			if row.Highlighted() {
				row.Background(p.hover)
			}
			return row
		}))
	})
	if !open {
		a.growGhost(c, key, grown, from, 14, 18, width, 0, list(func(option searchPlatformOption) ui.Element {
			return ui.Row(c.Key("source-" + option.id))
		}))
	}
	if before == a.searchPlatform {
		return open
	}
	a.settings.SearchPlatform = a.searchPlatform
	if err := a.settings.save(); err != nil {
		log.Printf("save search platform: %v", err)
	}
	if a.route.page == pageSearch {
		r := a.route
		r.kind = netease.SearchSongs
		r.platform = a.searchPlatform
		a.searchFor(r)
	}
	return open
}

// choose goes where the option chosen in the search field's popup goes.
func (a *app) choose(key, q string) {
	if h, ok := strings.CutPrefix(key, "history:"); ok {
		a.fillSearchInput(h)
		a.closeSuggestions()
		a.search(h)
		return
	}
	if key == "query" {
		a.fillSearchInput(q)
		a.closeSuggestions()
		a.search(q)
		return
	}
	for _, sg := range a.suggestions.items {
		if sg.key != key {
			continue
		}
		selected := suggestionSearchText(sg.name, sg.detail)
		a.fillSearchInput(selected)
		a.closeSuggestions()
		if sg.route.page == pageSearch {
			sg.route.query = selected
			sg.route.platform = a.searchPlatform
			a.searchFor(sg.route)
			return
		}
		a.rememberSearch(q)
		a.open(sg.route)
		return
	}
}

func (a *app) fillSearchInput(text string) {
	a.query = text
	a.searchInputGen++
}

func (a *app) closeSuggestions() {
	a.suggestOpen = false
	a.searchFocus = "dismiss"
	a.dismissSuggestions()
	a.growShut("suggest")
}

// suggestShown is what the search field's popup showed: the searches
// before, with no query, or the suggestions for q.
type suggestShown struct {
	q       string
	history []string
	items   []suggestion
}

// suggestList fills the search field's popup with what shown holds, each
// option a row option makes, which the popup's items are, and clear the
// button clearing the searches before.
func (a *app) suggestList(c *ui.Context, shown suggestShown, option func(key, label string) ui.Element, clear func()) func(body ui.Element) {
	p := a.pal
	return func(body ui.Element) {
		body.Padding(6)
		body.Children(func() {
			row := func(key, label string) ui.Element {
				return option(key, label).MinHeight(36).Padding(6, 10).Gap(10).Radius(14).AlignItems(ui.Center)
			}
			if shown.q == "" {
				ui.Row(c).Padding(2, 4, 2, 10).AlignItems(ui.Center).Children(func() {
					ui.Text(c, "搜索历史").FontSize(12).TextColor(p.muted).Grow(1)
					clear()
				})
				for _, h := range shown.history {
					row("history:"+h, h).Justify(ui.Start).Children(func() {
						ui.Icon(c, iconSearch).Size(13, 13).TextColor(p.muted)
						ui.Text(c, h).FontSize(13).SingleLine().Shrink(1).MinWidth(0)
					})
				}
				return
			}
			// The query first, which Enter searches as typed.
			q := shown.q
			row("query", "搜索“"+q+"”").Justify(ui.Start).Children(func() {
				ui.Icon(c, iconSearch).Size(13, 13).TextColor(p.muted)
				ui.Text(c, "搜索“"+q+"”").FontSize(13).FontWeight(500).SingleLine().Shrink(1).MinWidth(0)
			})
			for _, sg := range shown.items {
				row(sg.key, sg.kind+"："+sg.name).Children(func() {
					ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(2).Children(func() {
						ui.Text(c, sg.name).FontSize(13).SingleLine()
						if sg.detail != "" {
							ui.Text(c, sg.detail).FontSize(11.5).TextColor(p.muted).SingleLine()
						}
					})
					ui.Text(c, sg.kind).FontSize(11.5).TextColor(p.faint)
				})
			}
		})
	}
}
