package satin

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kittors/satin-mygo/icons"
	"github.com/kittors/satin-mygo/motion"
	"github.com/kittors/satin-mygo/theme"
)

// Display 展示级大标题（28px 半粗，对齐 Web .sn-t-display）。
func Display[V ui.StringValue](text V) ui.Element {
	return ui.Text(text).Style(
		s.FontWeight(600),
		theme.Style(func(tok *theme.Tokens) s.Attr {
			return s.Of(s.FontSize(tok.Type.Display), s.TextColor(tok.TextPrimary))
		}),
	)
}

// H1 页面主标题（22px 半粗，对齐 Web .sn-t-title1 / .sn-page-hd h1）。
func H1[V ui.StringValue](text V) ui.Element {
	return ui.Text(text).Style(
		s.FontWeight(600),
		theme.Style(func(tok *theme.Tokens) s.Attr {
			return s.Of(s.FontSize(tok.Type.H1), s.TextColor(tok.TextPrimary))
		}),
	)
}

// H2 区块标题（17px 半粗，对齐 Web .sn-t-title2 / .sn-section h2）。
func H2[V ui.StringValue](text V) ui.Element {
	return ui.Text(text).Style(
		s.FontWeight(600),
		theme.Style(func(tok *theme.Tokens) s.Attr {
			return s.Of(s.FontSize(tok.Type.H2), s.TextColor(tok.TextPrimary))
		}),
	)
}

// H3 卡片/面板小标题（15px 半粗，对齐 Web .sn-t-title3 / .sn-panel-hd h3）。
func H3[V ui.StringValue](text V) ui.Element {
	return ui.Text(text).Style(
		s.FontWeight(600),
		theme.Style(func(tok *theme.Tokens) s.Attr {
			return s.Of(s.FontSize(tok.Type.H3), s.TextColor(tok.TextPrimary))
		}),
	)
}

// Body 正文（14px）。
func Body[V ui.StringValue](text V) ui.Element {
	return ui.Text(text).Style(
		theme.Style(func(tok *theme.Tokens) s.Attr {
			return s.Of(s.FontSize(tok.Type.Body), s.TextColor(tok.TextPrimary))
		}),
	)
}

// Secondary 次要说明文字（13px TextSecondary）。
func Secondary[V ui.StringValue](text V) ui.Element {
	return ui.Text(text).Style(
		theme.Style(func(tok *theme.Tokens) s.Attr {
			return s.Of(s.FontSize(tok.Type.Small), s.TextColor(tok.TextSecondary))
		}),
	)
}

// Caption 辅助文字/时间戳/表头（12px TextTertiary）。
func Caption[V ui.StringValue](text V) ui.Element {
	return ui.Text(text).Style(
		theme.Style(func(tok *theme.Tokens) s.Attr {
			return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextTertiary))
		}),
	)
}

// Micro 极小注释文字（11px TextTertiary）。
func Micro[V ui.StringValue](text V) ui.Element {
	return ui.Text(text).Style(
		theme.Style(func(tok *theme.Tokens) s.Attr {
			return s.Of(s.FontSize(tok.Type.Micro), s.TextColor(tok.TextTertiary))
		}),
	)
}

// Mono 等宽文本（数字表格、代码片段，自动启用等宽数字 tnum）。
func Mono[V ui.StringValue](text V) ui.Element {
	return ui.Text(text).Style(
		s.FontFeatures("tnum"),
		theme.Style(func(tok *theme.Tokens) s.Attr {
			return s.Of(s.Font(tok.Mono), s.FontSize(tok.Type.Small), s.TextColor(tok.TextPrimary))
		}),
	)
}

// Code 行内代码标识（单行不拆断，柔和底色 + 1px 描边）。
func Code[V ui.StringValue](text V) ui.Element {
	return ui.Box().Style(
		s.BorderWidth(1), s.Padding(1, 6), s.NoShrink(true),
		theme.Style(func(tok *theme.Tokens) s.Attr {
			return s.Of(s.Background(tok.FillSubtle), s.BorderColor(tok.LineSubtle), s.Radius(tok.Radii.XS))
		}),
	).Children(func() {
		ui.Text(text).Style(
			s.SingleLine(true),
			theme.Style(func(tok *theme.Tokens) s.Attr {
				return s.Of(s.Font(tok.Mono), s.FontSize(tok.Type.Caption), s.TextColor(tok.TextPrimary))
			}),
		)
	})
}

