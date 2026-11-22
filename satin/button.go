package satin

import (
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

func buttonMetrics(s Size, tok *theme.Tokens) (padY, padX, fontSize, iconSize, minH float32) {
	switch s {
	case SizeSM:
		return 5, 11, tok.Type.Caption, 13, 28
	case SizeLG:
		return 10, 18, tok.Type.Body, 16, 40
	default:
		return 7, 14, tok.Type.Small, 14, 34
	}
}

// Button 构建 Satin 标准按钮（默认胶囊圆角，随主题 Radius 档切换，支持 0.97 按下微缩与平滑颜色过渡）。
func Button(c *ui.Context, label string, opts ...ButtonOptions) ui.Element {
	tok := theme.Of(c)
	var o ButtonOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	padY, padX, fontSize, iconSize, minH := buttonMetrics(o.Size, tok)
	disabled := o.Disabled || o.Loading

	b := ui.ButtonBase(c).
		Disabled(disabled).
		Padding(padY, padX).
		MinHeight(minH).
		Gap(tok.Space.GapTight + 2).
		Radius(tok.Radii.Button).
		Transition(motion.HoverColors())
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

	bg, fg, border := buttonColors(tok, o.Variant, b.Hovered(), b.Pressed(), disabled)
	scale := motion.PressScale(b, !disabled && b.Pressed(), theme.PressScaleText)
	b = b.Background(bg).Scale(scale, scale)
	if border.A > 0 {
		b = b.Border(1, border)
	}
	if disabled {
		b = b.Opacity(0.55)
	}

	b.Children(func() {
		if o.Loading {
			Spinner(c, iconSize)
		} else if o.Icon != "" {
			icons.View(c, o.Icon, iconSize, fg)
		}
		if label != "" {
			ui.Text(c, label).FontSize(fontSize).FontWeight(500).TextColor(fg).SingleLine()
		}
		if o.EndIcon != "" && !o.Loading {
			icons.View(c, o.EndIcon, iconSize, fg)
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
		bg, fg = ui.Transparent, tok.TextPrimary
		if pressed {
			bg = tok.BtnGhostActive
		} else if hover {
			bg = tok.BtnGhostHover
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
	Size     Size
	Disabled bool
	Loading  bool
	Active   bool // 选中/激活态
	Tooltip  string
	OnClick  func()
}

// IconButton 正方形单色图标按钮（必须提供无障碍 label，按下缩至 0.92，默认透明幽灵态）。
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
	switch o.Size {
	case SizeSM:
		boxSz, icSz = 26, 14
	case SizeLG:
		boxSz, icSz = 38, 18
	}
	disabled := o.Disabled || o.Loading

	b := ui.ButtonBase(c).
		Label(label).
		Disabled(disabled).
		Size(boxSz, boxSz).
		Center().
		Radius(tok.Radii.MD).
		Transition(motion.HoverColors())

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
		bg = tok.FillActive
	}
	scale := motion.PressScale(b, !disabled && b.Pressed(), theme.PressScaleIcon)
	b = b.Background(bg).Scale(scale, scale)
	if border.A > 0 {
		b = b.Border(1, border)
	}
	if disabled {
		b = b.Opacity(0.55)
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
