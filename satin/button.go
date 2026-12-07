package satin

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kittors/satin-mygo/icons"
	"github.com/kittors/satin-mygo/motion"
	"github.com/kittors/satin-mygo/theme"
)

// ButtonVariant 按钮视觉等级（严格遵循 Apple 克制层级：一屏最多一个 Primary）。
type ButtonVariant uint8

const (
	ButtonOutline    ButtonVariant = iota // 次要描边按钮（默认安全等级）
	ButtonPrimary                         // 主操作按钮（默认中性墨色，或自定义 Accent）
	ButtonSoft                            // 第三级柔和底色按钮
	ButtonGhost                           // 透明幽灵按钮（工具栏、次要动作）
	ButtonDanger                          // 危险实心按钮（破坏性确认）
	ButtonDangerSoft                      // 弱危险按钮（高对比度浅红底深红字，#38）
)

// ButtonOptions 按钮选项。
type ButtonOptions struct {
	Variant  ButtonVariant
	Size     Size
	Icon     icons.Def // 可选前置线性图标
	EndIcon  icons.Def // 可选后置线性图标
	Disabled bool
	Loading  bool
	Full     bool // 是否撑满父宽
	Tooltip  string
	OnClick  func()
}

func buttonMetrics(sz Size, tok *theme.Tokens) (padX, fontSize, iconSize, height, radius float32) {
	switch sz {
	case SizeSM:
		return 10, tok.Type.Caption, 14, 28, theme.InnerRadius(tok.Radii.Button, 2)
	case SizeLG:
		r := tok.Radii.Button
		if r < theme.RadiusFull/2 {
			r += 2
		}
		return 16, tok.Type.Body, 16, 40, r
	default:
		return 12, tok.Type.Small, 15, 32, tok.Radii.Button
	}
}

func buttonStateStyle(tok *theme.Tokens, v ButtonVariant, disabled bool) s.Attr {
	baseBg, baseFg, baseBorder := buttonColors(tok, v, false, false, disabled)
	hoverBg, hoverFg, hoverBorder := buttonColors(tok, v, true, false, disabled)
	pressBg, pressFg, pressBorder := buttonColors(tok, v, false, true, disabled)

	attrs := []s.Attr{
		s.Background(baseBg),
		s.TextColor(baseFg),
	}
	if baseBorder.A > 0 {
		attrs = append(attrs, s.BorderWidth(1), s.BorderColor(baseBorder))
	} else {
		attrs = append(attrs, s.BorderWidth(0))
	}
	if v == ButtonOutline && !disabled && !tok.Dark {
		attrs = append(attrs, s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: s.RGBA(0, 0, 0, 0.05)}))
	}
	if !disabled {
		hoverAttrs := []s.Attr{s.Background(hoverBg), s.TextColor(hoverFg)}
		if hoverBorder.A > 0 {
			hoverAttrs = append(hoverAttrs, s.BorderColor(hoverBorder))
		}
		pressAttrs := []s.Attr{s.Background(pressBg), s.TextColor(pressFg)}
		if pressBorder.A > 0 {
			pressAttrs = append(pressAttrs, s.BorderColor(pressBorder))
		}
		attrs = append(attrs, s.Hover(hoverAttrs...), s.Pressed(pressAttrs...))
	}
	return s.Of(attrs...)
}

// Button 构建 Satin 标准按钮（严格对齐 Satin buttons.css：
// SM=28/MD=32/LG=40，默认胶囊圆角，颜色与浮影 120ms EaseOut 平滑过渡，
// 悬停前置图标微放 1.06×、后置图标右移 2.5px（160ms EaseOut），按下缩 0.97）。
func Button(label string, opts ...ButtonOptions) ui.Element {
	var o ButtonOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	disabled := o.Disabled || o.Loading

	attrs := []s.Attr{
		s.Align(s.Center), s.Justify(s.Center), s.Gap(6), s.NoShrink(true),
		motion.ButtonTransition(),
		theme.Style(func(tok *theme.Tokens) s.Attr {
			padX, _, _, height, radius := buttonMetrics(o.Size, tok)
			return s.Of(
				s.Height(height),
				s.Padding(0, padX),
				s.Radius(radius),
				buttonStateStyle(tok, o.Variant, disabled),
			)
		}),
	}
	if o.Full {
		attrs = append(attrs, s.Width(s.Fill))
	}
	if disabled {
		attrs = append(attrs, s.Cursor(s.CursorNotAllowed), s.Opacity(0.4))
	} else {
		attrs = append(attrs, s.Cursor(s.CursorPointer), motion.PressScaleState(theme.PressScaleText))
	}

	b := ui.ButtonBase().Disabled(disabled).Style(attrs...)
	if o.Tooltip != "" {
		b = b.Tooltip(o.Tooltip)
	}
	if !disabled && o.OnClick != nil {
		b.OnClick(o.OnClick)
	}

	hasIconMotion := !disabled && !o.Loading && (o.Icon != "" || o.EndIcon != "")
	var hovered *ui.Signal[bool]
	if hasIconMotion {
		hovered = ui.NewSignal(false)
		b.OnHover(func(in bool) { hovered.Set(in) })
	}

	_, _, iconSize, _, _ := buttonMetrics(o.Size, theme.Of())
	b.Children(func() {
		if o.Loading {
			Spinner(iconSize)
		} else if o.Icon != "" {
			if hasIconMotion {
				iconScale := ui.AnimateTo(func() float32 {
					if hovered.Get() {
						return 1.06
					}
					return 1.0
				}, ui.Animation{Duration: 160 * time.Millisecond, Ease: motion.EaseOut})
				ui.Box().Style(
					s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
					ui.LivePose(ui.AnimatedPose{Scale: iconScale}),
				).Children(func() {
					icons.View(o.Icon, iconSize)
				})
			} else {
				icons.View(o.Icon, iconSize)
			}
		}
		if label != "" {
			ui.Text(label).Style(
				s.FontWeight(500), s.SingleLine(true),
				theme.Style(func(tok *theme.Tokens) s.Attr {
					_, fontSize, _, _, _ := buttonMetrics(o.Size, tok)
					return s.FontSize(fontSize)
				}),
			)
		}
		if o.EndIcon != "" && !o.Loading {
			if hasIconMotion {
				endShift := ui.AnimateTo(func() float32 {
					if hovered.Get() {
						return 2.5
					}
					return 0
				}, ui.Animation{Duration: 160 * time.Millisecond, Ease: motion.EaseOut})
				ui.Box().Style(
					s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
					ui.LivePose(ui.AnimatedPose{X: endShift}),
				).Children(func() {
					icons.View(o.EndIcon, iconSize)
				})
			} else {
				icons.View(o.EndIcon, iconSize)
			}
		}
	})
	return b
}

