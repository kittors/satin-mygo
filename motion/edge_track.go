package motion

import (
	"math"
	"time"
)

// EdgeTrack 实现 Satin core.js（09 号 §2.1 模式 g）的双沿差速液态指示器：
// 前缘以 EaseOutStrong（230ms + 40ms*k）率先伸向目标边缘，后缘延迟 45ms 后以 EaseInOut（300ms + 40ms*k）跟上收拢；
// 可选在最后 150ms 产生 6% 轻压弹性（scaleY = 1 - sin(q*π)*0.06），并支持飞行途中再次点击无缝打断续接。
// 完全基于外部帧时钟（ui.Context.Now / ui.Painter.Now）独立推进，免疫深浅色主题切换当帧 DisableAnimations 的误杀。
type EdgeTrack struct {
	inited   bool
	active   bool
	squashOn bool
	lastIdx  int
	from     [2]float32 // 起始 [left, right] 像素（相对容器左缘）
	target   [2]float32 // 目标 [left, right] 像素
	lead     int        // 1 表示向右（右缘先走），0 表示向左（左缘先走）
	startAt  time.Time
	leadMS   float64
	lagMS    float64
	trailMS  float64
	settleMS float64
	totalMS  float64
}

// Snap 立即定位到目标区间（首次布局、减少动态效果或窗口尺寸变更后使用）。
func (e *EdgeTrack) Snap(idx int, left, right float32) {
	e.inited = true
	e.active = false
	e.lastIdx = idx
	e.from = [2]float32{left, right}
	e.target = [2]float32{left, right}
}

// Sync 将滑块同步到当前选中项 idx 与目标像素区间 [left, right]：
//   - 首次调用或 reduced=true 时直接落定无首帧跳动；
//   - 选中项变化时按 Satin edgeFrames 公式启动双沿差速动画（中途打断则从当前实时左右缘无缝续接）；
//   - 同一选中项下仅容器尺寸微调时，静止态直接贴合，运动态平滑更新终值。
func (e *EdgeTrack) Sync(now time.Time, idx int, left, right float32, reduced, squash bool) {
	if right <= left {
		return
	}
	e.squashOn = squash
	if !e.inited || reduced {
		e.Snap(idx, left, right)
		return
	}
	if idx == e.lastIdx {
		if !e.active {
			e.from = [2]float32{left, right}
			e.target = [2]float32{left, right}
		} else {
			e.target = [2]float32{left, right}
		}
		return
	}

	// 计算当前实时左右缘作为新起点（打断无缝续接）
	curL, curR, _, _ := e.Sample(now)
	prevIdx := e.lastIdx
	e.lastIdx = idx
	e.from = [2]float32{curL, curR}
	e.target = [2]float32{left, right}
	if left > curL || (left == curL && right > curR) {
		e.lead = 1
	} else {
		e.lead = 0
	}
	span := idx - prevIdx
	if span < 0 {
		span = -span
	}
	k := float64(max(0, span-1))
	e.leadMS = 230 + 40*k
	e.lagMS = 45
	e.trailMS = 300 + 40*k
	e.settleMS = 150
	if squash {
		e.totalMS = e.trailMS - 70 + e.settleMS
	} else {
		e.totalMS = e.trailMS
	}
	e.startAt = now
	e.active = true
}

// Sample 计算时刻 now 的滑块左右像素坐标 [left, right]、纵轴轻压比例 scaleY 以及是否仍在运动中。
func (e *EdgeTrack) Sample(now time.Time) (left, right, scaleY float32, moving bool) {
	if !e.inited {
		return 0, 0, 1, false
	}
	if !e.active {
		return e.target[0], e.target[1], 1, false
	}
	elapsed := float64(now.Sub(e.startAt)) / float64(time.Millisecond)
	if elapsed < 0 {
		elapsed = 0
	}
	if elapsed >= e.totalMS {
		e.active = false
		e.from = e.target
		return e.target[0], e.target[1], 1, false
	}

	clamp := func(x float64) float32 {
		if x <= 0 {
			return 0
		}
		if x >= 1 {
			return 1
		}
		return float32(x)
	}

	leadK := EaseOutStrong(clamp(elapsed / e.leadMS))
	trailK := EaseInOut(clamp((elapsed - e.lagMS) / (e.trailMS - e.lagMS)))

	var pos [2]float32
	pos[e.lead] = e.from[e.lead] + (e.target[e.lead]-e.from[e.lead])*leadK
	pos[1-e.lead] = e.from[1-e.lead] + (e.target[1-e.lead]-e.from[1-e.lead])*trailK
	if pos[1] < pos[0] {
		pos[0], pos[1] = pos[1], pos[0]
	}

	sy := float32(1)
	if e.squashOn {
		q := (elapsed - (e.trailMS - 70)) / e.settleMS
		if q > 0 && q < 1 {
			sy = float32(1 - math.Sin(q*math.Pi)*0.06)
		}
	}
	return pos[0], pos[1], sy, true
}

