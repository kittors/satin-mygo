package motion_test

import (
	"math"
	"testing"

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
