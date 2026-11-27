package satin

import (
	"fmt"
	"math"
	"strings"
	"time"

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
	Error    string // 校验错误文案（自动平滑折叠展开 + 淡入）
}

// Field 表单项容器：标签 + 控件 + 平滑折叠展开的错误/辅助提示（对齐 Satin form.css .sn-field .sn-err）。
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
		// 常驻错误容器承载 Collapse 进入与退出动画，错误出现时下方内容平滑让位
		ui.Column(c).FillWidth().Children(func() {
			if opts.Error != "" {
				ui.Row(c).
					Key("sn-field-err").
					AlignItems(ui.Center).
					Gap(4).
					Transition(motion.Collapse()).
					Children(func() {
						icons.View(c, icons.CircleAlert, 13, tok.Danger)
						ui.Text(c, opts.Error).FontSize(tok.Type.Caption).TextColor(tok.Danger)
					})
			} else if opts.Hint != "" {
				Caption(c, opts.Hint)
			}
		})
	})
}

// InputOptions 单行输入框配置。
type InputOptions struct {
	Placeholder string
	Icon        icons.Def  // 前置线性图标
	Password    bool       // 密码输入（自动附带显隐切换按钮）
	ShowPass    *bool      // 可选受控密码可见状态
	Clearable   bool       // 非空时显示一键清空按钮（缩放淡入淡出）
	Error       bool       // 错误态描边与外圈（变为 true 自动左右轻抖）
	ShakeKey    int        // 可选错误抖动计数：重复提交失败递增此值可再次轻抖
	Disabled    bool
	ReadOnly    bool
	MaxLength   int
	Size        Size
	Handle      *ui.Handle // 可选跨帧焦点句柄（如 Cmd+F 聚焦搜索框）
	OnSubmit    func()
	OnChange    func(string)
}

type fieldShakeState struct {
	wasError bool
	lastSeq  int
	shake    motion.ShakeTracker
}