// ShakeTracker 实现 Satin form.css .sn-shake（360ms EaseOut：-5/+4/-3/+2/0）
// 与 input.css .sn-nudge（320ms EaseOut：-3/+3/-2/0）水平轻抖反馈。
type ShakeTracker struct {
	active  bool
	gentle  bool // false = .sn-shake（报错轻抖），true = .sn-nudge（重复/边界轻晃）
	startAt time.Time
}

// Trigger 启动一次水平轻抖动画（gentle=false 为表单报错抖动，gentle=true 为重复标签/边界轻晃）。
func (s *ShakeTracker) Trigger(now time.Time, gentle bool) {
	s.active = true
	s.gentle = gentle
	s.startAt = now
}

// Sample 返回时刻 now 的水平偏移像素 dx 与是否仍在运动中。
func (s *ShakeTracker) Sample(now time.Time) (dx float32, moving bool) {
	if !s.active {
		return 0, false
	}
	durMS := 360.0
	if s.gentle {
		durMS = 320.0
	}
	elapsed := float64(now.Sub(s.startAt)) / float64(time.Millisecond)
	if elapsed < 0 {
		elapsed = 0
	}
	if elapsed >= durMS {
		s.active = false
		return 0, false
	}
	p := float64(EaseOut(float32(elapsed / durMS)))
	if s.gentle {
		return sampleKeyframes(p, [][2]float64{
			{0.00, 0},
			{0.20, -3},
			{0.45, 3},
			{0.70, -2},
			{1.00, 0},
		}), true
	}
	return sampleKeyframes(p, [][2]float64{
		{0.00, 0},
		{0.20, -5},
		{0.40, 4},
		{0.60, -3},
		{0.80, 2},
		{1.00, 0},
	}), true
}

// NudgeTracker 实现 Satin overlay.js 弹窗点背景「轻轻顶一下」微动效（260ms EaseOutStrong：scale 1 → 1.016 → 1）。
type NudgeTracker struct {
	active  bool
	startAt time.Time
}

// Trigger 触发一次弹窗轻顶微弹反馈。
func (n *NudgeTracker) Trigger(now time.Time) {
	n.active = true
	n.startAt = now
}

// Sample 返回时刻 now 的缩放倍率与是否仍在运动中。
func (n *NudgeTracker) Sample(now time.Time) (scale float32, moving bool) {
	if !n.active {
		return 1, false
	}
	const durMS = 260.0
	elapsed := float64(now.Sub(n.startAt)) / float64(time.Millisecond)
	if elapsed < 0 {
		elapsed = 0
	}
	if elapsed >= durMS {
		n.active = false
		return 1, false
	}
	p := float64(EaseOutStrong(float32(elapsed / durMS)))
	return sampleKeyframes(p, [][2]float64{
		{0.00, 1.000},
		{0.35, 1.016},
		{1.00, 1.000},
	}), true
}

func sampleKeyframes(p float64, pts [][2]float64) float32 {
	if len(pts) == 0 {
		return 0
	}
	if p <= pts[0][0] {
		return float32(pts[0][1])
	}
	for i := 1; i < len(pts); i++ {
		if p <= pts[i][0] {
			t0, v0 := pts[i-1][0], pts[i-1][1]
			t1, v1 := pts[i][0], pts[i][1]
			if t1 <= t0 {
				return float32(v1)
			}
			k := (p - t0) / (t1 - t0)
			return float32(v0 + (v1-v0)*k)
		}
	}
	return float32(pts[len(pts)-1][1])
}
