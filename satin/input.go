package satin

import (
	"fmt"
	"math"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kittors/satin-mygo/icons"
	"github.com/kittors/satin-mygo/motion"
	"github.com/kittors/satin-mygo/theme"
)

// FieldOptions 表单项配置。
type FieldOptions struct {
	Label       string
	Required    bool
	Hint        string             // 简短必要说明（切忌自说自话）
	Error       string             // 静态校验错误文案
	ErrorSignal *ui.Signal[string] // 可选响应式错误文案信号（优先于 Error）
}

// Field 表单项容器：标签 + 控件 + 平滑折叠展开的错误/辅助提示（对齐 Satin form.css .sn-field .sn-err）。
func Field(opts FieldOptions, control func()) ui.Element {
	errText := func() string {
		if opts.ErrorSignal != nil {
			return opts.ErrorSignal.Get()
		}
		return opts.Error
	}
	return ui.Column().Style(s.Gap(6)).Children(func() {
		if opts.Label != "" {
			ui.Row().Style(s.Align(s.Center), s.Gap(3)).Children(func() {
				ui.Text(opts.Label).Style(
					s.FontWeight(500), s.SingleLine(true),
					theme.Style(func(tok *theme.Tokens) s.Attr {
						return s.Of(s.FontSize(tok.Type.Small), s.TextColor(tok.TextPrimary))
					}),
				)
				if opts.Required {
					ui.Text("*").Style(
						s.SingleLine(true),
						theme.Style(func(tok *theme.Tokens) s.Attr {
							return s.Of(s.FontSize(tok.Type.Small), s.TextColor(tok.Danger))
						}),
					)
				}
			})
		}
		if control != nil {
			control()
		}
		// 常驻错误容器承载 Collapse 进入与退出动画，错误出现时下方内容平滑让位
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			ui.Show(func() bool { return errText() != "" }, func() {
				ui.Row().Key("sn-field-err").Style(
					s.Align(s.Center), s.Gap(4),
					motion.Collapse(),
					theme.Style(func(tok *theme.Tokens) s.Attr {
						return s.TextColor(tok.Danger)
					}),
				).Children(func() {
					icons.View(icons.CircleAlert, 13)
					ui.Text(errText).Style(theme.Style(func(tok *theme.Tokens) s.Attr {
						return s.FontSize(tok.Type.Caption)
					}))
				})
			}, func() {
				if opts.Hint != "" {
					Caption(opts.Hint)
				}
			})
		})
	})
}

// InputOptions 单行输入框配置。
type InputOptions struct {
	Placeholder string
	Icon        icons.Def        // 前置线性图标
	Password    bool             // 密码输入（自动附带显隐切换按钮）
	ShowPass    *ui.Signal[bool] // 可选受控密码可见信号
	Clearable   bool             // 非空时显示一键清空按钮（缩放淡入淡出）
	Error       bool             // 静态错误态描边与外圈
	ErrorSignal *ui.Signal[bool] // 可选响应式错误态信号（变为 true 自动左右轻抖）
	ShakeKey    *ui.Signal[int]  // 可选错误抖动计数信号：重复提交失败递增此信号可再次轻抖
	Disabled    bool
	ReadOnly    bool
	MaxLength   int
	Size        Size
	Ref         *ui.Element // 可选元素引用（如 Cmd+F 聚焦搜索框）
	OnSubmit    func()
	OnChange    func(string)
}

func makeShakeDriver(gentle bool) (shakeX *ui.Signal[float32], trigger func()) {
	shakeX = ui.NewSignal[float32](0)
	tracker := &motion.ShakeTracker{}
	c := ui.Current()
	loop := ui.OnFrame(func(f ui.Frame) bool {
		if c.Preferences().ReduceMotion {
			shakeX.Set(0)
			return false
		}
		dx, moving := tracker.Sample(f.Now)
		shakeX.Set(dx)
		return moving
	})
	loop.Stop()
	trigger = func() {
		if c.Preferences().ReduceMotion {
			return
		}
		tracker.Trigger(c.Now(), gentle)
		loop.Start()
	}
	return shakeX, trigger
}

