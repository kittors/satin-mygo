package table

import (
	"github.com/egoist/mygo/ui"
	"github.com/kittors/satin-mygo/icons"
	"github.com/kittors/satin-mygo/satin"
	"github.com/kittors/satin-mygo/theme"
)

// VListOptions 虚拟列表配置（支持百万级条目 60fps 滚动，仅构建视口内行）。
type VListOptions struct {
	Height     float32
	EmptyTitle string
	EmptyDesc  string
	Bordered   bool
}

// VList 高性能虚拟滚动列表（基于 MyGo ui.List，float64 锚点偏移，支持动态行高与流式增删不跳动）。
func VList(c *ui.Context, st *ui.ListState, count int, opts VListOptions, renderRow func(index int)) ui.Element {
	tok := theme.Of(c)
	h := opts.Height
	if h <= 0 {
		h = 320
	}
	wrap := ui.Box(c).FillWidth().Height(h).Clip()
	if opts.Bordered {
		wrap = wrap.Radius(tok.Radii.LG).Background(tok.Raised).Border(1, tok.CardLine)
	}
	wrap.Children(func() {
		if count <= 0 {
			title := opts.EmptyTitle
			if title == "" {
				title = "暂无内容"
			}
			ui.Box(c).Fill().Center().Children(func() {
				satin.Empty(c, satin.EmptyOptions{Icon: icons.Inbox, Title: title, Description: opts.EmptyDesc})
			})
			return
		}
		ui.List(c, st, count, renderRow).Fill()
	})
	return wrap
}
