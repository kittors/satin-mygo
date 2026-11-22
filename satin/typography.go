package satin

import (
	"github.com/egoist/mygo/ui"
	"github.com/kittors/satin-mygo/icons"
	"github.com/kittors/satin-mygo/motion"
	"github.com/kittors/satin-mygo/theme"
)

// Display 展示级大标题（28px 半粗，对齐 Web .sn-t-display）。
func Display(c *ui.Context, s string) ui.Element {
	tok := theme.Of(c)
	return ui.Text(c, s).FontSize(tok.Type.Display).FontWeight(600).TextColor(tok.TextPrimary)
}

// H1 页面主标题（22px 半粗，对齐 Web .sn-t-title1 / .sn-page-hd h1）。
func H1(c *ui.Context, s string) ui.Element {
	tok := theme.Of(c)
	return ui.Text(c, s).FontSize(tok.Type.H1).FontWeight(600).TextColor(tok.TextPrimary)
}

// H2 区块标题（17px 半粗，对齐 Web .sn-t-title2 / .sn-section h2）。
func H2(c *ui.Context, s string) ui.Element {
	tok := theme.Of(c)
	return ui.Text(c, s).FontSize(tok.Type.H2).FontWeight(600).TextColor(tok.TextPrimary)
}

// H3 卡片/面板小标题（15px 半粗，对齐 Web .sn-t-title3 / .sn-panel-hd h3）。
func H3(c *ui.Context, s string) ui.Element {
	tok := theme.Of(c)
	return ui.Text(c, s).FontSize(tok.Type.H3).FontWeight(600).TextColor(tok.TextPrimary)
}

// Body 正文（14px）。
func Body(c *ui.Context, s string) ui.Element {
	tok := theme.Of(c)
	return ui.Text(c, s).FontSize(tok.Type.Body).TextColor(tok.TextPrimary)
}

// Secondary 次要说明文字（13px TextSecondary）。
func Secondary(c *ui.Context, s string) ui.Element {
	tok := theme.Of(c)
	return ui.Text(c, s).FontSize(tok.Type.Small).TextColor(tok.TextSecondary)
}

// Caption 辅助文字/时间戳/表头（12px TextTertiary）。
func Caption(c *ui.Context, s string) ui.Element {
	tok := theme.Of(c)
	return ui.Text(c, s).FontSize(tok.Type.Caption).TextColor(tok.TextTertiary)
}

// Micro 极小注释文字（11px TextTertiary）。
func Micro(c *ui.Context, s string) ui.Element {
	tok := theme.Of(c)
	return ui.Text(c, s).FontSize(tok.Type.Micro).TextColor(tok.TextTertiary)
}

// Mono 等宽文本（数字表格、代码片段，自动启用等宽数字 tnum）。
func Mono(c *ui.Context, s string) ui.Element {
	tok := theme.Of(c)
	return ui.Text(c, s).Font(tok.Mono).FontSize(tok.Type.Small).FontFeatures("tnum").TextColor(tok.TextPrimary)
}

// Code 行内代码标识（单行不拆断，柔和底色 + 1px 描边）。
func Code(c *ui.Context, s string) ui.Element {
	tok := theme.Of(c)
	return ui.Box(c).
		Background(tok.FillSubtle).
		Border(1, tok.LineSubtle).
		Radius(tok.Radii.XS).
		Padding(1, 6).
		Shrink(0).
		Children(func() {
			ui.Text(c, s).Font(tok.Mono).FontSize(tok.Type.Caption).TextColor(tok.TextPrimary).SingleLine()
		})
}

// Kbd 桌面快捷键键帽（单行、等宽数字、极细底线立体感）。
func Kbd(c *ui.Context, keys string) ui.Element {
	tok := theme.Of(c)
	return ui.Box(c).
		Background(tok.Sunken).
		Border(1, tok.LineControl).
		Radius(tok.Radii.XS).
		Padding(1, 5).
		Shrink(0).
		Children(func() {
			ui.Text(c, keys).Font(tok.Mono).FontSize(tok.Type.Micro).TextColor(tok.TextSecondary).SingleLine()
		})
}

// Link 行内链接（仅用于句子中，平时一条极淡下划线，悬停变实；严禁浏览器默认亮蓝）。
// 独立文字操作（忘记密码、全部项目、顶栏导航）请改用 TextButton，不加下划线。
func Link(c *ui.Context, label string, onClick func()) ui.Element {
	tok := theme.Of(c)
	b := ui.ButtonBase(c).
		Cursor(ui.CursorPointer).
		Padding(1, 2).
		Radius(tok.Radii.XS).
		Transition(motion.HoverColors())

	fg := tok.TextPrimary
	lineColor := tok.LineControl
	if b.Hovered() {
		lineColor = tok.TextPrimary
	}
	if b.Pressed() {
		fg = tok.TextSecondary
	}
	b.Children(func() {
		ui.Column(c).Gap(2).Children(func() {
			ui.Text(c, label).FontSize(tok.Type.Small).TextColor(fg).SingleLine()
			ui.Box(c).Height(1).FillWidth().Background(lineColor)
		})
	})
	if b.Clicked() && onClick != nil {
		onClick()
	}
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
func TextButton(c *ui.Context, label string, opts ...TextButtonOptions) ui.Element {
	tok := theme.Of(c)
	var o TextButtonOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	b := ui.ButtonBase(c).
		Height(26).
		Padding(0, 6).
		Gap(4).
		AlignItems(ui.Center).
		Justify(ui.Center).
		Radius(theme.InnerRadius(tok.Radii.Button, 2)).
		Cursor(ui.CursorPointer).
		Transition(motion.HoverColors())

	bg := ui.Transparent
	fg := tok.TextPrimary
	weight := 500
	if o.Quiet {
		fg = tok.TextSecondary
		weight = 400
	}
	if o.Danger {
		fg = tok.DangerText()
	}
	if b.Pressed() {
		bg = tok.BtnGhostActive
		if o.Danger {
			bg = tok.BtnDangerSoftActive
		}
		if o.Quiet {
			fg = tok.TextPrimary
		}
	} else if b.Hovered() {
		bg = tok.BtnGhostHover
		if o.Danger {
			bg = tok.BtnDangerSoft
		}
		if o.Quiet {
			fg = tok.TextPrimary
		}
	}
	scale := motion.PressScale(b, b.Pressed(), theme.PressScaleText)
	b.Background(bg).Scale(scale, scale).Children(func() {
		if o.Icon != "" {
			icons.View(c, o.Icon, 14, fg)
		}
		ui.Text(c, label).FontSize(tok.Type.Small).FontWeight(weight).TextColor(fg).SingleLine()
	})
	if b.Clicked() && o.OnClick != nil {
		o.OnClick()
	}
	return b
}