func inputMetrics(sz Size, tok *theme.Tokens) (h, padX, fs, rad float32) {
	isPill := tok.Radii.Button >= theme.RadiusFull/2
	h, padX, fs, rad = 32, 11, tok.Type.Small, tok.Radii.Button
	if isPill {
		padX = 14
	}
	switch sz {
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
	return
}

// Input 单行文本输入框（严格对齐 Satin form.css：
// MD=32/SM=28/LG=36，13px 字，3px 聚焦外光环 180ms EaseOut 平滑生长，聚焦占位符淡化至 60%，
// 同心 24×24 清除钮 200ms EaseOutStrong 缩放淡入淡出，出错自动触发 360ms 左右轻抖 .sn-shake）。
func Input(value *ui.Signal[string], opts ...InputOptions) ui.Element {
	var o InputOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	hasClearSlot := o.Clearable && !o.Disabled && !o.ReadOnly && value != nil
	hasPassSlot := o.Password && o.ShowPass != nil && !o.Disabled

	isErr := func() bool {
		if o.ErrorSignal != nil {
			return o.ErrorSignal.Get()
		}
		return o.Error
	}
	isFilled := func() bool {
		return value != nil && value.Get() != ""
	}

	shakeX, triggerShake := makeShakeDriver(false)
	if o.ErrorSignal != nil {
		ui.Watch(o.ErrorSignal.Get, func(cur, prev bool) {
			if cur && !prev {
				triggerShake()
			}
		})
	}
	if o.ShakeKey != nil {
		ui.Watch(o.ShakeKey.Get, func(cur, prev int) {
			if cur > 0 && cur != prev {
				triggerShake()
			}
		})
	}

	var clearOp, clearScale *ui.Animated
	if hasClearSlot {
		clearOp = ui.AnimateTo(func() float32 {
			return boolF(isFilled())
		}, ui.Animation{Duration: 140 * time.Millisecond, Ease: motion.EaseOut})
		clearScale = ui.AnimateTo(func() float32 {
			return 0.6 + 0.4*boolF(isFilled())
		}, ui.Animation{Duration: 200 * time.Millisecond, Ease: motion.EaseOutStrong})
	}

	var wrap ui.Element
	var inpEl ui.Element

	wrapAttrs := []s.Attr{
		s.Align(s.Center), s.Gap(6), s.BorderWidth(1),
		motion.FieldFocus(),
		ui.LivePose(func() s.Transform { return s.Transform{X: shakeX.Get()} }),
	}
	if o.Disabled {
		wrapAttrs = append(wrapAttrs, s.Opacity(0.55))
	}
	wrap = ui.Row().Style(wrapAttrs...)

	wrap.Children(func() {
		if o.Icon != "" {
			icons.View(o.Icon, 15).Style(theme.Style(func(tok *theme.Tokens) s.Attr {
				if wrap.FocusWithin() {
					return s.TextColor(tok.TextSecondary)
				}
				return s.TextColor(tok.TextTertiary)
			}))
		}

		ti := ui.TextInputBase(value).
			Placeholder(o.Placeholder).
			ReadOnly(o.ReadOnly)
		if o.MaxLength > 0 {
			ti = ti.MaxLength(o.MaxLength)
		}
		if o.Password {
			ti = ti.Password(func() bool {
				return o.ShowPass == nil || !o.ShowPass.Get()
			})
		}
		if o.OnChange != nil && value != nil {
			ti = ti.OnChange(func() { o.OnChange(value.Peek()) })
		}
		if o.OnSubmit != nil {
			ti = ti.OnSubmit(o.OnSubmit)
		}
		inpEl = ti.Disabled(o.Disabled).FocusRing(false).Style(
			s.Grow(1), s.Shrink(1), s.Height(s.Fill),
			theme.Style(func(tok *theme.Tokens) s.Attr {
				_, _, fs, _ := inputMetrics(o.Size, tok)
				phColor := tok.TextDisabled
				if wrap.FocusWithin() {
					phColor = tok.TextDisabled.Alpha(0.60)
				}
				return s.Of(s.FontSize(fs), s.TextColor(tok.TextPrimary), s.PlaceholderColor(phColor))
			}),
		)
		if o.Ref != nil {
			inpEl.Ref(o.Ref)
		}

		if hasClearSlot {
			ui.Show(func() bool { return clearOp.Get() > 0.02 }, func() {
				cb := ui.ButtonBase().Key("sn-inp-clear").Label("清空输入").Style(
					s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true), s.Cursor(s.CursorPointer),
					motion.ButtonTransition(),
					motion.PressScaleState(theme.PressScaleIcon),
					ui.LiveOpacity(clearOp),
					ui.LivePose(ui.AnimatedPose{Scale: clearScale}),
					theme.Style(func(tok *theme.Tokens) s.Attr {
						h, _, _, rad := inputMetrics(o.Size, tok)
						btnSz := max(float32(20), h-8)
						return s.Of(
							s.Width(btnSz), s.Height(btnSz),
							s.Radius(theme.InnerRadius(rad, 4)),
							s.TextColor(tok.TextTertiary),
							s.Hover(s.Background(tok.FillHover), s.TextColor(tok.TextPrimary)),
						)
					}),
				).OnClick(func() {
					if value.Peek() != "" {
						value.Set("")
						if o.OnChange != nil {
							o.OnChange("")
						}
					}
				})
				cb.Children(func() {
					icons.View(icons.X, 13)
				})
			})
		}

		if hasPassSlot {
			eb := ui.ButtonBase().Key("sn-inp-eye").
				Label(func() string {
					if o.ShowPass.Get() {
						return "隐藏密码"
					}
					return "显示密码"
				}).
				Style(
					s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true), s.Cursor(s.CursorPointer),
					motion.ButtonTransition(),
					motion.PressScaleState(theme.PressScaleIcon),
					theme.Style(func(tok *theme.Tokens) s.Attr {
						h, _, _, rad := inputMetrics(o.Size, tok)
						btnSz := max(float32(20), h-8)
						return s.Of(
							s.Width(btnSz), s.Height(btnSz),
							s.Radius(theme.InnerRadius(rad, 4)),
							s.TextColor(tok.TextTertiary),
							s.Hover(s.Background(tok.FillHover), s.TextColor(tok.TextPrimary)),
						)
					}),
				).
				OnClick(func() {
					o.ShowPass.Set(!o.ShowPass.Peek())
				})
			eb.Children(func() {
				ui.Icon(func() *ui.SVG {
					if o.ShowPass.Get() {
						return icons.SVG(icons.EyeOff)
					}
					return icons.SVG(icons.Eye)
				}).Style(s.Width(14), s.Height(14), s.NoShrink(true))
			})
		}
	})

	wrap.Style(theme.Style(func(tok *theme.Tokens) s.Attr {
		h, padX, _, rad := inputMetrics(o.Size, tok)
		padR := padX
		if (clearOp != nil && clearOp.Get() > 0.02) || hasPassSlot {
			padR = 4
		}
		isFocused := inpEl.Focused() || wrap.FocusWithin()
		border := tok.LineControl
		ringSpread := float32(0)
		ringColor := tok.Ring.Alpha(0)
		errOn := isErr()
		if errOn {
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
		}
		attrs := []s.Attr{
			s.Height(h),
			s.Padding(0, padR, 0, padX),
			s.Radius(rad),
			s.Background(tok.FieldBg),
			s.BorderColor(border),
			s.Shadow(s.BoxShadow{Spread: ringSpread, Color: ringColor}),
		}
		if !errOn && !isFocused && !o.Disabled {
			attrs = append(attrs, s.Hover(s.BorderColor(tok.LineControlHover)))
		}
		return s.Of(attrs...)
	}))
	return wrap
}

