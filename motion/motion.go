// Package motion 提供 Satin 8 条标准缓动曲线、6 档动效时长与 MyGo 1.0 过渡样式预设。
// 单源同步自 ../Satin/spec/motion/curves.json 与 durations.json。
package motion

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func currentContext() (c *ui.Context) {
	defer func() {
		if recover() != nil {
			c = nil
		}
	}()
	return ui.Current()
}

// Reduced 返回当前系统是否开启「减少动态效果」；在无活跃窗口上下文时安全返回 false。
func Reduced() bool {
	c := currentContext()
	if c == nil {
		return false
	}
	return c.Preferences().ReduceMotion
}

// Spec 描述一条完整的 MyGo 1.0 过渡规格（Transition + 可选 Enter/Exit 样式属性）。
// 调用方既可直接通过 Attr() 生成 style.Attr，也可在应用前借助 WithoutColorLag() / SanitizeSpec(...)
// 剥离 Colors 与 Shadow 滞后（例如在深浅主题平滑 Oklab 渐变期间防止双动画拖尾）。
type Spec struct {
	Transition ui.Transition
	Enter      s.Attr
	Exit       s.Attr
	HasEnter   bool
	HasExit    bool
}

// Attr 将 Spec 组合为可直接传入 el.Style(...) 的 style.Attr。
func (sp Spec) Attr() s.Attr {
	tr := sp.Transition
	attrs := make([]s.Attr, 0, 3)
	attrs = append(attrs, ui.Animate(&tr))
	if sp.HasEnter {
		attrs = append(attrs, s.Enter(sp.Enter))
	}
	if sp.HasExit {
		attrs = append(attrs, s.Exit(sp.Exit))
	}
	return s.Of(attrs...)
}

// StripColorLag 剥离 Transition 中的 Colors 与 Shadow 过渡滞后。
// 若原 Transition 未显式设置任何属性标志（MyGo 1.0 默认等价于全部绘制属性），
// 则自动显式展开非颜色绘制属性（Opacity/Radius/Pose/ClipInset），防止剥离后退回全量开启。
func StripColorLag(tr ui.Transition) ui.Transition {
	noneSet := !tr.Colors && !tr.Opacity && !tr.Radius && !tr.Shadow && !tr.Pose &&
		!tr.Position && !tr.Size && !tr.Width && !tr.Height && !tr.ClipInset
	if noneSet {
		tr.Opacity = true
		tr.Radius = true
		tr.Pose = true
		tr.ClipInset = true
	}
	tr.Colors = false
	tr.Shadow = false
	return tr
}

// HasNonColorMotion 报告 Transition 是否启用了除 Colors/Shadow 之外的过渡属性。
func HasNonColorMotion(tr ui.Transition) bool {
	return tr.Opacity || tr.Radius || tr.Pose || tr.Position || tr.Size || tr.Width || tr.Height || tr.ClipInset
}

// WithoutColorLag 返回剥离 Colors/Shadow 滞后的 Spec 副本。
func (sp Spec) WithoutColorLag() Spec {
	sp.Transition = StripColorLag(sp.Transition)
	return sp
}

// SanitizeSpec 按需剥离 Colors/Shadow 滞后并生成最终 style.Attr。
// 当 stripColorLag 为 true 且该规格不含任何非颜色动画或出入场样式时，返回 ui.Animate(nil) 彻底关闭过渡。
func SanitizeSpec(sp Spec, stripColorLag bool) s.Attr {
	if !stripColorLag {
		return sp.Attr()
	}
	cleaned := sp.WithoutColorLag()
	if !HasNonColorMotion(cleaned.Transition) && !cleaned.HasEnter && !cleaned.HasExit {
		return ui.Animate(nil)
	}
	return cleaned.Attr()
}

// HoverColorsTransition 返回仅过渡背景与边框颜色的 *ui.Transition（120ms EaseOut）。
func HoverColorsTransition() *ui.Transition {
	return &ui.Transition{
		Animation: ui.Animation{Duration: DurationInstant, Ease: EaseOut},
		Colors:    true,
	}
}

// HoverColorsSpec 返回仅过渡背景与边框颜色的结构化规格（120ms EaseOut）。
func HoverColorsSpec() Spec {
	return Spec{
		Transition: *HoverColorsTransition(),
	}
}

// HoverColors 仅过渡背景与边框颜色（120ms EaseOut），绝不误过渡位置和尺寸。
func HoverColors() s.Attr {
	return HoverColorsSpec().Attr()
}

