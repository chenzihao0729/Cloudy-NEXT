package app

import (
	"context"
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
	"netease-music-mygo/internal/netease"
	"netease-music-mygo/internal/qqmusic"
	"netease-music-mygo/internal/sourcecatalog"
)

var qqAlbumDetail = qqmusic.AlbumDetail
var openSourceAlbum = (*app).openSourceAlbumForSong

type sourceAlbum struct {
	name, cover string
	artists     []string
	artistIDs   []string
}

func sourceAlbumKey(r route) string {
	if r.platform == "" || r.platform == "tx" {
		return r.sourceID
	}
	return r.platform + ":" + r.sourceID
}

func (a *app) trackAlbumLink(c *ui.Context, tr *netease.Track, color, hover ui.Color) {
	if tr.Album.ID > 0 {
		a.link(c, tr.Album.Name, color, hover, route{page: pageAlbum, id: tr.Album.ID})
		return
	}
	if tr.Source == nil || tr.Album.Name == "" {
		ui.Text(c, tr.Album.Name)
		return
	}
	for _, ref := range searchTrackSources(*tr) {
		if ref.AlbumMID != "" && (tr.Source == nil || ref.Platform == tr.Source.Platform) {
			a.link(c, tr.Album.Name, color, hover, route{page: pageQQAlbum, platform: ref.Platform, sourceID: ref.AlbumMID, query: tr.Album.Name})
			return
		}
	}
	song := *tr
	a.artistActionLink(c, tr.Album.Name, color, hover, func() { openSourceAlbum(a, song) })
}

func (a *app) openSourceAlbumForSong(song netease.Track) {
	for _, ref := range searchTrackSources(song) {
		if ref.AlbumMID != "" && (song.Source == nil || ref.Platform == song.Source.Platform) {
			a.openPage(route{page: pageQQAlbum, platform: ref.Platform, sourceID: ref.AlbumMID, query: song.Album.Name})
			return
		}
	}
	platform := "tx"
	if song.Source != nil && song.Source.Platform != "" {
		platform = song.Source.Platform
	}
	from := a.route
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		rows, err := sourcecatalog.Search(ctx, platform, song.Name+" "+song.ArtistNames(), 20)
		mid := ""
		if err == nil {
			for _, row := range rows {
				if row.AlbumMID != "" && sameSearchRecording(song, providerTrack(platform, row)) {
					mid = row.AlbumMID
					break
				}
			}
		}
		a.post(func() {
			if a.route != from {
				return
			}
			if mid == "" {
				a.toast = "未找到匹配的专辑详情"
				return
			}
			a.openPage(route{page: pageQQAlbum, platform: platform, sourceID: mid, query: song.Album.Name})
		})
	}()
}

type qqAlbumData struct {
	album       *qqmusic.Album
	sourceAlbum *sourceAlbum
	songs       []netease.Track
	loading     bool
	err         string
}

func qqAlbumCover(mid string) string {
	return "https://y.gtimg.cn/music/photo_new/T002R300x300M000" + mid + ".jpg"
}

func (a *app) loadQQAlbum(r route) {
	if a.qqAlbums == nil {
		a.qqAlbums = map[string]*qqAlbumData{}
	}
	key := sourceAlbumKey(r)
	d := a.qqAlbums[key]
	if d == nil {
		d = &qqAlbumData{}
		a.qqAlbums[key] = d
	}
	if d.album != nil || d.sourceAlbum != nil || d.loading {
		return
	}
	d.loading, d.err = true, ""
	if r.platform != "" && r.platform != "tx" {
		go a.loadProviderAlbum(r, key, d)
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		album, err := qqAlbumDetail(ctx, r.sourceID)
		a.post(func() {
			if a.qqAlbums[key] != d {
				return
			}
			d.loading = false
			if err != nil {
				d.err = "专辑加载失败"
				return
			}
			d.album = &album
			for _, song := range album.Songs {
				d.songs = append(d.songs, providerTrack("tx", sourcecatalog.Song{ID: song.MID, MID: song.MID, MediaMID: song.MediaMID, Name: song.Name, Artists: song.Artists, ArtistMIDs: song.ArtistMIDs, Album: song.Album, Duration: song.Duration, CoverURL: song.CoverURL}))
			}
		})
	}()
}

