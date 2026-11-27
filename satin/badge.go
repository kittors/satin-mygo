package satin

import (
	"time"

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

// BadgeOptions 徽标选项（对齐 Web .sn-tag：默认中性淡灰底 + 6px 语义彩点，克制不花哨）。
type BadgeOptions struct {
	Tone   Tone
	Dot    bool
	Tinted bool // 默认 false 使用 Satin 中性淡灰底；设为 true 时启用柔和语义色底
	Icon   icons.Def
}

// Badge 状态徽标（对齐 Web data.css .sn-tag：高度 24px、胶囊圆角、单行不折行、默认中性底 + 6px 语义色点）。
func Badge(c *ui.Context, text string, opts ...BadgeOptions) ui.Element {
	tok := theme.Of(c)
	var o BadgeOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	bg, fg, dot := tok.FillSubtle, tok.TextSecondary, tok.TextTertiary
	if o.Tinted {
		bg, fg, dot = toneColors(tok, o.Tone)
	} else {
		_, _, dot = toneColors(tok, o.Tone)
		if !o.Dot && o.Tone != ToneNeutral {
			bg, fg, dot = toneColors(tok, o.Tone)
		}
	}
	return ui.Row(c).
		AlignItems(ui.Center).
		Height(24).
		Gap(6).
		Padding(0, 8).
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

// Tag 紧凑标签（对齐 Web .sn-chip.sn-tag：24px 高、胶囊圆角、中性柔和底，单行不折行，移除钮带按下 0.92 缩放）。
func Tag(c *ui.Context, text string, opts ...TagOptions) ui.Element {
	tok := theme.Of(c)
	var o TagOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	bg, fg := tok.FillSubtle, tok.TextSecondary
	if o.Tone != ToneNeutral {
		bg, fg, _ = toneColors(tok, o.Tone)
	}
	padR := float32(8)
	if o.Removable {
		padR = 4
	}
	return ui.Row(c).
		AlignItems(ui.Center).
		Height(24).
		Gap(4).
		Padding(0, padR, 0, 10).
		Radius(tok.Radii.Full).
		Background(bg).
		Shrink(0).
		Children(func() {
			ui.Text(c, text).FontSize(tok.Type.Caption).FontWeight(500).TextColor(fg).SingleLine()
			if o.Removable {
				rm := ui.ButtonBase(c).
					Label("移除 " + text).
					Size(16, 16).
					Radius(8).
					Center().
					Cursor(ui.CursorPointer).
					Transition(motion.HoverColors())
				rmFg := tok.TextTertiary
				if rm.Hovered() {
					rm = rm.Background(tok.BtnGhostActive)
					rmFg = tok.TextPrimary
				}
				sc := motion.PressScale(rm, rm.Pressed(), theme.PressScaleIcon)
				rm = rm.Scale(sc, sc)
				rm.Children(func() {
					icons.View(c, icons.X, 10, rmFg)
				})
				if rm.Clicked() && o.OnRemove != nil {
					o.OnRemove()
				}
			}
		})
}

// Chip 可切换的筛选芯片（对齐 Web buttons.css .sn-chip：28px 高胶囊，选中平滑展开对勾并切为柔和深灰底 FillActive）。
func Chip(c *ui.Context, label string, selected *bool, icon ...icons.Def) ui.Element {
	tok := theme.Of(c)
	on := selected != nil && *selected
	b := ui.ButtonBase(c).
		Height(28).
		Padding(0, 12).
		AlignItems(ui.Center).
		Radius(tok.Radii.Full).
		Shrink(0).
		Cursor(ui.CursorPointer).
		Transition(motion.HoverColors())

	bg, fg, border := ui.Transparent, tok.TextSecondary, tok.BtnOutlineLine
	if on {
		bg, fg, border = tok.BtnSoftActive, tok.TextPrimary, ui.Transparent
		if b.Hovered() {
			bg = tok.FillActive
		}
	} else {
		if b.Hovered() {
			bg, fg = tok.BtnGhostHover, tok.TextPrimary
		}
		if b.Pressed() {
			bg = tok.BtnGhostActive
		}
	}
	scale := motion.PressScale(b, b.Pressed(), theme.PressScaleText)
	if motion.Reduced(c) {
		scale = 1
	}
	icProg := b.AnimateWith("sn-chip-ic", boolF(on), 200*time.Millisecond, motion.EaseOutStrong)
	if motion.Reduced(c) {
		icProg = boolF(on)
	}
	b.Background(bg).Scale(scale, scale).Gap(6 * icProg)
	if border.A > 0 {
		b.Border(1, border)
	}
	b.Children(func() {
		if icProg > 0.02 {
			ic := icons.Check
			if len(icon) > 0 && icon[0] != "" {
				ic = icon[0]
			}
			ui.Box(c).Width(14 * icProg).Height(14).Center().Opacity(icProg).Scale(0.7+0.3*icProg, 0.7+0.3*icProg).Clip().Shrink(0).Children(func() {
				icons.View(c, ic, 14, fg)
			})
		}
		ui.Text(c, label).FontSize(tok.Type.Small).FontWeight(400).TextColor(fg).SingleLine()
	})
	if b.Clicked() && selected != nil {
		*selected = !*selected
	}
	return b
}