// Kbd 桌面快捷键键帽（单行、等宽数字、极细底线立体感）。
func Kbd[V ui.StringValue](keys V) ui.Element {
	return ui.Box().Style(
		s.BorderWidth(1), s.Padding(1, 5), s.NoShrink(true),
		theme.Style(func(tok *theme.Tokens) s.Attr {
			return s.Of(s.Background(tok.Sunken), s.BorderColor(tok.LineControl), s.Radius(tok.Radii.XS))
		}),
	).Children(func() {
		ui.Text(keys).Style(
			s.SingleLine(true),
			theme.Style(func(tok *theme.Tokens) s.Attr {
				return s.Of(s.Font(tok.Mono), s.FontSize(tok.Type.Micro), s.TextColor(tok.TextSecondary))
			}),
		)
	})
}

// Link 行内链接（仅用于句子中，平时一条极淡下划线，悬停变实；严禁浏览器默认亮蓝）。
// 独立文字操作（忘记密码、全部项目、顶栏导航）请改用 TextButton，不加下划线。
func Link(label string, onClick func()) ui.Element {
	hovered := ui.NewSignal(false)
	b := ui.ButtonBase().Style(
		s.Cursor(s.CursorPointer), s.Padding(1, 2),
		motion.HoverColors(),
		theme.Style(func(tok *theme.Tokens) s.Attr {
			return s.Of(
				s.Radius(tok.Radii.XS),
				s.TextColor(tok.TextPrimary),
				s.Pressed(s.TextColor(tok.TextSecondary)),
			)
		}),
	).OnHover(func(in bool) {
		hovered.Set(in)
	})
	if onClick != nil {
		b.OnClick(onClick)
	}
	b.Children(func() {
		ui.Column().Style(s.Gap(2)).Children(func() {
			ui.Text(label).Style(
				s.SingleLine(true),
				theme.Style(func(tok *theme.Tokens) s.Attr {
					return s.FontSize(tok.Type.Small)
				}),
			)
			ui.Box().Style(
				s.Height(1), s.Width(s.Fill),
				motion.HoverColors(),
				theme.Style(func(tok *theme.Tokens) s.Attr {
					if hovered.Get() {
						return s.Background(tok.TextPrimary)
					}
					return s.Background(tok.LineControl)
				}),
			)
		})
	})
	return b
}

// TextButtonOptions 纯文字按钮选项（对齐 Web .sn-textbtn）。
type TextButtonOptions struct {
	Icon    icons.Def // 可选前置小图标（如返回箭头 ChevronLeft）
	Quiet   bool      // 次要柔灰文字（400 字重，悬停变深）
	Danger  bool      // 危险红文字（悬停出现淡红底）
	OnClick func()
}

// TextButton 独立纯文字操作（忘记密码、全部项目、返回链接、顶栏导航）：无下划线，悬停出浅灰底，按下微缩。
func TextButton(label string, opts ...TextButtonOptions) ui.Element {
	var o TextButtonOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	weight := s.Weight(500)
	if o.Quiet {
		weight = 400
	}
	b := ui.ButtonBase().Style(
		s.Height(26), s.Padding(0, 6), s.Gap(4),
		s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
		motion.ButtonTransition(),
		motion.PressScaleState(theme.PressScaleText),
		theme.Style(func(tok *theme.Tokens) s.Attr {
			fg := tok.TextPrimary
			hoverFg := tok.TextPrimary
			hoverBg := tok.BtnGhostHover
			pressBg := tok.BtnGhostActive
			if o.Quiet {
				fg = tok.TextSecondary
			}
			if o.Danger {
				fg = tok.DangerText()
				hoverFg = fg
				hoverBg = tok.BtnDangerSoft
				pressBg = tok.BtnDangerSoftActive
			}
			return s.Of(
				s.Radius(theme.InnerRadius(tok.Radii.Button, 2)),
				s.Background(s.Transparent),
				s.TextColor(fg),
				s.Hover(s.Background(hoverBg), s.TextColor(hoverFg)),
				s.Pressed(s.Background(pressBg), s.TextColor(hoverFg)),
			)
		}),
	)
	if o.OnClick != nil {
		b.OnClick(o.OnClick)
	}
	b.Children(func() {
		if o.Icon != "" {
			icons.View(o.Icon, 14)
		}
		ui.Text(label).Style(
			s.FontWeight(weight), s.SingleLine(true),
			theme.Style(func(tok *theme.Tokens) s.Attr {
				return s.FontSize(tok.Type.Small)
			}),
		)
	})
	return b
}
