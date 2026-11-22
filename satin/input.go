package satin

import (
	"fmt"
	"math"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/kittors/satin-mygo/icons"
	"github.com/kittors/satin-mygo/motion"
	"github.com/kittors/satin-mygo/theme"
)

// FieldOptions 表单项配置。
type FieldOptions struct {
	Label    string
	Required bool
	Hint     string // 简短必要说明（切忌自说自话）
	Error    string // 校验错误文案
}

// Field 表单项容器：标签 + 控件 + 辅助/错误提示。
func Field(c *ui.Context, opts FieldOptions, control func()) ui.Element {
	tok := theme.Of(c)
	return ui.Column(c).Gap(6).Children(func() {
		if opts.Label != "" {
			ui.Row(c).AlignItems(ui.Center).Gap(3).Children(func() {
				ui.Text(c, opts.Label).FontSize(tok.Type.Small).FontWeight(500).TextColor(tok.TextPrimary).SingleLine()
				if opts.Required {
					ui.Text(c, "*").FontSize(tok.Type.Small).TextColor(tok.Danger).SingleLine()
				}
			})
		}
		if control != nil {
			control()
		}
		if opts.Error != "" {
			ui.Row(c).AlignItems(ui.Center).Gap(4).Children(func() {
				icons.View(c, icons.CircleAlert, 13, tok.Danger)
				ui.Text(c, opts.Error).FontSize(tok.Type.Caption).TextColor(tok.Danger)
			})
		} else if opts.Hint != "" {
			Caption(c, opts.Hint)
		}
	})
}

// InputOptions 单行输入框配置。
type InputOptions struct {
	Placeholder string
	Icon        icons.Def // 前置线性图标
	Password    bool      // 密码输入（自动附带显隐切换按钮）
	ShowPass    *bool     // 可选受控密码可见状态
	Clearable   bool      // 非空时显示一键清空按钮
	Error       bool      // 错误态描边与外圈
	Disabled    bool
	ReadOnly    bool
	MaxLength   int
	Size        Size
	OnSubmit    func()
	OnChange    func(string)
}

// Input 单行文本输入框（对齐 Web form.css：MD=32/SM=28/LG=36，13px 字，圆角随按钮圆角默认胶囊）。
func Input(c *ui.Context, value *string, opts ...InputOptions) ui.Element {
	tok := theme.Of(c)
	var o InputOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	isPill := tok.Radii.Button >= theme.RadiusFull/2
	h := float32(32)
	padX := float32(11)
	if isPill {
		padX = 14
	}
	fs := tok.Type.Small
	rad := tok.Radii.Button
	switch o.Size {
	case SizeSM:
		h, padX, fs = 28, 9, tok.Type.Caption
		if isPill {
			padX = 12
		}
		rad = theme.InnerRadius(tok.Radii.Button, 2)
	case SizeLG:
		h, padX, fs = 36, 12, tok.Type.Body
		if isPill {
			padX = 14
		}
	}

	wrap := ui.Row(c).
		AlignItems(ui.Center).
		Gap(6).
		Height(h).
		Padding(0, padX).
		Radius(rad).
		Background(tok.FieldBg).
		Transition(motion.HoverColors())

	if o.Disabled {
		wrap = wrap.Opacity(0.55)
	}

	// 内嵌文本输入
	var inp ui.Element
	passVisible := o.ShowPass != nil && *o.ShowPass
	wrap.Children(func() {
		if o.Icon != "" {
			icons.View(c, o.Icon, 15, tok.TextTertiary)
		}
		inp = ui.TextInputBase(c, value).
			Grow(1).
			Shrink(1).
			FillHeight().
			FontSize(fs).
			TextColor(tok.TextPrimary).
			Placeholder(o.Placeholder).
			PlaceholderColor(tok.TextDisabled).
			Disabled(o.Disabled).
			ReadOnly(o.ReadOnly).
			FocusRing(false)
		if o.MaxLength > 0 {
			inp = inp.MaxLength(o.MaxLength)
		}
		if o.Password && !passVisible {
			inp = inp.Password()
		}
		if o.Clearable && !o.Disabled && !o.ReadOnly && value != nil && *value != "" {
			IconButton(c, icons.X, "清空输入", IconButtonOptions{
				Size: SizeSM,
				OnClick: func() {
					*value = ""
					if o.OnChange != nil {
						o.OnChange("")
					}
				},
			})
		}
		if o.Password && o.ShowPass != nil && !o.Disabled {
			ic := icons.Eye
			lbl := "显示密码"
			if passVisible {
				ic = icons.EyeOff
				lbl = "隐藏密码"
			}
			IconButton(c, ic, lbl, IconButtonOptions{
				Size: SizeSM,
				OnClick: func() {
					*o.ShowPass = !*o.ShowPass
				},
			})
		}
	})

	border := tok.LineControl
	if o.Error {
		border = tok.Danger
		wrap = wrap.Shadow(0, 0, 0, 3, tok.DangerRing)
	} else if inp.Focused() || wrap.FocusWithin() {
		border = tok.LineFocus
	} else if wrap.Hovered() && !o.Disabled {
		border = tok.LineControlHover
	}
	wrap = wrap.Border(1, border)

	if inp.Changed() && o.OnChange != nil && value != nil {
		o.OnChange(*value)
	}
	if inp.Submitted() && o.OnSubmit != nil {
		o.OnSubmit()
	}
	return wrap
}

