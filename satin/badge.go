package satin

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kittors/satin-mygo/icons"
	"github.com/kittors/satin-mygo/motion"
	"github.com/kittors/satin-mygo/theme"
)

func toneColors(tok *theme.Tokens, tone Tone) (bg, fg, dot s.Color) {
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
func Dot(tone Tone, size ...float32) ui.Element {
	sz := float32(7)
	if len(size) > 0 && size[0] > 0 {
		sz = size[0]
	}
	return ui.Box().Style(
		s.Width(sz), s.Height(sz), s.Radius(sz/2), s.NoShrink(true),
		theme.Style(func(tok *theme.Tokens) s.Attr {
			_, _, dot := toneColors(tok, tone)
			return s.Background(dot)
		}),
	)
}

// BadgeOptions 徽标选项（对齐 Web .sn-tag：默认中性淡灰底 + 6px 语义彩点，克制不花哨）。
type BadgeOptions struct {
	Tone   Tone
	Dot    bool
	Tinted bool // 默认 false 使用 Satin 中性淡灰底；设为 true 时启用柔和语义色底
	Icon   icons.Def
}

// Badge 状态徽标（对齐 Web data.css .sn-tag：高度 24px、胶囊圆角、单行不折行、默认中性底 + 6px 语义色点）。
func Badge(text string, opts ...BadgeOptions) ui.Element {
	var o BadgeOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	resolve := func(tok *theme.Tokens) (bg, fg, dot s.Color) {
		bg, fg, dot = tok.FillSubtle, tok.TextSecondary, tok.TextTertiary
		if o.Tinted {
			return toneColors(tok, o.Tone)
		}
		_, _, dot = toneColors(tok, o.Tone)
		if !o.Dot && o.Tone != ToneNeutral {
			bg, fg, dot = toneColors(tok, o.Tone)
		}
		return bg, fg, dot
	}
	return ui.Row().Style(
		s.Align(s.Center), s.Height(24), s.Gap(6), s.Padding(0, 8), s.NoShrink(true),
		theme.Style(func(tok *theme.Tokens) s.Attr {
			bg, fg, _ := resolve(tok)
			return s.Of(s.Radius(tok.Radii.Full), s.Background(bg), s.TextColor(fg))
		}),
	).Children(func() {
		if o.Dot {
			ui.Box().Style(
				s.Width(6), s.Height(6), s.Radius(3), s.NoShrink(true),
				theme.Style(func(tok *theme.Tokens) s.Attr {
					_, _, dot := resolve(tok)
					return s.Background(dot)
				}),
			)
		} else if o.Icon != "" {
			icons.View(o.Icon, 12)
		}
		ui.Text(text).Style(
			s.FontWeight(500), s.FontFeatures("tnum"), s.SingleLine(true),
			theme.Style(func(tok *theme.Tokens) s.Attr {
				return s.FontSize(tok.Type.Caption)
			}),
		)
	})
}

// TagOptions 标签选项（可移除）。
type TagOptions struct {
	Tone      Tone
	Removable bool
	OnRemove  func()
}

// Tag 紧凑标签（对齐 Web .sn-chip.sn-tag：24px 高、胶囊圆角、中性柔和底，单行不折行，移除钮带按下 0.92 缩放）。
func Tag(text string, opts ...TagOptions) ui.Element {
	var o TagOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	padR := float32(8)
	if o.Removable {
		padR = 4
	}
	return ui.Row().Style(
		s.Align(s.Center), s.Height(24), s.Gap(4), s.Padding(0, padR, 0, 10), s.NoShrink(true),
		theme.Style(func(tok *theme.Tokens) s.Attr {
			bg, fg := tok.FillSubtle, tok.TextSecondary
			if o.Tone != ToneNeutral {
				bg, fg, _ = toneColors(tok, o.Tone)
			}
			return s.Of(s.Radius(tok.Radii.Full), s.Background(bg), s.TextColor(fg))
		}),
	).Children(func() {
		ui.Text(text).Style(
			s.FontWeight(500), s.SingleLine(true),
			theme.Style(func(tok *theme.Tokens) s.Attr {
				return s.FontSize(tok.Type.Caption)
			}),
		)
		if o.Removable {
			rm := ui.ButtonBase().Label("移除 "+text).Style(
				s.Width(16), s.Height(16), s.Radius(8),
				s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
				motion.ButtonTransition(),
				motion.PressScaleState(theme.PressScaleIcon),
				theme.Style(func(tok *theme.Tokens) s.Attr {
					return s.Of(
						s.TextColor(tok.TextTertiary),
						s.Hover(s.Background(tok.BtnGhostActive), s.TextColor(tok.TextPrimary)),
					)
				}),
			)
			if o.OnRemove != nil {
				rm.OnClick(o.OnRemove)
			}
			rm.Children(func() {
				icons.View(icons.X, 10)
			})
		}
	})
}

// Chip 可切换的筛选芯片（对齐 Web buttons.css .sn-chip：28px 高胶囊，选中平滑展开对勾并切为柔和深灰底 FillActive）。
func Chip(label string, selected *ui.Signal[bool], icon ...icons.Def) ui.Element {
	ic := icons.Check
	if len(icon) > 0 && icon[0] != "" {
		ic = icon[0]
	}
	isOn := func() bool {
		return selected != nil && selected.Get()
	}
	icProg := ui.AnimateTo(func() float32 {
		return boolF(isOn())
	}, ui.Animation{Duration: 200 * time.Millisecond, Ease: motion.EaseOutStrong})

	b := ui.ButtonBase().Style(
		s.Height(28), s.Padding(0, 12), s.Align(s.Center), s.NoShrink(true), s.Cursor(s.CursorPointer),
		s.Gap(func() float32 { return 6 * icProg.Get() }),
		motion.ButtonTransition(),
		motion.PressScaleState(theme.PressScaleText),
		theme.Style(func(tok *theme.Tokens) s.Attr {
			if isOn() {
				return s.Of(
					s.Radius(tok.Radii.Full),
					s.Background(tok.BtnSoftActive),
					s.TextColor(tok.TextPrimary),
					s.BorderWidth(0),
					s.Hover(s.Background(tok.FillActive)),
				)
			}
			return s.Of(
				s.Radius(tok.Radii.Full),
				s.Background(s.Transparent),
				s.TextColor(tok.TextSecondary),
				s.BorderWidth(1),
				s.BorderColor(tok.BtnOutlineLine),
				s.Hover(s.Background(tok.BtnGhostHover), s.TextColor(tok.TextPrimary)),
				s.Pressed(s.Background(tok.BtnGhostActive), s.TextColor(tok.TextPrimary)),
			)
		}),
	)
	if selected != nil {
		b.OnClick(func() {
			selected.Set(!selected.Peek())
		})
	}
	b.Children(func() {
		ui.Box().Style(
			s.Width(func() s.Length { return s.Px(14 * icProg.Get()) }),
			s.Height(14), s.Align(s.Center), s.Justify(s.Center), s.Overflow(s.Clip), s.NoShrink(true),
			ui.LiveOpacity(icProg),
			ui.LivePose(func() s.Transform {
				k := 0.7 + 0.3*icProg.Get()
				return s.Transform{Scale: k}
			}),
		).Children(func() {
			icons.View(ic, 14)
		})
		ui.Text(label).Style(
			s.FontWeight(400), s.SingleLine(true),
			theme.Style(func(tok *theme.Tokens) s.Attr {
				return s.FontSize(tok.Type.Small)
			}),
		)
	})
	return b
}
