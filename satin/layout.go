// Package satin 提供 Satin 原生桌面组件体系（基于 MyGo 1.0 Retained Mode + Signals + style 类型化属性）。
package satin

import (
	s "github.com/egoist/mygo/style"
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

// IntValue 表示静态 int 或响应式整型来源（func() int / *ui.Signal[int] / *ui.Memo[int]）。
type IntValue interface {
	~int | func() int | *ui.Signal[int] | *ui.Memo[int]
}

func readInt[V IntValue](v V) int {
	switch x := any(v).(type) {
	case func() int:
		if x == nil {
			return 0
		}
		return x()
	case *ui.Signal[int]:
		if x == nil {
			return 0
		}
		return x.Get()
	case *ui.Memo[int]:
		if x == nil {
			return 0
		}
		return x.Get()
	default:
		switch n := any(v).(type) {
		case int:
			return n
		}
		return 0
	}
}

func isDynamicFloat[V ui.FloatValue](v V) bool {
	switch any(v).(type) {
	case func() float64, *ui.Signal[float64], *ui.Memo[float64], *ui.Async[float64]:
		return true
	default:
		return false
	}
}

func readFloat[V ui.FloatValue](v V) float64 {
	switch x := any(v).(type) {
	case func() float64:
		if x == nil {
			return 0
		}
		return x()
	case *ui.Signal[float64]:
		if x == nil {
			return 0
		}
		return x.Get()
	case *ui.Memo[float64]:
		if x == nil {
			return 0
		}
		return x.Get()
	case *ui.Async[float64]:
		if x == nil {
			return 0
		}
		return x.Get()
	case float32:
		return float64(x)
	case float64:
		return x
	case int:
		return float64(x)
	default:
		return 0
	}
}

func boolF(b bool) float32 {
	if b {
		return 1
	}
	return 0
}

// Page 构建顶层页面画布容器（应用主题底色与标准页面边距，响应深浅主题与密度切换）。
func Page(fn func()) ui.Element {
	return ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		theme.Style(func(tok *theme.Tokens) s.Attr {
			return s.Of(
				s.Background(tok.Canvas),
				s.Padding(tok.Space.PadPage),
				s.Gap(tok.Space.GapSection),
			)
		}),
	).Children(fn)
}

// Stack 按语义间距堆叠纵向子块（gap<=0 时自动跟随主题 GapStack）。
func Stack(gap float32, fn func()) ui.Element {
	if gap > 0 {
		return ui.Column().Style(s.Gap(gap)).Children(fn)
	}
	return ui.Column().Style(theme.Style(func(tok *theme.Tokens) s.Attr {
		return s.Gap(tok.Space.GapStack)
	})).Children(fn)
}

// Inline 按行内间距横向排布并垂直居中（gap<=0 时自动跟随主题 GapInline）。
func Inline(gap float32, fn func()) ui.Element {
	if gap > 0 {
		return ui.Row().Style(s.Align(s.Center), s.Gap(gap)).Children(fn)
	}
	return ui.Row().Style(
		s.Align(s.Center),
		theme.Style(func(tok *theme.Tokens) s.Attr { return s.Gap(tok.Space.GapInline) }),
	).Children(fn)
}

// Divider 绘制 1px 发丝分隔线（自动识别父容器方向与当前主题）。
func Divider() ui.Element {
	return ui.Divider().Style(theme.Style(func(tok *theme.Tokens) s.Attr {
		return s.Background(tok.LineSubtle)
	}))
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
func Card(opts CardOptions, body func()) ui.Element {
	el := ui.Column().Style(
		s.BorderWidth(1),
		theme.Style(func(tok *theme.Tokens) s.Attr {
			pad := opts.Padding
			if pad <= 0 {
				pad = tok.Space.PadCard
			}
			bg := tok.Raised
			if opts.Sunken {
				bg = tok.Sunken
			}
			return s.Of(
				s.Background(bg),
				s.Radius(tok.Radii.LG),
				s.BorderColor(tok.CardLine),
				s.Padding(pad),
				s.Gap(tok.Space.GapStack),
			)
		}),
	)

	el.Children(func() {
		if opts.Title != "" || opts.Subtitle != "" || opts.Action != nil {
			ui.Row().Style(
				s.Align(s.Center), s.Justify(s.SpaceBetween),
				theme.Style(func(tok *theme.Tokens) s.Attr { return s.Gap(tok.Space.GapInline) }),
			).Children(func() {
				ui.Column().Style(s.Gap(theme.Sp2), s.Grow(1), s.Shrink(1)).Children(func() {
					if opts.Title != "" {
						H3(opts.Title)
					}
					if opts.Subtitle != "" {
						Caption(opts.Subtitle)
					}
				})
				if opts.Action != nil {
					ui.Row().Style(
						s.Align(s.Center), s.NoShrink(true),
						theme.Style(func(tok *theme.Tokens) s.Attr { return s.Gap(tok.Space.GapInline) }),
					).Children(opts.Action)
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
func Panel(fn func()) ui.Element {
	return ui.Column().Style(
		s.BorderWidth(1),
		theme.Style(func(tok *theme.Tokens) s.Attr {
			return s.Of(
				s.Background(tok.Raised),
				s.Radius(tok.Radii.XL),
				s.BorderColor(tok.CardLine),
				s.Padding(tok.Space.PadPanel),
				s.Gap(tok.Space.GapGroup),
			)
		}),
	).Children(fn)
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
func Grid(cols int, gap float32, fn func()) ui.Element {
	if cols <= 0 {
		cols = 2
	}
	if gap > 0 {
		return ui.Box().Style(s.Columns(s.Repeat(cols, s.Fr(1))), s.Gap(gap)).Children(fn)
	}
	return ui.Box().Style(
		s.Columns(s.Repeat(cols, s.Fr(1))),
		theme.Style(func(tok *theme.Tokens) s.Attr { return s.Gap(tok.Space.GapGroup) }),
	).Children(fn)
}
