package satin

import (
	"github.com/egoist/mygo/ui"
	"github.com/kittors/satin-mygo/icons"
	"github.com/kittors/satin-mygo/motion"
	"github.com/kittors/satin-mygo/theme"
)

func toneColors(tok *theme.Tokens, tone Tone) (bg, fg, dot ui.Color) {
	switch tone {
	case ToneAccent:
		return tok.Accent.Alpha(0.10), tok.TextPrimary, tok.Accent
	case ToneSuccess:
		if tok.Dark {
			return tok.Success.Alpha(0.16), tok.SuccessText(), tok.Success
		}
		return tok.Success.Alpha(0.11), tok.SuccessText(), tok.Success
	case ToneWarning:
		if tok.Dark {
			return tok.Warning.Alpha(0.16), tok.Warning, tok.Warning
		}
		return tok.Warning.Alpha(0.12), tok.Warning, tok.Warning
	case ToneDanger:
		if tok.Dark {
			return tok.Danger.Alpha(0.18), tok.DangerText(), tok.Danger
		}
		return tok.BtnDangerSoft, tok.DangerText(), tok.Danger
	default:
		return tok.FillSubtle, tok.TextSecondary, tok.TextTertiary
	}
}

// Dot 语义状态圆点（常用于表格状态列、列表状态提示；绝不将"已暂停"标为危险红）。
func Dot(c *ui.Context, tone Tone, size ...float32) ui.Element {
	tok := theme.Of(c)
	sz := float32(7)
	if len(size) > 0 && size[0] > 0 {
		sz = size[0]
	}
	_, _, dot := toneColors(tok, tone)
	return ui.Box(c).Size(sz, sz).Radius(sz / 2).Background(dot).Shrink(0)
}

// BadgeOptions 徽标选项。
type BadgeOptions struct {
	Tone Tone
	Dot  bool
	Icon icons.Def
}

// Badge 状态徽标（单行不折行，等宽数字，颜色仅用于语义状态）。
func Badge(c *ui.Context, text string, opts ...BadgeOptions) ui.Element {
	tok := theme.Of(c)
	var o BadgeOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	bg, fg, dot := toneColors(tok, o.Tone)
	return ui.Row(c).
		AlignItems(ui.Center).
		Gap(5).
		Padding(3, 8).
		Radius(tok.Radii.Full).
		Background(bg).
		Shrink(0).
		Children(func() {
			if o.Dot {
				ui.Box(c).Size(6, 6).Radius(3).Background(dot).Shrink(0)
			} else if o.Icon != "" {
				icons.View(c, o.Icon, 12, fg)
			}
			ui.Text(c, text).FontSize(tok.Type.Caption).FontWeight(500).FontFeatures("tnum").TextColor(fg).SingleLine()
		})
}

// TagOptions 标签选项（可移除）。
type TagOptions struct {
	Tone      Tone
	Removable bool
	OnRemove  func()
}

// Tag 紧凑标签（4px 圆角，单行不折行，支持移除按钮）。
func Tag(c *ui.Context, text string, opts ...TagOptions) ui.Element {
	tok := theme.Of(c)
	var o TagOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	bg, fg, _ := toneColors(tok, o.Tone)
	return ui.Row(c).
		AlignItems(ui.Center).
		Gap(4).
		Padding(3, 8).
		Radius(tok.Radii.XS).
		Background(bg).
		Border(1, tok.LineSubtle).
		Shrink(0).
		Children(func() {
			ui.Text(c, text).FontSize(tok.Type.Caption).TextColor(fg).SingleLine()
			if o.Removable {
				rm := ui.ButtonBase(c).
					Label("移除 " + text).
					Size(16, 16).
					Radius(8).
					Center().
					Cursor(ui.CursorPointer).
					Transition(motion.HoverColors())
				if rm.Hovered() {
					rm.Background(tok.FillHover)
				}
				rm.Children(func() {
					icons.View(c, icons.X, 11, fg)
				})
				if rm.Clicked() && o.OnRemove != nil {
					o.OnRemove()
				}
			}
		})
}

// Chip 可切换的筛选芯片（选中切换墨色反白，单行不折行）。
func Chip(c *ui.Context, label string, selected *bool, icon ...icons.Def) ui.Element {
	tok := theme.Of(c)
	on := selected != nil && *selected
	b := ui.ButtonBase(c).
		Padding(5, 11).
		Gap(5).
		Radius(tok.Radii.Full).
		Cursor(ui.CursorPointer).
		Transition(motion.HoverColors())

	bg, fg, border := tok.BtnOutline, tok.TextPrimary, tok.BtnOutlineLine
	if on {
		bg, fg, border = tok.Accent, tok.TextOnAccent, ui.Transparent
		if b.Hovered() {
			bg = tok.BtnPrimaryHover
		}
	} else {
		if b.Hovered() {
			bg, border = tok.BtnOutlineHover, tok.BtnOutlineLineHover
		}
		if b.Pressed() {
			bg = tok.BtnOutlineActive
		}
	}
	scale := motion.PressScale(b, b.Pressed(), theme.PressScaleText)
	b.Background(bg).Scale(scale, scale)
	if border.A > 0 {
		b.Border(1, border)
	}
	b.Children(func() {
		if len(icon) > 0 && icon[0] != "" {
			icons.View(c, icon[0], 13, fg)
		}
		ui.Text(c, label).FontSize(tok.Type.Small).FontWeight(500).TextColor(fg).SingleLine()
	})
	if b.Clicked() && selected != nil {
		*selected = !*selected
	}
	return b
}