// Input 单行文本输入框（严格对齐 Satin form.css：
// MD=32/SM=28/LG=36，13px 字，3px 聚焦外光环 180ms EaseOut 平滑生长，聚焦占位符淡化至 60%，
// 同心 24×24 清除钮 200ms EaseOutStrong 缩放淡入淡出，出错自动触发 360ms 左右轻抖 .sn-shake）。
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
	hasClearSlot := o.Clearable && !o.Disabled && !o.ReadOnly && value != nil
	hasPassSlot := o.Password && o.ShowPass != nil && !o.Disabled
	filled := value != nil && *value != ""

	wrap := ui.Row(c).
		AlignItems(ui.Center).
		Gap(6).
		Height(h).
		Radius(rad).
		Background(tok.FieldBg).
		Transition(motion.FieldFocus())

	if o.Disabled {
		wrap = wrap.Opacity(0.55)
	}

	// 错误自动轻抖（.sn-shake）
	sh := ui.Local(wrap, "sn-inp-shake", func() fieldShakeState {
		return fieldShakeState{wasError: o.Error, lastSeq: o.ShakeKey}
	})
	now := c.Now()
	if (o.Error && !sh.wasError) || (o.ShakeKey > 0 && o.ShakeKey != sh.lastSeq) {
		sh.shake.Trigger(now, false)
	}
	sh.wasError = o.Error
	sh.lastSeq = o.ShakeKey
	shakeX, shaking := sh.shake.Sample(now)
	if shaking && !motion.Reduced(c) {
		c.AnimationFrame()
		wrap = wrap.Translate(shakeX, 0)
	}

	// 清除钮缩放淡入淡出通道（对齐 form.css .sn-clear：opacity 140ms EaseOut + scale 0.6→1 200ms EaseOutStrong）
	wantClear := boolF(hasClearSlot && filled)
	clearOp := wrap.AnimateWith("sn-clr-op", wantClear, 140*time.Millisecond, motion.EaseOut)
	clearScale := wrap.AnimateWith("sn-clr-sc", 0.6+0.4*wantClear, 200*time.Millisecond, motion.EaseOutStrong)
	if motion.Reduced(c) {
		clearOp = wantClear
		clearScale = 0.6 + 0.4*wantClear
	}
	padR := padX
	if (hasClearSlot && clearOp > 0.02) || hasPassSlot {
		// 对齐 form.css：24×24 后置钮与 32px 框形成上=下=右=4px 严格同心圆，淡出期间保持原地不左跳
		padR = 4
	}
	wrap = wrap.Padding(0, padR, 0, padX)

	// 上一帧焦点态用于平滑控制前置图标与占位符淡化（与本帧 FocusWithin 实时一致）
	focused := wrap.FocusWithin()
	phColor := tok.TextDisabled
	if focused {
		phColor = tok.TextDisabled.Alpha(0.60)
	}
	preIconCol := tok.TextTertiary
	if focused {
		preIconCol = tok.TextSecondary
	}

	// 内嵌文本输入
	var inp ui.Element
	passVisible := o.ShowPass != nil && *o.ShowPass
	wrap.Children(func() {
		if o.Icon != "" {
			icons.View(c, o.Icon, 15, preIconCol)
		}
		inp = ui.TextInputBase(c, value).
			Grow(1).
			Shrink(1).
			FillHeight().
			FontSize(fs).
			TextColor(tok.TextPrimary).
			Placeholder(o.Placeholder).
			PlaceholderColor(phColor).
			Disabled(o.Disabled).
			ReadOnly(o.ReadOnly).
			FocusRing(false)
		if o.Handle != nil {
			inp = inp.Bind(o.Handle)
		}
		if o.MaxLength > 0 {
			inp = inp.MaxLength(o.MaxLength)
		}
		if o.Password && !passVisible {
			inp = inp.Password()
		}
		clearBtnSz := h - 8
		if clearBtnSz < 20 {
			clearBtnSz = 20
		}
		clearRad := theme.InnerRadius(rad, 4)
		if hasClearSlot && clearOp > 0.02 {
			cb := ui.ButtonBase(c).
				Key("sn-inp-clear").
				Label("清空输入").
				Size(clearBtnSz, clearBtnSz).
				Center().
				Radius(clearRad).
				Shrink(0).
				Cursor(ui.CursorPointer).
				Transition(motion.HoverColors())
			cfg := tok.TextTertiary
			if cb.Hovered() {
				cb = cb.Background(tok.FillHover)
				cfg = tok.TextPrimary
			}
			press := motion.PressScale(cb, cb.Pressed(), theme.PressScaleIcon)
			sc := clearScale * press
			cb = cb.Opacity(clearOp).Scale(sc, sc).TransformOrigin(0.5, 0.5)
			cb.Children(func() {
				icons.View(c, icons.X, 13, cfg)
			})
			if filled && cb.Clicked() {
				*value = ""
				if o.OnChange != nil {
					o.OnChange("")
				}
			}
		}
		if hasPassSlot {
			ic := icons.Eye
			lbl := "显示密码"
			if passVisible {
				ic = icons.EyeOff
				lbl = "隐藏密码"
			}
			eb := ui.ButtonBase(c).
				Key("sn-inp-eye").
				Label(lbl).
				Size(clearBtnSz, clearBtnSz).
				Center().
				Radius(clearRad).
				Shrink(0).
				Cursor(ui.CursorPointer).
				Transition(motion.HoverColors())
			efg := tok.TextTertiary
			if eb.Hovered() {
				eb = eb.Background(tok.FillHover)
				efg = tok.TextPrimary
			}
			press := motion.PressScale(eb, eb.Pressed(), theme.PressScaleIcon)
			eb = eb.Scale(press, press)
			eb.Children(func() {
				icons.View(c, ic, 14, efg)
			})
			if eb.Clicked() {
				*o.ShowPass = !*o.ShowPass
			}
		}
	})

	isFocused := inp.Focused() || wrap.FocusWithin()
	border := tok.LineControl
	ringSpread := float32(0)
	ringColor := tok.Ring.Alpha(0)
	if o.Error {
		border = tok.Danger
		if isFocused {
			ringSpread = 3
			ringColor = tok.DangerRing
		} else {
			ringSpread = 2
			ringColor = tok.DangerRing.Alpha(0.75)
		}
	} else if isFocused {
		border = tok.LineFocus
		ringSpread = 3
		ringColor = tok.Ring
	} else if wrap.Hovered() && !o.Disabled {
		border = tok.LineControlHover
	}
	// 始终声明同槽位 Shadow，使 MyGo animateShadows 像 CSS 一样逐帧插值 spread 0↔3 与光环透明度
	wrap = wrap.Border(1, border).Shadow(0, 0, 0, ringSpread, ringColor)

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
	ShakeKey    int // 可选重复提交报错抖动触发计数
	Disabled    bool
	ReadOnly    bool
	OnChange    func(string)
}

