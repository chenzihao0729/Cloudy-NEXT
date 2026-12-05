package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"netease-music-mygo/internal/netease"
)

// Hovering a song row grows its cover without moving the song title.
func TestTrackCoverHoverKeepsTitlePosition(t *testing.T) {
	a := editTestApp()
	a.settings.Motion = "off"
	a.playlists[10].Tracks = []netease.Track{{
		ID: 77, Name: "固定位置的歌名", Duration: 200000,
		Artists: []netease.Artist{{Name: "测试歌手"}},
		Album:   netease.Album{PicURL: "https://example.invalid/cover.jpg"},
	}}
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Advance(time.Second)
	tt.Frame()
	before, ok := tt.Find("歌曲标题：固定位置的歌名")
	if !ok {
		t.Fatalf("title missing: %q", tt.Texts())
	}
	if _, ok := tt.Find("下载"); ok {
		t.Fatal("row actions are visible before the pointer enters the song")
	}
	artistBefore, ok := tt.Find("测试歌手")
	if !ok {
		t.Fatalf("artist missing: %q", tt.Texts())
	}
	row, ok := tt.Find("固定位置的歌名")
	if !ok {
		t.Fatal("song row missing")
	}
	tt.Move(row.X+row.W/2, row.Y+row.H/2)
	tt.Advance(100 * time.Millisecond)
	tt.Frame()
	after, ok := tt.Find("歌曲标题：固定位置的歌名")
	if !ok {
		t.Fatal("title disappeared on hover")
	}
	if _, ok := tt.Find("下载"); !ok {
		t.Fatalf("the pointer did not hover the song row: %q", tt.Texts())
	}
	artistAfter, ok := tt.Find("测试歌手")
	if !ok {
		t.Fatal("artist disappeared on hover")
	}
	if d := after.Y - before.Y; d < -0.5 || d > 0.5 {
		t.Fatalf("title moved vertically on hover by %.2f px (before %.2f, after %.2f)", d, before.Y, after.Y)
	}
	if d := artistAfter.Y - artistBefore.Y; d < -0.5 || d > 0.5 {
		t.Fatalf("artist moved vertically on hover by %.2f px (before %.2f, after %.2f)", d, artistBefore.Y, artistAfter.Y)
	}
	if gap := artistBefore.Y - before.Y; gap < 15 || gap > 25 {
		t.Fatalf("text column is not in its natural two-line layout: title %.2f, artist %.2f, gap %.2f", before.Y, artistBefore.Y, gap)
	}
	contentBottom := artistBefore.Y + artistBefore.H
	rowCenter := row.Y + row.H/2
	contentCenter := (before.Y + contentBottom) / 2
	if d := contentCenter - rowCenter; d < -1 || d > 1 {
		t.Fatalf("text column is not centered in its row: center %.2f, row center %.2f", contentCenter, rowCenter)
	}
}
