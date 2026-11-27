package satin

import (
	"time"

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

func buttonMetrics(s Size, tok *theme.Tokens) (padX, fontSize, iconSize, height, radius float32) {
	switch s {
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

// Button 构建 Satin 标准按钮（严格对齐 Satin buttons.css：
// SM=28/MD=32/LG=40，默认胶囊圆角，颜色与浮影 120ms EaseOut 平滑过渡，
// 悬停前置图标微放 1.06×、后置图标右移 2.5px（160ms EaseOut），按下缩 0.97）。
func Button(c *ui.Context, label string, opts ...ButtonOptions) ui.Element {
	tok := theme.Of(c)
	var o ButtonOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	padX, fontSize, iconSize, height, radius := buttonMetrics(o.Size, tok)
	disabled := o.Disabled || o.Loading

	b := ui.ButtonBase(c).
		Disabled(disabled).
		Height(height).
		Padding(0, padX).
		AlignItems(ui.Center).
		Justify(ui.Center).
		Gap(6).
		Radius(radius).
		Shrink(0).
		Transition(motion.ButtonTransition())
	if o.Full {
		b = b.FillWidth()
	}
	if o.Tooltip != "" {
		b = b.Tooltip(o.Tooltip)
	}
	if !disabled {
		b = b.Cursor(ui.CursorPointer)
	} else {
		b = b.Cursor(ui.CursorNotAllowed)
	}

	hovered := !disabled && b.Hovered()
	pressed := !disabled && b.Pressed()
	bg, fg, border := buttonColors(tok, o.Variant, hovered, pressed, disabled)
	scale := motion.PressScale(b, pressed, theme.PressScaleText)
	if motion.Reduced(c) {
		scale = 1
	}
	b = b.Background(bg).Scale(scale, scale)
	if border.A > 0 {
		b = b.Border(1, border)
	}
	if o.Variant == ButtonOutline && !disabled && !tok.Dark {
		b = b.Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, 0.05))
	}
	if disabled {
		b = b.Opacity(0.4)
	}

	// Satin buttons.css:13-14 悬停图标微动效（160ms EaseOut）
	wantIconScale := float32(1.0)
	wantEndShift := float32(0)
	if hovered && !motion.Reduced(c) {
		wantIconScale = 1.06
		wantEndShift = 2.5
	}
	iconScale := b.AnimateWith("sn-btn-ics", wantIconScale, 160*time.Millisecond, motion.EaseOut)
	endShift := b.AnimateWith("sn-btn-end", wantEndShift, 160*time.Millisecond, motion.EaseOut)

	b.Children(func() {
		if o.Loading {
			Spinner(c, iconSize)
		} else if o.Icon != "" {
			ui.Box(c).Center().Scale(iconScale, iconScale).TransformOrigin(0.5, 0.5).Shrink(0).Children(func() {
				icons.View(c, o.Icon, iconSize, fg)
			})
		}
		if label != "" {
			ui.Text(c, label).FontSize(fontSize).FontWeight(500).TextColor(fg).SingleLine()
		}
		if o.EndIcon != "" && !o.Loading {
			ui.Box(c).Center().Translate(endShift, 0).Shrink(0).Children(func() {
				icons.View(c, o.EndIcon, iconSize, fg)
			})
		}
	})

	if !disabled && b.Clicked() && o.OnClick != nil {
		o.OnClick()
	}
	return b
}

func buttonColors(tok *theme.Tokens, v ButtonVariant, hover, pressed, disabled bool) (bg, fg, border ui.Color) {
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
		bg, fg = ui.Transparent, tok.TextSecondary
		if pressed {
			bg, fg = tok.BtnGhostActive, tok.TextPrimary
		} else if hover {
			bg, fg = tok.BtnGhostHover, tok.TextPrimary
		}
	case ButtonDanger:
		bg, fg = tok.BtnDanger, ui.RGB(255, 255, 255)
		if pressed {
			bg = tok.BtnDangerActive
		} else if hover {
			bg = tok.BtnDangerHover
		}
	case ButtonDangerSoft:
		bg, fg = tok.BtnDangerSoft, tok.Danger
		if !tok.Dark {
			// 对应 Web #38：浅红底深红字满足 WCAG ≥ 4.5:1
			fg = ui.Hex("#b42318")
		}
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
func IconButton(c *ui.Context, icon icons.Def, label string, opts ...IconButtonOptions) ui.Element {
	tok := theme.Of(c)
	var o IconButtonOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	variant := o.Variant
	if variant == ButtonOutline && !o.Outlined {
		variant = ButtonGhost
	}
	boxSz, icSz := float32(32), float32(16)
	rad := tok.Radii.Button
	switch o.Size {
	case SizeSM:
		boxSz, icSz = 28, 15
		rad = theme.InnerRadius(tok.Radii.Button, 2)
	case SizeLG:
		boxSz, icSz = 38, 18
	}
	if o.Round {
		rad = boxSz / 2
	}
	disabled := o.Disabled || o.Loading

	b := ui.ButtonBase(c).
		Label(label).
		Disabled(disabled).
		Size(boxSz, boxSz).
		Center().
		Shrink(0).
		Radius(rad).
		Transition(motion.ButtonTransition())

	tip := o.Tooltip
	if tip == "" && label != "" {
		tip = label
	}
	if tip != "" {
		b = b.Tooltip(tip)
	}
	if !disabled {
		b = b.Cursor(ui.CursorPointer)
	} else {
		b = b.Cursor(ui.CursorNotAllowed)
	}

	bg, fg, border := buttonColors(tok, variant, b.Hovered(), b.Pressed(), disabled)
	if o.Active && variant == ButtonGhost {
		bg = tok.BtnSoftActive
		fg = tok.TextPrimary
	}
	scale := motion.PressScale(b, !disabled && b.Pressed(), theme.PressScaleIcon)
	if motion.Reduced(c) {
		scale = 1
	}
	b = b.Background(bg).Scale(scale, scale)
	if border.A > 0 {
		b = b.Border(1, border)
	}
	if variant == ButtonOutline && !disabled && !tok.Dark {
		b = b.Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, 0.05))
	}
	if disabled {
		b = b.Opacity(0.4)
	}

	b.Children(func() {
		if o.Loading {
			Spinner(c, icSz)
		} else {
			icons.View(c, icon, icSz, fg)
		}
	})

	if !disabled && b.Clicked() && o.OnClick != nil {
		o.OnClick()
	}
	return b
}
