package satin

import (
	"github.com/egoist/mygo/ui"
	"github.com/kittors/satin-mygo/motion"
	"github.com/kittors/satin-mygo/theme"
)

// Display 展示级大标题（36px 半粗）。
func Display(c *ui.Context, s string) ui.Element {
	tok := theme.Of(c)
	return ui.Text(c, s).FontSize(tok.Type.Display).FontWeight(600).TextColor(tok.TextPrimary)
}

// H1 页面主标题（28px 半粗）。
func H1(c *ui.Context, s string) ui.Element {
	tok := theme.Of(c)
	return ui.Text(c, s).FontSize(tok.Type.H1).FontWeight(600).TextColor(tok.TextPrimary)
}

// H2 区块标题（20px 半粗）。
func H2(c *ui.Context, s string) ui.Element {
	tok := theme.Of(c)
	return ui.Text(c, s).FontSize(tok.Type.H2).FontWeight(600).TextColor(tok.TextPrimary)
}

// H3 卡片/面板小标题（16px 半粗）。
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

// Link 克制链接：严禁浏览器默认亮蓝下划线（去 AI 味 #36），使用中性墨色与悬停微强调。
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
		ui.Column(c).Gap(1).Children(func() {
			ui.Text(c, label).FontSize(tok.Type.Body).TextColor(fg).SingleLine()
			ui.Box(c).Height(1).FillWidth().Background(lineColor)
		})
	})
	if b.Clicked() && onClick != nil {
		onClick()
	}
	return b
}