// ButtonTransitionSpec 返回按钮专用颜色、微浮影与按压姿态平滑过渡规格（120ms EaseOut）。
func ButtonTransitionSpec() Spec {
	return Spec{
		Transition: ui.Transition{
			Animation: ui.Animation{Duration: DurationInstant, Ease: EaseOut},
			Colors:    true,
			Shadow:    true,
			Pose:      true,
		},
	}
}

// ButtonTransition 按钮专用颜色、微浮影与按压姿态平滑过渡（对齐 buttons.css 120ms EaseOut）。
func ButtonTransition() s.Attr {
	return ButtonTransitionSpec().Attr()
}

// FieldFocusSpec 返回输入框/下拉框/文本域聚焦过渡规格（180ms EaseOut）。
func FieldFocusSpec() Spec {
	return Spec{
		Transition: ui.Transition{
			Animation: ui.Animation{Duration: DurationSmall, Ease: EaseOut},
			Colors:    true,
			Shadow:    true,
		},
	}
}

// FieldFocus 输入框/下拉框/文本域专用聚焦过渡（对齐 form.css：border-color + 3px 聚焦光环 180ms EaseOut 平滑生长与收起）。
func FieldFocus() s.Attr {
	return FieldFocusSpec().Attr()
}

// BackdropFadeSpec 返回弹窗/抽屉遮罩平滑压暗与淡出规格（200ms EaseOut 入 / 180ms EaseIn 出）。
func BackdropFadeSpec() Spec {
	return Spec{
		Transition: ui.Transition{
			Animation:    ui.Animation{Duration: 200 * time.Millisecond, Ease: EaseOut},
			Opacity:      true,
			ExitDuration: 180 * time.Millisecond,
			ExitEase:     EaseIn,
		},
		Enter:    s.Opacity(0),
		Exit:     s.Opacity(0),
		HasEnter: true,
		HasExit:  true,
	}
}

// BackdropFade 弹窗/抽屉遮罩平滑压暗与淡出（对齐 overlay.css：200ms EaseOut 入 / 180ms EaseIn 出）。
func BackdropFade() s.Attr {
	return BackdropFadeSpec().Attr()
}

// SmallFadeSpec 返回轻量出现/消失规格（徽标、通知卡、空状态元素）。
func SmallFadeSpec() Spec {
	return Spec{
		Transition: ui.Transition{
			Animation:    ui.Animation{Duration: DurationSmall, Ease: EaseOutStrong},
			Colors:       true,
			Opacity:      true,
			Pose:         true,
			ExitDuration: DurationSmallOut,
			ExitEase:     EaseIn,
		},
		Enter:    s.Of(s.Y(6), s.Opacity(0)),
		Exit:     s.Of(s.Y(4), s.Opacity(0)),
		HasEnter: true,
		HasExit:  true,
	}
}

// SmallFade 轻量出现/消失（徽标、通知卡、空状态元素）。
func SmallFade() s.Attr {
	return SmallFadeSpec().Attr()
}

// ToastSpec 返回液态轻提示胶囊出入动画规格（380ms EaseOvershoot 入 / 200ms EaseIn 出）。
func ToastSpec() Spec {
	return Spec{
		Transition: ui.Transition{
			Animation:    ui.Animation{Duration: 380 * time.Millisecond, Ease: EaseOvershoot},
			Colors:       true,
			Shadow:       true,
			Opacity:      true,
			Pose:         true,
			ExitDuration: 200 * time.Millisecond,
			ExitEase:     EaseIn,
		},
		Enter:    s.Of(s.Y(14), s.Scale(0.94), s.Opacity(0)),
		Exit:     s.Of(s.Y(8), s.Scale(0.96), s.Opacity(0)),
		HasEnter: true,
		HasExit:  true,
	}
}

// Toast 液态轻提示胶囊出入动画（对齐 feedback.js：380ms EaseOvershoot 底部弹性浮入 / 200ms EaseIn 缩隐退场）。
func Toast() s.Attr {
	return ToastSpec().Attr()
}

// PopoverSpec 返回浮层与下拉菜单出入动画规格（220ms EaseOutStrong 入 / 160ms EaseIn 出，自动随附着翻转）。
func PopoverSpec() Spec {
	return Spec{
		Transition: ui.Transition{
			Animation:    ui.Animation{Duration: 220 * time.Millisecond, Ease: EaseOutStrong},
			Colors:       true,
			Opacity:      true,
			Pose:         true,
			Flip:         true,
			ExitDuration: 160 * time.Millisecond,
			ExitEase:     EaseIn,
		},
		Enter:    s.Of(s.Y(-6), s.Scale(0.96), s.Opacity(0)),
		Exit:     s.Of(s.Y(-6), s.Scale(0.96), s.Opacity(0)),
		HasEnter: true,
		HasExit:  true,
	}
}