func (a *app) loadProviderAlbum(r route, key string, d *qqAlbumData) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	rows, err := sourcecatalog.Search(ctx, r.platform, r.query, 100)
	matched := make([]sourcecatalog.Song, 0, len(rows))
	for _, row := range rows {
		if row.AlbumMID == r.sourceID || row.AlbumMID == "" && sourcecatalog.Normalize(row.Album) == sourcecatalog.Normalize(r.query) {
			matched = append(matched, row)
		}
	}
	a.post(func() {
		if a.qqAlbums[key] != d {
			return
		}
		d.loading = false
		if err != nil || len(matched) == 0 {
			d.err = "专辑加载失败"
			return
		}
		first := matched[0]
		d.sourceAlbum = &sourceAlbum{name: first.Album, cover: first.CoverURL, artists: first.Artists, artistIDs: first.ArtistMIDs}
		if d.sourceAlbum.name == "" {
			d.sourceAlbum.name = r.query
		}
		for _, song := range matched {
			d.songs = append(d.songs, providerTrack(r.platform, song))
		}
	})
}

func (a *app) qqAlbumPage(c *ui.Context) {
	r := a.route
	d := a.qqAlbums[sourceAlbumKey(r)]
	if d == nil {
		return
	}
	if d.album == nil && d.sourceAlbum == nil {
		if !d.loading {
			a.centered(c, d.err, func() { a.loadQQAlbum(r) })
			return
		}
		s := a.pageShimmer(c)
		a.trackSkeleton(c, s, false, func(c *ui.Context) { a.playlistHeaderSkeleton(c, s) })
		return
	}
	name, cover, date, description := "", "", "", ""
	var artists, artistIDs []string
	if d.album != nil {
		name, cover, date, description = d.album.Name, qqAlbumCover(r.sourceID), d.album.Date, d.album.Description
		artists, artistIDs = d.album.Artists, d.album.ArtistMIDs
	} else {
		name, cover = d.sourceAlbum.name, d.sourceAlbum.cover
		artists, artistIDs = d.sourceAlbum.artists, d.sourceAlbum.artistIDs
	}
	a.toolRows(c, d.songs, false, func(c *ui.Context) {
		p := a.pal
		ui.Row(c).Gap(28).AlignItems(ui.End).Padding(0, 0, 26, 0).Children(func() {
			a.headCover(c, cover)
			ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(8).Children(func() {
				ui.Text(c, "专辑").FontSize(12).FontWeight(600).TextColor(p.accent)
				ui.Text(c, name).FontSize(30).FontWeight(800).LetterSpacing(-0.6).MaxLines(2).LineHeight(1.2)
				ui.RichText(c).FontSize(13).TextColor(p.muted).Children(func() {
					for i, name := range artists {
						if i > 0 {
							ui.Text(c, ", ")
						}
						if i < len(artistIDs) && artistIDs[i] != "" {
							a.link(c.Key(i), name, p.muted, p.text, route{page: pageQQArtist, platform: r.platform, sourceID: artistIDs[i], query: name})
						} else {
							ui.Text(c, name)
						}
					}
					if date != "" {
						ui.Text(c, " · "+date)
					}
					ui.Text(c, fmt.Sprintf(" · %d 首", len(d.songs)))
				})
				if description != "" {
					a.introLine(c, "专辑介绍", description, 0)
				}
				ui.Row(c).Gap(10).Margin(10, 0, 0, 0).Children(func() {
					if pillButton(c.Key("play"), iconPlay, "播放", p.accent, p.onAccent).Clicked() {
						a.playList(d.songs, false)
					}
				})
			})
		})
	})
}