// TextArea 多行文本域（对齐 Satin form.css：3px 聚焦光环 180ms 平滑生长、聚焦占位淡化与报错轻抖）。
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
		Transition(motion.FieldFocus())

	sh := ui.Local(wrap, "sn-ta-shake", func() fieldShakeState {
		return fieldShakeState{wasError: o.Error, lastSeq: o.ShakeKey}
	})
	now := c.Now()
	if (o.Error && !sh.wasError) || (o.ShakeKey > 0 && o.ShakeKey != sh.lastSeq) {
		sh.shake.Trigger(now, false)
	}
	sh.wasError = o.Error
	sh.lastSeq = o.ShakeKey
	shakeX, shaking := sh.shake.Sample(now)
	if shaking && !motion.Reduced(c) {
		c.AnimationFrame()
		wrap = wrap.Translate(shakeX, 0)
	}

	phColor := tok.TextDisabled
	if wrap.FocusWithin() {
		phColor = tok.TextDisabled.Alpha(0.60)
	}

	var ta ui.Element
	wrap.Children(func() {
		ta = ui.TextAreaBase(c, value).
			FillWidth().
			MinHeight(minH - 16).
			FontSize(tok.Type.Small).
			TextColor(tok.TextPrimary).
			Placeholder(o.Placeholder).
			PlaceholderColor(phColor).
			Disabled(o.Disabled).
			ReadOnly(o.ReadOnly).
			FocusRing(false)
	})

	isFocused := ta.Focused() || wrap.FocusWithin()
	border := tok.LineControl
	ringSpread := float32(0)
	ringColor := tok.Ring.Alpha(0)
	if o.Error {
		border = tok.Danger
		if isFocused {
			ringSpread = 3
			ringColor = tok.DangerRing
		} else {
			ringSpread = 2
			ringColor = tok.DangerRing.Alpha(0.75)
		}
	} else if isFocused {
		border = tok.LineFocus
		ringSpread = 3
		ringColor = tok.Ring
	} else if wrap.Hovered() && !o.Disabled {
		border = tok.LineControlHover
	}
	wrap = wrap.Border(1, border).Shadow(0, 0, 0, ringSpread, ringColor)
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

// NumberInput 紧凑步进器（对齐 Web input.css .sn-stepper：36px 高、平滑焦点光环、等宽数字与触边界轻晃反馈）。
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

	wrap := ui.Row(c).
		AlignItems(ui.Center).
		Height(36).
		Padding(2).
		Radius(tok.Radii.Button).
		Background(tok.FieldBg).
		Shrink(0).
		Transition(motion.FieldFocus())

	border := tok.LineControl
	ringSpread := float32(0)
	ringColor := tok.Ring.Alpha(0)
	if wrap.FocusWithin() {
		border = tok.LineFocus
		ringSpread = 3
		ringColor = tok.Ring
	} else if wrap.Hovered() && !o.Disabled {
		border = tok.LineControlHover
	}
	wrap = wrap.Border(1, border).Shadow(0, 0, 0, ringSpread, ringColor)

	wrap.Children(func() {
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
	return wrap
}

// OTPInput 验证码分格输入（默认 6 格，等宽数字、聚焦平滑外光环，支持整段粘贴与退格）。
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
				ringSpread := float32(0)
				ringColor := tok.Ring.Alpha(0)
				if active {
					border = tok.LineFocus
					ringSpread = 3
					ringColor = tok.Ring
				}
				cell := ui.Box(c).
					Size(40, 44).
					Radius(min(tok.Radii.Button, float32(12))).
					Background(tok.FieldBg).
					Border(1, border).
					Shadow(0, 0, 0, ringSpread, ringColor).
					Center().
					Transition(motion.FieldFocus())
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