// Popover 浮层与下拉菜单出入动画（对齐 overlay.css / form.css：220ms EaseOutStrong 展开 / 160ms EaseIn 收起，自动随附着翻转）。
func Popover() s.Attr {
	return PopoverSpec().Attr()
}

// TooltipSpec 返回悬停提示动画规格（200ms EaseOutStrong 入 / 130ms EaseIn 出，自动随附着翻转）。
func TooltipSpec() Spec {
	return Spec{
		Transition: ui.Transition{
			Animation:    ui.Animation{Duration: 200 * time.Millisecond, Ease: EaseOutStrong},
			Colors:       true,
			Opacity:      true,
			Pose:         true,
			Flip:         true,
			ExitDuration: 130 * time.Millisecond,
			ExitEase:     EaseIn,
		},
		Enter:    s.Of(s.Y(4), s.Scale(0.96), s.Opacity(0)),
		Exit:     s.Of(s.Y(3), s.Scale(0.96), s.Opacity(0)),
		HasEnter: true,
		HasExit:  true,
	}
}

// Tooltip 悬停提示动画（对齐 buttons.css：200ms EaseOutStrong 轻浮淡入 / 130ms EaseIn 轻落淡出）。
func Tooltip() s.Attr {
	return TooltipSpec().Attr()
}

// DialogSpec 返回对话框出入动画规格（260ms EaseOutStrong 入 / 180ms EaseIn 出）。
func DialogSpec() Spec {
	return Spec{
		Transition: ui.Transition{
			Animation:    ui.Animation{Duration: 260 * time.Millisecond, Ease: EaseOutStrong},
			Colors:       true,
			Opacity:      true,
			Pose:         true,
			ExitDuration: 180 * time.Millisecond,
			ExitEase:     EaseIn,
		},
		Enter:    s.Of(s.Y(8), s.Scale(0.96), s.Opacity(0.15)),
		Exit:     s.Of(s.Y(5), s.Scale(0.97), s.Opacity(0)),
		HasEnter: true,
		HasExit:  true,
	}
}

// Dialog 对话框出入动画（对齐 overlay.js：260ms EaseOutStrong 透明度快速到位、从 96% 缩放轻浮落定 / 180ms EaseIn 原路缩回）。
func Dialog() s.Attr {
	return DialogSpec().Attr()
}

// CmdKSpec 返回命令面板出入动画规格（240ms EaseOutStrong 入 / 120ms EaseIn 出）。
func CmdKSpec() Spec {
	return Spec{
		Transition: ui.Transition{
			Animation:    ui.Animation{Duration: 240 * time.Millisecond, Ease: EaseOutStrong},
			Colors:       true,
			Opacity:      true,
			Pose:         true,
			ExitDuration: 120 * time.Millisecond,
			ExitEase:     EaseIn,
		},
		Enter:    s.Of(s.Y(-6), s.Scale(0.98), s.Opacity(0)),
		Exit:     s.Of(s.Y(-4), s.Scale(0.98), s.Opacity(0)),
		HasEnter: true,
		HasExit:  true,
	}
}

// CmdK 命令面板出入动画（对齐 overlay.css .sn-cmdk：240ms EaseOutStrong 上缘轻落 / 120ms EaseIn 利落收起）。
func CmdK() s.Attr {
	return CmdKSpec().Attr()
}

// DrawerSpec 返回抽屉面板滑入滑出规格（全程不透明 100%，320ms EaseOpen 入 / 220ms EaseIn 出）。
func DrawerSpec(right bool) Spec {
	xp := float32(-100)
	dx := float32(-16)
	if right {
		xp = 100
		dx = 16
	}
	pose := s.Pose(s.Transform{XPercent: xp, X: dx})
	return Spec{
		Transition: ui.Transition{
			Animation:    ui.Animation{Duration: 320 * time.Millisecond, Ease: EaseOpen},
			Colors:       true,
			Pose:         true,
			ExitDuration: 220 * time.Millisecond,
			ExitEase:     EaseIn,
		},
		Enter:    pose,
		Exit:     pose,
		HasEnter: true,
		HasExit:  true,
	}
}

// Drawer 抽屉面板滑入滑出（对齐 overlay.css .sn-drawer：全程不透明 100%，从屏幕边缘外完整滑入 320ms EaseOpen / 滑出 220ms EaseIn）。
func Drawer(right bool) s.Attr {
	return DrawerSpec(right).Attr()
}