// SearchInput 带搜索图标和一键清空的搜索框。
func SearchInput(query *ui.Signal[string], placeholder string, onChange ...func(string)) ui.Element {
	if placeholder == "" {
		placeholder = "搜索"
	}
	var fn func(string)
	if len(onChange) > 0 {
		fn = onChange[0]
	}
	return Input(query, InputOptions{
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
	ErrorSignal *ui.Signal[bool]
	ShakeKey    *ui.Signal[int] // 可选重复提交报错抖动触发计数信号
	Disabled    bool
	ReadOnly    bool
	OnChange    func(string)
}

// TextArea 多行文本域（对齐 Satin form.css：3px 聚焦光环 180ms 平滑生长、聚焦占位淡化与报错轻抖）。
func TextArea(value *ui.Signal[string], opts ...TextAreaOptions) ui.Element {
	var o TextAreaOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	minH := o.MinHeight
	if minH <= 0 {
		minH = 88
	}
	isErr := func() bool {
		if o.ErrorSignal != nil {
			return o.ErrorSignal.Get()
		}
		return o.Error
	}

	shakeX, triggerShake := makeShakeDriver(false)
	if o.ErrorSignal != nil {
		ui.Watch(o.ErrorSignal.Get, func(cur, prev bool) {
			if cur && !prev {
				triggerShake()
			}
		})
	}
	if o.ShakeKey != nil {
		ui.Watch(o.ShakeKey.Get, func(cur, prev int) {
			if cur > 0 && cur != prev {
				triggerShake()
			}
		})
	}

	var wrap ui.Element
	var taEl ui.Element

	wrapAttrs := []s.Attr{
		s.MinHeight(minH), s.Padding(8, 12), s.BorderWidth(1),
		motion.FieldFocus(),
		ui.LivePose(func() s.Transform { return s.Transform{X: shakeX.Get()} }),
	}
	if o.Disabled {
		wrapAttrs = append(wrapAttrs, s.Opacity(0.55))
	}
	wrap = ui.Box().Style(wrapAttrs...)

	wrap.Children(func() {
		ta := ui.TextAreaBase(value).
			Placeholder(o.Placeholder).
			ReadOnly(o.ReadOnly)
		if o.OnChange != nil && value != nil {
			ta = ta.OnChange(func() { o.OnChange(value.Peek()) })
		}
		taEl = ta.Disabled(o.Disabled).FocusRing(false).Style(
			s.Width(s.Fill), s.MinHeight(minH-16),
			theme.Style(func(tok *theme.Tokens) s.Attr {
				phColor := tok.TextDisabled
				if wrap.FocusWithin() {
					phColor = tok.TextDisabled.Alpha(0.60)
				}
				return s.Of(s.FontSize(tok.Type.Small), s.TextColor(tok.TextPrimary), s.PlaceholderColor(phColor))
			}),
		)
	})

	wrap.Style(theme.Style(func(tok *theme.Tokens) s.Attr {
		rad := min(tok.Radii.Button, float32(12))
		isFocused := taEl.Focused() || wrap.FocusWithin()
		border := tok.LineControl
		ringSpread := float32(0)
		ringColor := tok.Ring.Alpha(0)
		errOn := isErr()
		if errOn {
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
		}
		attrs := []s.Attr{
			s.Radius(rad),
			s.Background(tok.FieldBg),
			s.BorderColor(border),
			s.Shadow(s.BoxShadow{Spread: ringSpread, Color: ringColor}),
		}
		if !errOn && !isFocused && !o.Disabled {
			attrs = append(attrs, s.Hover(s.BorderColor(tok.LineControlHover)))
		}
		return s.Of(attrs...)
	}))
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

// NumberInput 紧凑步进器（对齐 Web input.css .sn-stepper：36px 高、平滑焦点光环、等宽数字与触边界禁用）。
func NumberInput(value *ui.Signal[float64], opts ...NumberOptions) ui.Element {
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

	curVal := func() float64 {
		if value == nil {
			return 0
		}
		return value.Get()
	}
	setVal := func(next float64) {
		if next < o.Min {
			next = o.Min
		}
		if next > o.Max {
			next = o.Max
		}
		pow := math.Pow(10, float64(o.Precision))
		next = math.Round(next*pow) / pow
		if value != nil && value.Peek() != next {
			value.Set(next)
			if o.OnChange != nil {
				o.OnChange(next)
			}
		}
	}

	var wrap ui.Element
	wrap = ui.Row().Style(
		s.Align(s.Center), s.Height(36), s.Padding(2), s.BorderWidth(1), s.NoShrink(true),
		motion.FieldFocus(),
	)
	wrap.Style(theme.Style(func(tok *theme.Tokens) s.Attr {
		border := tok.LineControl
		ringSpread := float32(0)
		ringColor := tok.Ring.Alpha(0)
		focused := wrap.FocusWithin()
		if focused {
			border = tok.LineFocus
			ringSpread = 3
			ringColor = tok.Ring
		}
		attrs := []s.Attr{
			s.Radius(tok.Radii.Button),
			s.Background(tok.FieldBg),
			s.BorderColor(border),
			s.Shadow(s.BoxShadow{Spread: ringSpread, Color: ringColor}),
		}
		if !focused && !o.Disabled {
			attrs = append(attrs, s.Hover(s.BorderColor(tok.LineControlHover)))
		}
		return s.Of(attrs...)
	}))

	stepBtn := func(ic icons.Def, lbl string, canDo func() bool, delta float64) {
		b := ui.ButtonBase().Label(lbl).Disabled(func() bool { return !canDo() }).Style(
			s.Width(28), s.Height(28), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
			motion.ButtonTransition(),
			theme.Style(func(tok *theme.Tokens) s.Attr {
				off := !canDo()
				attrs := []s.Attr{
					s.Radius(theme.InnerRadius(tok.Radii.Button, 2)),
					buttonStateStyle(tok, ButtonGhost, off),
				}
				if off {
					attrs = append(attrs, s.Cursor(s.CursorNotAllowed), s.Opacity(0.4))
				} else {
					attrs = append(attrs, s.Cursor(s.CursorPointer), motion.PressScaleState(theme.PressScaleIcon))
				}
				return s.Of(attrs...)
			}),
		).OnClick(func() {
			if value != nil && canDo() {
				setVal(value.Peek() + delta)
			}
		})
		b.Children(func() {
			icons.View(ic, 15)
		})
	}

	fmtStr := fmt.Sprintf("%%.%df", o.Precision)
	wrap.Children(func() {
		stepBtn(icons.Minus, "减少", func() bool { return !o.Disabled && curVal()-o.Step >= o.Min-1e-9 }, -o.Step)
		ui.Row().Style(s.MinWidth(44), s.Padding(0, 4), s.Align(s.Baseline), s.Justify(s.Center), s.Gap(3)).Children(func() {
			ui.Text(func() string { return fmt.Sprintf(fmtStr, curVal()) }).Style(
				s.FontWeight(500), s.FontFeatures("tnum"), s.SingleLine(true),
				theme.Style(func(tok *theme.Tokens) s.Attr {
					return s.Of(s.FontSize(tok.Type.Body), s.TextColor(tok.TextPrimary))
				}),
			)
			if o.Unit != "" {
				ui.Text(o.Unit).Style(
					s.SingleLine(true),
					theme.Style(func(tok *theme.Tokens) s.Attr {
						return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextTertiary))
					}),
				)
			}
		})
		stepBtn(icons.Plus, "增加", func() bool { return !o.Disabled && curVal()+o.Step <= o.Max+1e-9 }, o.Step)
	})
	return wrap
}

// OTPInput 验证码分格输入（默认 6 格，等宽数字、聚焦平滑外光环，支持整段粘贴与退格）。
func OTPInput(code *ui.Signal[string], length int, onComplete ...func(string)) ui.Element {
	if length <= 0 {
		length = 6
	}
	sanitize := func(raw string) string {
		f := strings.Map(func(r rune) rune {
			if r >= '0' && r <= '9' {
				return r
			}
			return -1
		}, raw)
		if len(f) > length {
			f = f[:length]
		}
		return f
	}
	digits := func() []rune {
		if code == nil {
			return nil
		}
		return []rune(sanitize(code.Get()))
	}

	wrap := ui.Box().Style(s.NoShrink(true))
	var inpEl ui.Element
	wrap.Children(func() {
		// 透明真实输入层承接键盘、粘贴与无障碍焦点
		ti := ui.TextInputBase(code).MaxLength(length).OnChange(func() {
			if code == nil {
				return
			}
			raw := code.Peek()
			cleaned := sanitize(raw)
			if cleaned != raw {
				code.Set(cleaned)
			}
			if len(cleaned) == length && len(onComplete) > 0 && onComplete[0] != nil {
				onComplete[0](cleaned)
			}
		})
		inpEl = ti.Label("验证码").Style(
			s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(s.Fill), s.Height(s.Fill), s.Opacity(0.001),
		)

		// 可视分格
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			for i := 0; i < length; i++ {
				idx := i
				cell := ui.Box().Style(
					s.Width(40), s.Height(44), s.BorderWidth(1),
					s.Align(s.Center), s.Justify(s.Center),
					motion.FieldFocus(),
					theme.Style(func(tok *theme.Tokens) s.Attr {
						runes := digits()
						active := inpEl.Focused() && (idx == len(runes) || (len(runes) == length && idx == length-1))
						border := tok.LineControl
						ringSpread := float32(0)
						ringColor := tok.Ring.Alpha(0)
						if active {
							border = tok.LineFocus
							ringSpread = 3
							ringColor = tok.Ring
						}
						return s.Of(
							s.Radius(min(tok.Radii.Button, float32(12))),
							s.Background(tok.FieldBg),
							s.BorderColor(border),
							s.Shadow(s.BoxShadow{Spread: ringSpread, Color: ringColor}),
						)
					}),
				)
				cell.Children(func() {
					ui.Text(func() string {
						runes := digits()
						if idx < len(runes) {
							return string(runes[idx])
						}
						return ""
					}).Style(
						s.FontSize(18), s.FontWeight(500), s.SingleLine(true),
						theme.Style(func(tok *theme.Tokens) s.Attr {
							return s.Of(s.Font(tok.Mono), s.TextColor(tok.TextPrimary))
						}),
					)
				})
			}
		})
	})
	return wrap
}
