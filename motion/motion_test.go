package motion_test

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kittors/satin-mygo/motion"
)

func TestCurvesEndpointsAndShape(t *testing.T) {
	curves := map[string]func(float32) float32{
		"Linear":    motion.EaseLinear,
		"Out":       motion.EaseOut,
		"OutStrong": motion.EaseOutStrong,
		"In":        motion.EaseIn,
		"InOut":     motion.EaseInOut,
		"Overshoot": motion.EaseOvershoot,
		"Open":      motion.EaseOpen,
		"Spring":    motion.EaseSpring,
	}
	for name, fn := range curves {
		if fn == nil {
			t.Fatalf("曲线 %s 为 nil", name)
		}
		if y0 := fn(0); math.Abs(float64(y0)) > 1e-4 {
			t.Errorf("%s(0) = %v, 应为 0", name, y0)
		}
		if y1 := fn(1); math.Abs(float64(y1-1)) > 1e-4 {
			t.Errorf("%s(1) = %v, 应为 1", name, y1)
		}
	}
	// OutStrong 在 0.5 处应明显快于线性 (> 0.8)
	if v := motion.EaseOutStrong(0.5); v < 0.8 {
		t.Errorf("EaseOutStrong(0.5) = %v, 应 > 0.8", v)
	}
	// Overshoot 应出现 > 1 的轻微过冲
	peak := float32(0)
	for i := 0; i <= 20; i++ {
		if y := motion.EaseOvershoot(float32(i) / 20); y > peak {
			peak = y
		}
	}
	if peak <= 1.05 {
		t.Errorf("EaseOvershoot 峰值 %v 未产生过冲", peak)
	}
	// Spring 峰值约 1.09
	spPeak := float32(0)
	for i := 0; i <= 40; i++ {
		if y := motion.EaseSpring(float32(i) / 40); y > spPeak {
			spPeak = y
		}
	}
	if spPeak < 1.08 {
		t.Errorf("EaseSpring 峰值 %v 应 >= 1.08", spPeak)
	}
}

func TestReducedOutsideAndInsideWindow(t *testing.T) {
	if motion.Reduced() {
		t.Fatalf("无窗口上下文时 Reduced() 应安全返回 false")
	}
	var got bool
	tt := ui.NewTester(func() {
		ui.Box().Style(s.Dynamic(func() s.Attr {
			got = motion.Reduced()
			return s.Attr{}
		}))
	}, 200, 100)
	tt.Frame()
	if got {
		t.Fatalf("默认应为 false")
	}
	tt.SetReduceMotion(true)
	tt.Frame()
	if !got {
		t.Fatalf("开启 ReduceMotion 后 Reduced() 应返回 true")
	}
}

func TestPresetsAndStripColorLag(t *testing.T) {
	// 所有 1.0 主预设均可在真实元素上无 panic 组合
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			ui.Box().Style(motion.HoverColors())
			ui.Box().Style(motion.ButtonTransition(), motion.PressScaleState(0.97))
			ui.Box().Style(motion.FieldFocus())
			ui.Box().Style(motion.BackdropFade())
			ui.Box().Style(motion.SmallFade())
			ui.Box().Style(motion.Toast())
			ui.Box().Style(motion.Popover())
			ui.Box().Style(motion.Tooltip())
			ui.Box().Style(motion.Dialog())
			ui.Box().Style(motion.CmdK())
			ui.Box().Style(motion.Drawer(false))
			ui.Box().Style(motion.Drawer(true))
			ui.Box().Style(motion.Collapse())
			ui.Box().Style(motion.TagPop())
			ui.Box().Style(motion.Stagger(2))
			ui.Box().Style(motion.PressScale(0.92))
			ui.Box().Style(motion.SanitizeSpec(motion.HoverColorsSpec(), true))
			ui.Box().Style(motion.SanitizeSpec(motion.DialogSpec(), true))
		})
	}, 300, 300)
	tt.Frame()
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("预设不应触发未追踪读取: %v", u)
	}

	// 验证 StripColorLag 对“全未勾选”默认 Transition 会显式保留非颜色绘制属性
	stripped := motion.StripColorLag(ui.Transition{Animation: motion.SpringAnim()})
	if stripped.Colors || stripped.Shadow {
		t.Fatalf("StripColorLag 应关闭 Colors 与 Shadow")
	}
	if !stripped.Opacity || !stripped.Pose || !stripped.Radius || !stripped.ClipInset {
		t.Fatalf("StripColorLag 应对零标志位 Transition 显式保留非颜色绘制属性: %+v", stripped)
	}

	// 验证纯颜色规格剥离后无非颜色运动，Dialog 剥离后仍保留 Pose/Opacity
	if motion.HasNonColorMotion(motion.HoverColorsSpec().WithoutColorLag().Transition) {
		t.Fatalf("HoverColorsSpec 剥离颜色后不应残留非颜色过渡")
	}
	dlg := motion.DialogSpec().WithoutColorLag()
	if dlg.Transition.Colors || !dlg.Transition.Pose || !dlg.Transition.Opacity {
		t.Fatalf("DialogSpec 剥离颜色后应保留 Pose/Opacity: %+v", dlg.Transition)
	}
}
