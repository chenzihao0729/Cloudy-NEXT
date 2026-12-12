package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// Only the separate 全部 control opens an introduction; clicking its text does not.
func TestIntroLineOnlyOpensFromAllControl(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	const summary = "这是歌手简介摘要"
	tt := ui.NewTester(func(c *ui.Context) {
		a.pal = paletteFor(c.Theme())
		a.introLine(c, "歌手的介绍", summary, 0)
	}, 900, 500)
	tt.Frame()
	text, ok := tt.Find(summary)
	if !ok {
		t.Fatal("introduction summary is missing")
	}
	tt.ClickAt(text.X+text.W/2, text.Y+text.H/2)
	tt.Frame()
	if a.more.intro.open {
		t.Fatal("clicking the summary opened the full introduction")
	}
	if err := tt.Click("查看全部"); err != nil {
		t.Fatal(err)
	}
	if !a.more.intro.open {
		t.Fatal("the 全部 control did not open the full introduction")
	}
}
