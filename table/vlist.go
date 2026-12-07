package table

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kittors/satin-mygo/icons"
	"github.com/kittors/satin-mygo/satin"
	"github.com/kittors/satin-mygo/theme"
)

// VListOptions 虚拟列表配置（支持百万级条目 60fps 滚动，仅构建视口内行）。
type VListOptions struct {
	Height     float32
	RowHeight  float32
	EmptyTitle string
	EmptyDesc  string
	Bordered   bool
}

// VList 高性能虚拟滚动列表（基于 MyGo 1.0 ui.List，支持静态切片或响应式信号/备忘录）。
func VList[T any, K comparable, V ui.ListValue[T]](items V, key func(T) K, opts VListOptions, renderRow func(item T, r ui.ListRow)) ui.Element {
	h := opts.Height
	if h <= 0 {
		h = 320
	}
	attrs := []s.Attr{s.Width(s.Fill), s.Height(h), s.Overflow(s.Clip)}
	if opts.Bordered {
		attrs = append(attrs, s.BorderWidth(1), theme.Style(func(tok *theme.Tokens) s.Attr {
			return s.Of(s.Radius(tok.Radii.LG), s.Background(tok.Raised), s.BorderColor(tok.CardLine))
		}))
	}
	wrap := ui.Box().Style(attrs...)
	wrap.Children(func() {
		ui.Show(func() bool { return len(readList[T](items)) == 0 }, func() {
			title := opts.EmptyTitle
			if title == "" {
				title = "暂无内容"
			}
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				satin.Empty(satin.EmptyOptions{Icon: icons.Inbox, Title: title, Description: opts.EmptyDesc})
			})
		}, func() {
			list := ui.List(items, key, renderRow)
			if opts.RowHeight > 0 {
				list.RowHeight(opts.RowHeight)
			}
			list.Style(s.Width(s.Fill), s.Height(s.Fill))
		})
	})
	return wrap
}
