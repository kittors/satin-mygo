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

// SmallFade 轻量出现/消失（Toast、徽标、空状态元素）。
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

// Popover 浮层与下拉菜单出入动画（缩放 0.96 + 淡入，自动跟随附着翻转）。
func Popover() ui.ElementTransition {
	return ui.ElementTransition{
		Duration:     DurationSmall,
		Ease:         EaseOutStrong,
		ExitDuration: DurationSmallOut,
		ExitEase:     EaseIn,
		Colors:       true,
		Enter:        &ui.Motion{Y: -6, Scale: 0.96, Opacity: 0, Flip: true},
		Exit:         &ui.Motion{Y: -4, Scale: 0.97, Opacity: 0, Flip: true},
	}
}

// Tooltip 悬停提示动画（快速轻盈，无大位移）。
func Tooltip() ui.ElementTransition {
	return ui.ElementTransition{
		Duration:     DurationInstant,
		Ease:         EaseOutStrong,
		ExitDuration: 100 * time.Millisecond,
		ExitEase:     EaseIn,
		Colors:       true,
		Enter:        &ui.Motion{Y: 3, Scale: 0.97, Opacity: 0, Flip: true},
		Exit:         &ui.Motion{Opacity: 0},
	}
}

// Dialog 对话框出入动画（中档时长、轻微缩放落定）。
func Dialog() ui.ElementTransition {
	return ui.ElementTransition{
		Duration:     DurationMedium,
		Ease:         EaseOpen,
		ExitDuration: DurationMediumOut,
		ExitEase:     EaseIn,
		Colors:       true,
		Enter:        &ui.Motion{Y: 8, Scale: 0.97, Opacity: 0},
		Exit:         &ui.Motion{Y: 6, Scale: 0.98, Opacity: 0},
	}
}

// Drawer 抽屉面板滑入滑出（right=true 从右侧滑入，否则从左侧滑入）。
func Drawer(right bool) ui.ElementTransition {
	dx := float32(-28)
	if right {
		dx = 28
	}
	return ui.ElementTransition{
		Duration:     DurationMedium,
		Ease:         EaseOpen,
		ExitDuration: DurationMediumOut,
		ExitEase:     EaseIn,
		Colors:       true,
		Enter:        &ui.Motion{X: dx, Opacity: 0},
		Exit:         &ui.Motion{X: dx, Opacity: 0},
	}
}

// Collapse 折叠展开（沿父容器主轴收起/展开）。
func Collapse() ui.ElementTransition {
	return ui.ElementTransition{
		Duration:     DurationMedium,
		Ease:         EaseOpen,
		ExitDuration: DurationMediumOut,
		ExitEase:     EaseIn,
		Colors:       true,
		Enter:        &ui.Motion{Collapse: true, Opacity: 0},
		Exit:         &ui.Motion{Collapse: true, Opacity: 0},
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

// OvershootAnim 返回小型确认回弹动画（勾选/开关圆钮/徽标）。
func OvershootAnim() ui.Animation {
	return ui.Animation{
		Duration: DurationSmall,
		Ease:     EaseOvershoot,
	}
}

// PressScale 根据按下态平滑缩放按钮或图标按钮（text=0.97 / icon=0.92）。
func PressScale(el ui.Element, pressed bool, target float32) float32 {
	want := float32(1)
	if pressed {
		want = target
	}
	return el.AnimateWith("sn-press", want, DurationInstant, EaseOut)
}
