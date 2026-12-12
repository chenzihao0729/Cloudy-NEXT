package app

import (
	"github.com/egoist/mygo/ui"
	"netease-music-mygo/internal/netease"
	"netease-music-mygo/internal/qqmusic"
	"netease-music-mygo/internal/sourcecatalog"
	"testing"
)

// Clicking a QQ artist routes by singer MID and Back restores the search route.
func TestQQArtistLinkAndBack(t *testing.T) {
	old := openQQSongArtist
	defer func() { openQQSongArtist = old }()
	openQQSongArtist = func(a *app, song netease.Track, ar netease.Artist) {
		a.openPage(route{page: pageQQArtist, sourceID: ar.SourceMID, query: ar.Name})
	}
	a := newTestApp()
	a.settings = defaultSettings()
	search := route{page: pageSearch, query: "晴天", kind: netease.SearchSongs}
	a.route = search
	a.searches[search] = &searchData{}
	a.qqArtists = map[string]*qqArtistData{"jay-mid": {page: paged{loaded: true}}}
	song := providerTrack("tx", sourcecatalog.Song{ID: "song", Name: "晴天", Artists: []string{"周杰伦"}, ArtistMIDs: []string{"jay-mid"}})
	tt := ui.NewTester(func(c *ui.Context) {
		a.pal = paletteFor(c.Theme())
		a.trackRows(c, []netease.Track{song}, true, func(*ui.Context) {})
	}, 1200, 800)
	tt.Frame()
	if err := tt.Click("周杰伦"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.route.page != pageQQArtist || a.route.sourceID != "jay-mid" {
		t.Fatalf("wrong artist route: %+v", a.route)
	}
	if len(a.history) == 0 || a.history[len(a.history)-1] != search {
		t.Fatal("search route was not preserved for Back")
	}
	if song.Artists[0].ID != 0 {
		t.Fatal("QQ singer ID assigned to NetEase namespace")
	}
}

// A QQ-scoped result opens the QQ artist directly; only merged search may
// resolve the recording to an equivalent NetEase artist page.
func TestScopedQQArtistLinkKeepsQQIdentity(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.route = route{page: pageSearch, query: "晴天", platform: "tx"}
	a.qqArtists = map[string]*qqArtistData{"jay-mid": {page: paged{loaded: true}}}
	song := providerTrack("tx", sourcecatalog.Song{ID: "song", Name: "晴天", Artists: []string{"周杰伦"}, ArtistMIDs: []string{"jay-mid"}})
	tt := ui.NewTester(func(c *ui.Context) {
		a.pal = paletteFor(c.Theme())
		if a.route.page == pageSearch {
			a.trackRows(c, []netease.Track{song}, true, func(*ui.Context) {})
		}
	}, 1200, 800)
	tt.Frame()
	if err := tt.Click("周杰伦"); err != nil {
		t.Fatal(err)
	}
	if a.route.page != pageQQArtist || a.route.platform != "tx" || a.route.sourceID != "jay-mid" {
		t.Fatalf("wrong scoped QQ artist route: %+v", a.route)
	}
}

// Provider artist headers show counts without repeating the platform name.
func TestSourceArtistHeaderOmitsPlatformName(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	r := route{page: pageQQArtist, platform: "tx", sourceID: "jay-mid", query: "周杰伦"}
	a.route = r
	a.qqArtists = map[string]*qqArtistData{"jay-mid": {
		profile: sourceArtistProfile{name: "周杰伦", albums: []sourceArtistAlbum{{id: "album"}}},
		total:   1012,
		page:    paged{loaded: true},
	}}
	tt := ui.NewTester(func(c *ui.Context) {
		a.pal = paletteFor(c.Theme())
		a.qqArtistPage(c)
	}, 1200, 800)
	tt.Frame()
	if tt.HasText("QQ音乐") {
		t.Fatal("source artist header still shows the platform name")
	}
	if !tt.HasText("1012 首歌曲 · 1 张专辑") {
		t.Fatal("source artist counts are missing")
	}
}

// Selecting an album opens its in-app page and preserves the artist route.
// Search album clicks previously rendered as plain text for external tracks.
func TestSearchSourceAlbumClick(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.route = route{page: pageSearch, query: "歌曲"}
	a.qqAlbums = map[string]*qqAlbumData{"album-mid": {album: &qqmusic.Album{Name: "专辑"}}}
	song := providerTrack("tx", sourcecatalog.Song{ID: "song", Name: "歌曲", Artists: []string{"歌手"}, Album: "搜索专辑测试", AlbumMID: "album-mid"})
	tt := ui.NewTester(func(c *ui.Context) {
		a.pal = paletteFor(c.Theme())
		if a.route.page == pageSearch {
			a.trackRows(c, []netease.Track{song}, true, func(*ui.Context) {})
		}
	}, 1200, 800)
	tt.Frame()
	if err := tt.Click("搜索专辑测试"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.route.page != pageQQAlbum || a.route.sourceID != "album-mid" {
		t.Fatalf("wrong album route: %+v", a.route)
	}
	a.back()
	if a.route.page != pageSearch {
		t.Fatal("Back did not restore search")
	}
}

// Platform-scoped search hides its redundant source badge, while merged
// search keeps the badge so the result's available catalogs remain visible.
func TestSearchSourceBadgeOnlyInMergedSearch(t *testing.T) {
	song := providerTrack("tx", sourcecatalog.Song{ID: "song", Name: "歌曲", Artists: []string{"歌手"}})
	for _, test := range []struct {
		name, platform string
		wantBadge      bool
	}{
		{name: "merged", wantBadge: true},
		{name: "platform", platform: "tx", wantBadge: false},
	} {
		t.Run(test.name, func(t *testing.T) {
			a := newTestApp()
			a.settings = defaultSettings()
			a.route = route{page: pageSearch, query: "歌曲", platform: test.platform}
			tt := ui.NewTester(func(c *ui.Context) {
				a.pal = paletteFor(c.Theme())
				a.trackRows(c, []netease.Track{song}, true, func(*ui.Context) {})
			}, 1200, 800)
			tt.Frame()
			_, got := tt.Find("tx")
			if got != test.wantBadge {
				t.Fatalf("source badge visible = %v, want %v", got, test.wantBadge)
			}
		})
	}
}

// A provider-scoped album click keeps that provider's identity instead of
// falling back to a QQ Music album search.
func TestSearchSourceAlbumKeepsProvider(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.route = route{page: pageSearch, query: "歌曲", platform: "kw"}
	a.qqAlbums = map[string]*qqAlbumData{"kw:album-id": {sourceAlbum: &sourceAlbum{name: "平台专辑"}}}
	song := providerTrack("kw", sourcecatalog.Song{ID: "song", Name: "歌曲", Artists: []string{"歌手"}, Album: "平台专辑", AlbumMID: "album-id"})
	tt := ui.NewTester(func(c *ui.Context) {
		a.pal = paletteFor(c.Theme())
		if a.route.page == pageSearch {
			a.trackRows(c, []netease.Track{song}, true, func(*ui.Context) {})
		}
	}, 1200, 800)
	tt.Frame()
	if err := tt.Click("平台专辑"); err != nil {
		t.Fatal(err)
	}
	if a.route.page != pageQQAlbum || a.route.platform != "kw" || a.route.sourceID != "album-id" {
		t.Fatalf("wrong provider album route: %+v", a.route)
	}
}

// An unknown-album placeholder is shown in all search modes and is not clickable.
func TestSearchUnknownAlbumPlaceholderIsNotClickable(t *testing.T) {
	for _, test := range []struct{ name, platform string }{{"aggregate", ""}, {"migu", "mg"}} {
		t.Run(test.name, func(t *testing.T) {
			a := newTestApp()
			a.settings = defaultSettings()
			a.route = route{page: pageSearch, query: "歌曲", platform: test.platform}
			song := providerTrack("mg", sourcecatalog.Song{ID: "song", Name: "歌曲", Artists: []string{"歌手"}})
			tt := ui.NewTester(func(c *ui.Context) {
				a.pal = paletteFor(c.Theme())
				a.trackRows(c, []netease.Track{song}, true, func(*ui.Context) {})
			}, 1200, 800)
			tt.Frame()
			cell, ok := tt.Find("未知专辑")
			if !ok {
				t.Fatal("missing-album placeholder is not shown")
			}
			tt.ClickAt(cell.X+cell.W/2, cell.Y+cell.H/2)
			tt.Frame()
			if a.route.page != pageSearch {
				t.Fatalf("placeholder opened a page: %+v", a.route)
			}
		})
	}
}

// Selecting an album opens its in-app page and preserves the artist route.
func TestQQArtistAlbumNavigation(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	r := route{page: pageQQArtist, sourceID: "singer", query: "歌手"}
	a.route = r
	a.qqArtists = map[string]*qqArtistData{"singer": {tab: 1, profileLoaded: true, page: paged{loaded: true}, profile: sourceArtistProfile{albums: []sourceArtistAlbum{{id: "album", name: "测试专辑"}}}}}
	a.qqAlbums = map[string]*qqAlbumData{"album": {album: &qqmusic.Album{Name: "测试专辑"}}}
	tt := ui.NewTester(func(c *ui.Context) {
		a.pal = paletteFor(c.Theme())
		if a.route.page == pageQQArtist {
			a.qqArtistPage(c)
		}
	}, 1200, 800)
	tt.Frame()
	if err := tt.Click("测试专辑"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.route.page != pageQQAlbum || a.route.sourceID != "album" {
		t.Fatalf("wrong route: %+v", a.route)
	}
	if len(a.history) == 0 || a.history[len(a.history)-1] != r {
		t.Fatal("artist route not preserved")
	}
	a.back()
	if a.route != r {
		t.Fatalf("Back did not restore artist: %+v", a.route)
	}
}

// A Kuwo search result opens the Kuwo-backed artist page with its platform
// identity instead of resolving the same name through QQ Music.
func TestKuwoArtistLinkUsesKuwoIdentity(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.route = route{page: pageSearch, query: "晴天"}
	song := providerTrack("kw", sourcecatalog.Song{ID: "228908", Name: "晴天", Artists: []string{"周杰伦"}, ArtistMIDs: []string{"336"}})
	tt := ui.NewTester(func(c *ui.Context) {
		a.pal = paletteFor(c.Theme())
		if a.route.page == pageSearch {
			a.trackRows(c, []netease.Track{song}, true, func(*ui.Context) {})
		}
	}, 1200, 800)
	tt.Frame()
	if err := tt.Click("周杰伦"); err != nil {
		t.Fatal(err)
	}
	if a.route.page != pageQQArtist || a.route.platform != "kw" || a.route.sourceID != "336" {
		t.Fatalf("wrong Kuwo artist route: %+v", a.route)
	}
}

// Kugou and Migu search results keep their own singer identities when their
// names open the shared in-app artist page.
func TestKugouAndMiguArtistLinksUseProviderIdentity(t *testing.T) {
	for _, platform := range []string{"kg", "mg"} {
		t.Run(platform, func(t *testing.T) {
			a := newTestApp()
			a.settings = defaultSettings()
			a.route = route{page: pageSearch, query: "晴天"}
			song := providerTrack(platform, sourcecatalog.Song{ID: platform + "-song", Name: "晴天", Artists: []string{"周杰伦"}, ArtistMIDs: []string{platform + "-artist"}})
			tt := ui.NewTester(func(c *ui.Context) {
				a.pal = paletteFor(c.Theme())
				if a.route.page == pageSearch {
					a.trackRows(c, []netease.Track{song}, true, func(*ui.Context) {})
				}
			}, 1200, 800)
			tt.Frame()
			if err := tt.Click("周杰伦"); err != nil {
				t.Fatal(err)
			}
			if a.route.page != pageQQArtist || a.route.platform != platform || a.route.sourceID != platform+"-artist" {
				t.Fatalf("wrong %s artist route: %+v", platform, a.route)
			}
		})
	}
}
