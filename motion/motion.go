// Package motion 提供 Satin 8 条标准缓动曲线、6 档动效时长与常用过渡预设。
// 单源同步自 ../Satin/spec/motion/curves.json 与 durations.json。
package motion

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// Reduced 返回当前系统是否开启「减少动态效果」。
func Reduced(c *ui.Context) bool {
	if c == nil {
		return false
	}
	return c.Preferences().ReduceMotion
}

// HoverColors 仅过渡背景与边框颜色（120ms EaseOut），绝不误过渡位置和尺寸。
func HoverColors() ui.ElementTransition {
	return ui.ElementTransition{
		Duration: DurationInstant,
		Ease:     EaseOut,
		Colors:   true,
	}
}

// ButtonTransition 按钮专用颜色与微浮影平滑过渡（对齐 buttons.css 120ms EaseOut）。
func ButtonTransition() ui.ElementTransition {
	return ui.ElementTransition{
		Duration: DurationInstant,
		Ease:     EaseOut,
		Colors:   true,
		Shadows:  true,
	}
}

// FieldFocus 输入框/下拉框/文本域专用聚焦过渡（对齐 form.css：border-color + 3px 聚焦光环 180ms EaseOut 平滑生长与收起）。
func FieldFocus() ui.ElementTransition {
	return ui.ElementTransition{
		Duration: DurationSmall,
		Ease:     EaseOut,
		Colors:   true,
		Shadows:  true,
	}
}

// BackdropFade 弹窗/抽屉遮罩平滑压暗与淡出（对齐 overlay.css：200ms EaseOut 入 / 180ms EaseIn 出）。
func BackdropFade() ui.ElementTransition {
	return ui.ElementTransition{
		Duration:     200 * time.Millisecond,
		Ease:         EaseOut,
		ExitDuration: 180 * time.Millisecond,
		ExitEase:     EaseIn,
		Enter:        &ui.Motion{Opacity: 0},
		Exit:         &ui.Motion{Opacity: 0},
	}
}

// SmallFade 轻量出现/消失（徽标、通知卡、空状态元素）。
func SmallFade() ui.ElementTransition {
	return ui.ElementTransition{
		Duration:     DurationSmall,
		Ease:         EaseOutStrong,
		ExitDuration: DurationSmallOut,
		ExitEase:     EaseIn,
		Colors:       true,
		Enter:        &ui.Motion{Y: 6, Opacity: 0},
		Exit:         &ui.Motion{Y: 4, Opacity: 0},
	}
}

// Toast 液态轻提示胶囊出入动画（对齐 feedback.js：380ms EaseOvershoot 底部弹性浮入 / 200ms EaseIn 缩隐退场）。
func Toast() ui.ElementTransition {
	return ui.ElementTransition{
		Duration:     380 * time.Millisecond,
		Ease:         EaseOvershoot,
		ExitDuration: 200 * time.Millisecond,
		ExitEase:     EaseIn,
		Colors:       true,
		Shadows:      true,
		Enter:        &ui.Motion{Y: 14, Scale: 0.94, Opacity: 0},
		Exit:         &ui.Motion{Y: 8, Scale: 0.96, Opacity: 0},
	}
}

// Popover 浮层与下拉菜单出入动画（对齐 overlay.css / form.css：220ms EaseOutStrong 展开 / 160ms EaseIn 收起，自动随附着翻转）。
func Popover() ui.ElementTransition {
	return ui.ElementTransition{
		Duration:     220 * time.Millisecond,
		Ease:         EaseOutStrong,
		ExitDuration: 160 * time.Millisecond,
		ExitEase:     EaseIn,
		Colors:       true,
		Enter:        &ui.Motion{Y: -6, Scale: 0.96, Opacity: 0, Flip: true},
		Exit:         &ui.Motion{Y: -6, Scale: 0.96, Opacity: 0, Flip: true},
	}
}

// Tooltip 悬停提示动画（对齐 buttons.css：200ms EaseOutStrong 轻浮淡入 / 130ms EaseIn 轻落淡出）。
func Tooltip() ui.ElementTransition {
	return ui.ElementTransition{
		Duration:     200 * time.Millisecond,
		Ease:         EaseOutStrong,
		ExitDuration: 130 * time.Millisecond,
		ExitEase:     EaseIn,
		Colors:       true,
		Enter:        &ui.Motion{Y: 4, Scale: 0.96, Opacity: 0, Flip: true},
		Exit:         &ui.Motion{Y: 3, Scale: 0.96, Opacity: 0, Flip: true},
	}
}

