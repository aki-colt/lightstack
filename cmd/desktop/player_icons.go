package main

import (
	"github.com/aki-colt/lightstack/cmd/desktop/internal/skin"
	"github.com/aki-colt/lightstack/internal/addons"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func playerInk() func() s.Color       { return skin.PlayerText(barText, false) }
func playerHighlight() func() s.Color { return skin.PlayerText(barAccent, true) }

var (
	barText    = s.RGB(234, 242, 242)
	barAccent  = s.RGB(102, 218, 206)
	barColor   = s.RGB(18, 30, 36)
	playIcon   = playerGlyph("M6 3L21 12L6 21Z")
	pauseIcon  = playerGlyph("M5 4H10V20H5ZM14 4H19V20H14Z")
	soundIcon  = playerGlyph("M2 9H6L12 4V20L6 15H2ZM15 8Q20 12 15 16V13Q16 12 15 11ZM17 4Q28 12 17 20V17Q24 12 17 7Z")
	muteIcon   = playerGlyph("M2 9H6L12 4V20L6 15H2ZM14 9L15.5 7.5L18.5 10.5L21.5 7.5L23 9L20 12L23 15L21.5 16.5L18.5 13.5L15.5 16.5L14 15L17 12Z")
	expandIcon = playerGlyph("M2 9V3H9V5H4V9ZM15 3H22V9H20V5H15ZM22 15V21H15V19H20V15ZM9 21H2V15H4V19H9Z")
	shrinkIcon = playerGlyph("M2 9H9V3H7V7H2ZM15 3V9H22V7H17V3ZM22 15H15V21H17V17H22ZM9 21V15H2V17H7V21Z")
)

func playerGlyph(d string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg width="24" height="24" viewBox="0 0 24 24"><path d="` + d + `"/></svg>`))
}

func (b *transportBar) icon(label, keys string, mark *ui.SVG, action func()) {
	styled(ui.Box().Focusable().Label(label).Tooltip(label+"  "+keys).Style(s.Padding(9), s.Radius(3), s.Hover(s.Background(wash))), "transport", "").OnClick(func() { b.focus.Focus(); action() }).Children(func() {
		skin.Icon("transport", transportSlots[mark], 20, func() { ui.Icon(mark).Style(s.Width(20), s.Height(20), s.TextColor(playerInk())) })
	})
}

// Defer only picture clicks so a double click never toggles twice or saves
// an intermediate pause. Keyboard and toolbar actions remain immediate.
func (b *transportBar) picture(el ui.Element) {
	ctx := ui.Current()
	var pending func()
	cancel := func() {
		if pending != nil {
			pending()
			pending = nil
		}
	}
	ui.OnCleanup(cancel)
	el.OnClick(func() {
		b.focus.Focus()
		if pending != nil {
			cancel()
			b.fullscreen()
			return
		}
		pending = ctx.After(240*time.Millisecond, func() { pending = nil; b.toggle() })
	})
}

var transportSlots = map[*ui.SVG]addons.Slot{playIcon: "player.play", pauseIcon: "player.pause", soundIcon: "player.sound", muteIcon: "player.mute", expandIcon: "player.expand", shrinkIcon: "player.shrink"}