func buttonColors(tok *theme.Tokens, v ButtonVariant, hover, pressed, disabled bool) (bg, fg, border s.Color) {
	if disabled {
		hover, pressed = false, false
	}
	switch v {
	case ButtonPrimary:
		bg, fg = tok.BtnPrimary, tok.BtnOnPrimary
		if pressed {
			bg = tok.BtnPrimaryActive
		} else if hover {
			bg = tok.BtnPrimaryHover
		}
	case ButtonSoft:
		bg, fg = tok.BtnSoft, tok.TextPrimary
		if pressed {
			bg = tok.BtnSoftActive
		} else if hover {
			bg = tok.BtnSoftHover
		}
	case ButtonGhost:
		bg, fg = s.Transparent, tok.TextSecondary
		if pressed {
			bg, fg = tok.BtnGhostActive, tok.TextPrimary
		} else if hover {
			bg, fg = tok.BtnGhostHover, tok.TextPrimary
		}
	case ButtonDanger:
		bg, fg = tok.BtnDanger, s.RGB(255, 255, 255)
		if pressed {
			bg = tok.BtnDangerActive
		} else if hover {
			bg = tok.BtnDangerHover
		}
	case ButtonDangerSoft:
		bg, fg = tok.BtnDangerSoft, tok.DangerText()
		if pressed {
			bg = tok.BtnDangerSoftActive
		} else if hover {
			bg = tok.BtnDangerSoftHover
		}
	default: // ButtonOutline
		bg, fg, border = tok.BtnOutline, tok.TextPrimary, tok.BtnOutlineLine
		if pressed {
			bg, border = tok.BtnOutlineActive, tok.BtnOutlineLineHover
		} else if hover {
			bg, border = tok.BtnOutlineHover, tok.BtnOutlineLineHover
		}
	}
	return
}

// IconButtonOptions 图标按钮配置（默认透明幽灵样式，除非显式指定 Outlined 或 Variant）。
type IconButtonOptions struct {
	Variant  ButtonVariant
	Outlined bool // 设为 true 时启用带描边的次要按钮样式
	Round    bool // 设为 true 时强制正圆形（如音频播放/发送键）
	Size     Size
	Disabled bool
	Loading  bool
	Active   bool // 选中/激活态
	Tooltip  string
	OnClick  func()
}

// IconButton 正方形单色图标按钮（对齐 Web .sn-ibtn：MD=32/SM=28，圆角跟随主题按钮圆角，按下缩 0.92）。
func IconButton(icon icons.Def, label string, opts ...IconButtonOptions) ui.Element {
	var o IconButtonOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	variant := o.Variant
	if variant == ButtonOutline && !o.Outlined {
		variant = ButtonGhost
	}
	boxSz, icSz := float32(32), float32(16)
	switch o.Size {
	case SizeSM:
		boxSz, icSz = 28, 15
	case SizeLG:
		boxSz, icSz = 38, 18
	}
	disabled := o.Disabled || o.Loading

	attrs := []s.Attr{
		s.Width(boxSz), s.Height(boxSz),
		s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
		motion.ButtonTransition(),
		theme.Style(func(tok *theme.Tokens) s.Attr {
			rad := tok.Radii.Button
			if o.Size == SizeSM {
				rad = theme.InnerRadius(tok.Radii.Button, 2)
			}
			if o.Round {
				rad = boxSz / 2
			}
			st := buttonStateStyle(tok, variant, disabled)
			if o.Active && variant == ButtonGhost {
				st = s.Of(st, s.Background(tok.BtnSoftActive), s.TextColor(tok.TextPrimary))
			}
			return s.Of(s.Radius(rad), st)
		}),
	}
	if disabled {
		attrs = append(attrs, s.Cursor(s.CursorNotAllowed), s.Opacity(0.4))
	} else {
		attrs = append(attrs, s.Cursor(s.CursorPointer), motion.PressScaleState(theme.PressScaleIcon))
	}

	b := ui.ButtonBase().Label(label).Disabled(disabled).Style(attrs...)
	tip := o.Tooltip
	if tip == "" && label != "" {
		tip = label
	}
	if tip != "" {
		b = b.Tooltip(tip)
	}
	if !disabled && o.OnClick != nil {
		b.OnClick(o.OnClick)
	}
	b.Children(func() {
		if o.Loading {
			Spinner(icSz)
		} else {
			icons.View(icon, icSz)
		}
	})
	return b
}