// Dialog 对话框出入动画（对齐 overlay.js：260ms EaseOutStrong 透明度快速到位、从 96% 缩放轻浮落定 / 180ms EaseIn 原路缩回）。
func Dialog() ui.ElementTransition {
	return ui.ElementTransition{
		Duration:     260 * time.Millisecond,
		Ease:         EaseOutStrong,
		ExitDuration: 180 * time.Millisecond,
		ExitEase:     EaseIn,
		Colors:       true,
		Enter:        &ui.Motion{Y: 8, Scale: 0.96, Opacity: 0.15},
		Exit:         &ui.Motion{Y: 5, Scale: 0.97, Opacity: 0},
	}
}

// CmdK 命令面板出入动画（对齐 overlay.css .sn-cmdk：240ms EaseOutStrong 上缘轻落 / 120ms EaseIn 利落收起）。
func CmdK() ui.ElementTransition {
	return ui.ElementTransition{
		Duration:     240 * time.Millisecond,
		Ease:         EaseOutStrong,
		ExitDuration: 120 * time.Millisecond,
		ExitEase:     EaseIn,
		Colors:       true,
		Enter:        &ui.Motion{Y: -6, Scale: 0.98, Opacity: 0},
		Exit:         &ui.Motion{Y: -4, Scale: 0.98, Opacity: 0},
	}
}

// Drawer 抽屉面板滑入滑出（对齐 overlay.css .sn-drawer：全程不透明 100%，从屏幕边缘外完整滑入 320ms EaseOpen / 滑出 220ms EaseIn）。
func Drawer(right bool) ui.ElementTransition {
	xp := float32(-100)
	dx := float32(-16)
	if right {
		xp = 100
		dx = 16
	}
	return ui.ElementTransition{
		Duration:     320 * time.Millisecond,
		Ease:         EaseOpen,
		ExitDuration: 220 * time.Millisecond,
		ExitEase:     EaseIn,
		Colors:       true,
		Enter:        &ui.Motion{XPercent: xp, X: dx, Opacity: 1},
		Exit:         &ui.Motion{XPercent: xp, X: dx, Opacity: 1},
	}
}

// Collapse 折叠展开（沿父容器主轴收起/展开，对齐 form.css .sn-err 与 nav 折叠面板）。
func Collapse() ui.ElementTransition {
	return ui.ElementTransition{
		Duration:     200 * time.Millisecond,
		Ease:         EaseOut,
		ExitDuration: 160 * time.Millisecond,
		ExitEase:     EaseIn,
		Colors:       true,
		Enter:        &ui.Motion{Collapse: true, Opacity: 0},
		Exit:         &ui.Motion{Collapse: true, Opacity: 0},
	}
}

// TagPop 标签新增弹入与移除缩隐过渡（对齐 input.js TagInput 260ms EaseOvershoot 弹入）。
func TagPop() ui.ElementTransition {
	return ui.ElementTransition{
		Duration:     260 * time.Millisecond,
		Ease:         EaseOvershoot,
		ExitDuration: 160 * time.Millisecond,
		ExitEase:     EaseIn,
		Colors:       true,
		Enter:        &ui.Motion{Scale: 0.8, Opacity: 0},
		Exit:         &ui.Motion{Scale: 0.82, Opacity: 0},
	}
}

// Stagger 返回第 index 个子元素的错峰进入动画（每项错开 40ms，上限 8 项防过长等待）。
func Stagger(index int) ui.ElementTransition {
	if index < 0 {
		index = 0
	}
	if index > 8 {
		index = 8
	}
	return ui.ElementTransition{
		Animation: &ui.Animation{
			Duration: DurationSmall,
			Ease:     EaseOutStrong,
			Delay:    time.Duration(index) * DurationStagger,
		},
		ExitDuration: DurationSmallOut,
		ExitEase:     EaseIn,
		Colors:       true,
		Enter:        &ui.Motion{Y: 8, Opacity: 0},
		Exit:         &ui.Motion{Opacity: 0},
	}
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

// PressScale 根据按下态平滑缩放按钮或图标按钮（text=0.97 / icon=0.92，对齐 buttons.css 100ms EaseOut）。
func PressScale(el ui.Element, pressed bool, target float32) float32 {
	want := float32(1)
	if pressed {
		want = target
	}
	return el.AnimateWith("sn-press", want, 100*time.Millisecond, EaseOut)
}