// SearchInput 带搜索图标和一键清空的搜索框。
func SearchInput(c *ui.Context, query *string, placeholder string, onChange ...func(string)) ui.Element {
	if placeholder == "" {
		placeholder = "搜索"
	}
	var fn func(string)
	if len(onChange) > 0 {
		fn = onChange[0]
	}
	return Input(c, query, InputOptions{
		Placeholder: placeholder,
		Icon:        icons.Search,
		Clearable:   true,
		OnChange:    fn,
	})
}

// TextAreaOptions 多行文本域配置。
type TextAreaOptions struct {
	Placeholder string
	MinHeight   float32
	Error       bool
	Disabled    bool
	ReadOnly    bool
	OnChange    func(string)
}

// TextArea 多行文本域（圆角 8px，带清晰描边与焦点态）。
func TextArea(c *ui.Context, value *string, opts ...TextAreaOptions) ui.Element {
	tok := theme.Of(c)
	var o TextAreaOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	minH := o.MinHeight
	if minH <= 0 {
		minH = 88
	}
	rad := min(tok.Radii.Button, float32(12))
	wrap := ui.Box(c).
		MinHeight(minH).
		Padding(8, 12).
		Radius(rad).
		Background(tok.FieldBg).
		Transition(motion.HoverColors())

	var ta ui.Element
	wrap.Children(func() {
		ta = ui.TextAreaBase(c, value).
			FillWidth().
			MinHeight(minH - 16).
			FontSize(tok.Type.Small).
			TextColor(tok.TextPrimary).
			Placeholder(o.Placeholder).
			PlaceholderColor(tok.TextDisabled).
			Disabled(o.Disabled).
			ReadOnly(o.ReadOnly).
			FocusRing(false)
	})

	border := tok.LineControl
	if o.Error {
		border = tok.Danger
		wrap = wrap.Shadow(0, 0, 0, 3, tok.DangerRing)
	} else if ta.Focused() || wrap.FocusWithin() {
		border = tok.LineFocus
	} else if wrap.Hovered() && !o.Disabled {
		border = tok.LineControlHover
	}
	wrap = wrap.Border(1, border)
	if o.Disabled {
		wrap = wrap.Opacity(0.55)
	}
	if ta.Changed() && o.OnChange != nil && value != nil {
		o.OnChange(*value)
	}
	return wrap
}

// NumberOptions 步进数字输入配置。
type NumberOptions struct {
	Min       float64
	Max       float64
	Step      float64
	Precision int
	Unit      string // 可选单位后缀（如「件」「秒」）
	Disabled  bool
	OnChange  func(float64)
}