// CollapseSpec 返回沿父容器主轴折叠/展开的规格（200ms EaseOut 入 / 160ms EaseIn 出）。
func CollapseSpec() Spec {
	return Spec{
		Transition: ui.Transition{
			Animation:    ui.Animation{Duration: 200 * time.Millisecond, Ease: EaseOut},
			Colors:       true,
			Opacity:      true,
			ExitDuration: 160 * time.Millisecond,
			ExitEase:     EaseIn,
		},
		Enter:    s.Of(s.Collapse(true), s.Opacity(0)),
		Exit:     s.Of(s.Collapse(true), s.Opacity(0)),
		HasEnter: true,
		HasExit:  true,
	}
}

// Collapse 折叠展开（沿父容器主轴收起/展开，对齐 form.css .sn-err 与 nav 折叠面板）。
func Collapse() s.Attr {
	return CollapseSpec().Attr()
}

// TagPopSpec 返回标签新增弹入与移除缩隐规格（260ms EaseOvershoot 入 / 160ms EaseIn 出）。
func TagPopSpec() Spec {
	return Spec{
		Transition: ui.Transition{
			Animation:    ui.Animation{Duration: 260 * time.Millisecond, Ease: EaseOvershoot},
			Colors:       true,
			Opacity:      true,
			Pose:         true,
			ExitDuration: 160 * time.Millisecond,
			ExitEase:     EaseIn,
		},
		Enter:    s.Of(s.Scale(0.8), s.Opacity(0)),
		Exit:     s.Of(s.Scale(0.82), s.Opacity(0)),
		HasEnter: true,
		HasExit:  true,
	}
}

// TagPop 标签新增弹入与移除缩隐过渡（对齐 input.js TagInput 260ms EaseOvershoot 弹入）。
func TagPop() s.Attr {
	return TagPopSpec().Attr()
}

// StaggerSpec 返回第 index 个子元素的错峰进入规格（每项错开 40ms，上限 8 项，退场不延迟）。
func StaggerSpec(index int) Spec {
	if index < 0 {
		index = 0
	}
	if index > 8 {
		index = 8
	}
	return Spec{
		Transition: ui.Transition{
			Animation: ui.Animation{
				Duration: DurationSmall,
				Ease:     EaseOutStrong,
				Delay:    time.Duration(index) * DurationStagger,
			},
			Colors:       true,
			Opacity:      true,
			Pose:         true,
			ExitDuration: DurationSmallOut,
			ExitEase:     EaseIn,
			ExitDelay:    -1,
		},
		Enter:    s.Of(s.Y(8), s.Opacity(0)),
		Exit:     s.Opacity(0),
		HasEnter: true,
		HasExit:  true,
	}
}

// Stagger 返回第 index 个子元素的错峰进入动画（每项错开 40ms，上限 8 项防过长等待）。
func Stagger(index int) s.Attr {
	return StaggerSpec(index).Attr()
}

// SpringAnim 返回 Satin 弹簧回归动画（拖拽/滑块松手归位）。
func SpringAnim() ui.Animation {
	return ui.Animation{
		Duration: DurationSpring,
		Ease:     EaseSpring,
	}
}

// OvershootAnim 返回小型确认回弹动画（勾选/单选圆点/徽标）。
func OvershootAnim() ui.Animation {
	return ui.Animation{
		Duration: DurationSmall,
		Ease:     EaseOvershoot,
	}
}

// SwitchOvershootAnim 返回 Switch 圆钮专属过冲弹动动画（对齐 form.css .sn-switch .sn-knob：260ms EaseOvershoot）。
func SwitchOvershootAnim() ui.Animation {
	return ui.Animation{
		Duration: 260 * time.Millisecond,
		Ease:     EaseOvershoot,
	}
}

// PressScale 返回按钮/图标按钮的按下态缩放样式属性（text=0.97 / icon=0.92，对齐 buttons.css 100ms EaseOut）。
// 若元素已通过 ButtonTransition() 等属性绑定了 Transition，建议使用 PressScaleState(target) 避免覆盖外层 Transition。
func PressScale(target float32) s.Attr {
	return s.Of(
		s.Pressed(s.Scale(target)),
		ui.Animate(&ui.Transition{
			Animation: ui.Animation{Duration: 100 * time.Millisecond, Ease: EaseOut},
			Pose:      true,
		}),
	)
}

// PressScaleState 仅返回按下态缩放姿态属性，可与 ButtonTransition() 无冲突组合。
func PressScaleState(target float32) s.Attr {
	return s.Pressed(s.Scale(target))
}
