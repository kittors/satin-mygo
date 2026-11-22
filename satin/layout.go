// Package satin 提供 Satin 原生桌面组件体系（基于 MyGo ui 无外观 Base 与单源设计令牌）。
package satin

import (
	"github.com/egoist/mygo/ui"
	"github.com/kittors/satin-mygo/theme"
)

// Tone 语义色分级（颜色只表达状态，不用于无意义装饰）。
type Tone uint8

const (
	ToneNeutral Tone = iota
	ToneAccent
	ToneSuccess
	ToneWarning
	ToneDanger
)

// Size 控件尺寸档位。
type Size uint8

const (
	SizeMD Size = iota
	SizeSM
	SizeLG
)

// Page 构建顶层页面画布容器（应用主题底色与标准页面边距）。
func Page(c *ui.Context, fn func()) ui.Element {
	tok := theme.Of(c)
	return ui.Column(c).Fill().Background(tok.Canvas).Padding(tok.Space.PadPage).Gap(tok.Space.GapSection).Children(fn)
}

// Stack 按语义间距堆叠纵向子块（默认 GapStack）。
func Stack(c *ui.Context, gap float32, fn func()) ui.Element {
	if gap <= 0 {
		gap = theme.Of(c).Space.GapStack
	}
	return ui.Column(c).Gap(gap).Children(fn)
}

// Inline 按行内间距横向排布并垂直居中（默认 GapInline）。
func Inline(c *ui.Context, gap float32, fn func()) ui.Element {
	if gap <= 0 {
		gap = theme.Of(c).Space.GapInline
	}
	return ui.Row(c).AlignItems(ui.Center).Gap(gap).Children(fn)
}

// Divider 绘制 1px 发丝分隔线（自动识别父容器方向）。
func Divider(c *ui.Context) ui.Element {
	tok := theme.Of(c)
	return ui.Divider(c).Background(tok.LineSubtle)
}

// CardOptions 卡片配置（靠清晰 1px 描边分隔层次，不堆厚重阴影，不嵌套卡片套卡片）。
type CardOptions struct {
	Title    string // 可选卡片标题
	Subtitle string // 可选简短说明
	Action   func() // 可选右上角操作区
	Padding  float32
	Sunken   bool // true 使用凹槽底色（轨道/代码/辅助区）
}

// Card 构建 Satin 标准卡片容器。
func Card(c *ui.Context, opts CardOptions, body func()) ui.Element {
	tok := theme.Of(c)
	pad := opts.Padding
	if pad <= 0 {
		pad = tok.Space.PadCard
	}
	bg := tok.Raised
	if opts.Sunken {
		bg = tok.Sunken
	}
	el := ui.Column(c).
		Background(bg).
		Radius(tok.Radii.LG).
		Border(1, tok.CardLine).
		Padding(pad).
		Gap(tok.Space.GapStack)

	el.Children(func() {
		if opts.Title != "" || opts.Subtitle != "" || opts.Action != nil {
			ui.Row(c).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(tok.Space.GapInline).Children(func() {
				ui.Column(c).Gap(theme.Sp2).Grow(1).Shrink(1).Children(func() {
					if opts.Title != "" {
						H3(c, opts.Title)
					}
					if opts.Subtitle != "" {
						Caption(c, opts.Subtitle)
					}
				})
				if opts.Action != nil {
					ui.Row(c).AlignItems(ui.Center).Gap(tok.Space.GapInline).Shrink(0).Children(opts.Action)
				}
			})
		}
		if body != nil {
			body()
		}
	})
	return el
}

// Panel 构建较大的内容面板（内边距 PadPanel，16px 圆角）。
func Panel(c *ui.Context, fn func()) ui.Element {
	tok := theme.Of(c)
	return ui.Column(c).
		Background(tok.Raised).
		Radius(tok.Radii.XL).
		Border(1, tok.CardLine).
		Padding(tok.Space.PadPanel).
		Gap(tok.Space.GapGroup).
		Children(fn)
}

// SmartCols 计算消除“3+1 孤儿行”的最佳列数（如 4 项在 3 列上限下自动排 2×2，与 Web 端 #44 一致）。
func SmartCols(itemCount, maxCols int) int {
	if itemCount <= 1 || maxCols <= 1 {
		return 1
	}
	cols := min(itemCount, maxCols)
	if cols >= 3 && itemCount%cols == 1 {
		if cols-1 >= 2 {
			cols--
		}
	}
	return cols
}

// Grid 构建响应式等宽网格（自动避开 3+1 孤儿行）。
func Grid(c *ui.Context, cols int, gap float32, fn func()) ui.Element {
	if cols <= 0 {
		cols = 2
	}
	if gap <= 0 {
		gap = theme.Of(c).Space.GapGroup
	}
	return ui.Grid(c).Columns(cols).Gap(gap).Children(fn)
}