// NumberInput 紧凑步进器（对齐 Web input.css .sn-stepper：36px 高、圆角随按钮圆角默认胶囊、等宽数字与可选单位）。
func NumberInput(c *ui.Context, value *float64, opts ...NumberOptions) ui.Element {
	tok := theme.Of(c)
	var o NumberOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	if o.Step <= 0 {
		o.Step = 1
	}
	if o.Max == 0 && o.Min == 0 {
		o.Max = 1e9
		o.Min = -1e9
	}
	cur := 0.0
	if value != nil {
		cur = *value
	}
	canDec := !o.Disabled && cur-o.Step >= o.Min-1e-9
	canInc := !o.Disabled && cur+o.Step <= o.Max+1e-9

	setVal := func(next float64) {
		if next < o.Min {
			next = o.Min
		}
		if next > o.Max {
			next = o.Max
		}
		pow := math.Pow(10, float64(o.Precision))
		next = math.Round(next*pow) / pow
		if value != nil && *value != next {
			*value = next
			if o.OnChange != nil {
				o.OnChange(next)
			}
		}
	}

	return ui.Row(c).
		AlignItems(ui.Center).
		Height(36).
		Padding(2).
		Radius(tok.Radii.Button).
		Background(tok.FieldBg).
		Border(1, tok.LineControl).
		Shrink(0).
		Children(func() {
			IconButton(c, icons.Minus, "减少", IconButtonOptions{
				Size:     SizeSM,
				Disabled: !canDec,
				OnClick:  func() { setVal(cur - o.Step) },
			})
			ui.Row(c).MinWidth(44).Padding(0, 4).AlignItems(ui.Baseline).Justify(ui.Center).Gap(3).Children(func() {
				fmtStr := fmt.Sprintf("%%.%df", o.Precision)
				ui.Textf(c, fmtStr, cur).
					FontSize(tok.Type.Body).
					FontWeight(500).
					FontFeatures("tnum").
					TextColor(tok.TextPrimary).
					SingleLine()
				if o.Unit != "" {
					ui.Text(c, o.Unit).FontSize(tok.Type.Caption).TextColor(tok.TextTertiary).SingleLine()
				}
			})
			IconButton(c, icons.Plus, "增加", IconButtonOptions{
				Size:     SizeSM,
				Disabled: !canInc,
				OnClick:  func() { setVal(cur + o.Step) },
			})
		})
}

// OTPInput 验证码分格输入（默认 6 格，等宽数字、单输入聚焦渲染清晰格子，支持整段粘贴与退格）。
func OTPInput(c *ui.Context, code *string, length int, onComplete ...func(string)) ui.Element {
	tok := theme.Of(c)
	if length <= 0 {
		length = 6
	}
	val := ""
	if code != nil {
		val = *code
	}
	// 仅保留数字并截断
	filtered := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, val)
	if len(filtered) > length {
		filtered = filtered[:length]
	}
	if code != nil && filtered != *code {
		*code = filtered
	}

	wrap := ui.Box(c).Shrink(0)
	var inp ui.Element
	wrap.Children(func() {
		// 透明真实输入层承接键盘、粘贴与无障碍焦点
		inp = ui.TextInputBase(c, code).
			Absolute().Left(0).Top(0).Fill().
			Opacity(0.001).
			MaxLength(length).
			Label("验证码")
		// 可视分格
		focused := inp.Focused()
		runes := []rune(filtered)
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			for i := 0; i < length; i++ {
				ch := ""
				if i < len(runes) {
					ch = string(runes[i])
				}
				active := focused && (i == len(runes) || (len(runes) == length && i == length-1))
				border := tok.LineControl
				if active {
					border = tok.Accent
				}
				cell := ui.Box(c).
					Size(40, 44).
					Radius(min(tok.Radii.Button, float32(12))).
					Background(tok.FieldBg).
					Border(1, border).
					Center()
				cell.Children(func() {
					ui.Text(c, ch).Font(tok.Mono).FontSize(18).FontWeight(500).TextColor(tok.TextPrimary).SingleLine()
				})
			}
		})
	})

	if inp.Changed() && code != nil && len(*code) == length && len(onComplete) > 0 && onComplete[0] != nil {
		onComplete[0](*code)
	}
	return wrap
}
