package satin

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/kittors/satin-mygo/icons"
	"github.com/kittors/satin-mygo/motion"
	"github.com/kittors/satin-mygo/theme"
)

// Checkbox 复选框（对齐 Web form.css：16×16、4px 圆角、1px 细边、13px 字号、勾选过冲回弹动画）。
func Checkbox(c *ui.Context, checked *bool, label string, disabled ...bool) ui.Element {
	tok := theme.Of(c)
	off := len(disabled) > 0 && disabled[0]
	on := checked != nil && *checked

	cb := ui.CheckboxBase(c, checked).
		Disabled(off).
		AlignItems(ui.Center).
		Gap(8).
		Cursor(ui.CursorPointer)
	if off {
		cb = cb.Cursor(ui.CursorNotAllowed).Opacity(0.45)
	}

	cb.Children(func() {
		bg := tok.FieldBg
		border := tok.TextTertiary
		if on {
			bg, border = tok.Accent, tok.Accent
		} else if cb.Hovered() && !off {
			border = tok.TextSecondary
		}
		box := ui.Box(c).
			Size(16, 16).
			Radius(tok.Radii.XS).
			Background(bg).
			Border(1, border).
			Center().
			Shrink(0).
			Transition(motion.HoverColors())
		box.Children(func() {
			s := box.AnimateTo("sn-chk", boolF(on), motion.OvershootAnim())
			if s > 0.05 {
				ui.Box(c).Scale(s, s).Opacity(min(1, s)).Children(func() {
					icons.View(c, icons.Check, 11, tok.TextOnAccent)
				})
			}
		})
		if label != "" {
			ui.Text(c, label).FontSize(tok.Type.Small).TextColor(tok.TextPrimary).SingleLine()
		}
	})
	return cb
}

// CheckboxTri 三态复选框（未选 / 已选 / 半选，对齐 Web form.css 16×16 规范，常用于表格全选框）。
func CheckboxTri(c *ui.Context, state *ui.CheckState, label string) ui.Element {
	tok := theme.Of(c)
	st := ui.CheckOff
	if state != nil {
		st = *state
	}
	cb := ui.CheckboxStateBase(c, state).AlignItems(ui.Center).Gap(8).Cursor(ui.CursorPointer)
	cb.Children(func() {
		active := st != ui.CheckOff
		bg, border := tok.FieldBg, tok.TextTertiary
		if active {
			bg, border = tok.Accent, tok.Accent
		} else if cb.Hovered() {
			border = tok.TextSecondary
		}
		ui.Box(c).
			Size(16, 16).
			Radius(tok.Radii.XS).
			Background(bg).
			Border(1, border).
			Center().
			Shrink(0).
			Transition(motion.HoverColors()).
			Children(func() {
				if st == ui.CheckOn {
					icons.View(c, icons.Check, 11, tok.TextOnAccent)
				} else if st == ui.CheckMixed {
					ui.Box(c).Size(8, 1.5).Radius(1).Background(tok.TextOnAccent)
				}
			})
		if label != "" {
			ui.Text(c, label).FontSize(tok.Type.Small).TextColor(tok.TextPrimary).SingleLine()
		}
	})
	return cb
}

// Radio 单选框（对齐 Web form.css：16×16 圆形，选中为实心主色圆 + 中心 6px 过冲弹出反白圆点）。
func Radio[T comparable](c *ui.Context, selected *T, value T, label string, disabled ...bool) ui.Element {
	tok := theme.Of(c)
	off := len(disabled) > 0 && disabled[0]
	on := selected != nil && *selected == value

	rb := ui.RadioBase(c, selected, value).
		Disabled(off).
		AlignItems(ui.Center).
		Gap(8).
		Cursor(ui.CursorPointer)
	if off {
		rb = rb.Cursor(ui.CursorNotAllowed).Opacity(0.45)
	}
	rb.Children(func() {
		bg := tok.FieldBg
		border := tok.TextTertiary
		if on {
			bg, border = tok.Accent, tok.Accent
		} else if rb.Hovered() && !off {
			border = tok.TextSecondary
		}
		ring := ui.Box(c).
			Size(16, 16).
			Radius(8).
			Background(bg).
			Border(1, border).
			Center().
			Shrink(0).
			Transition(motion.HoverColors())
		ring.Children(func() {
			s := ring.AnimateTo("sn-rad", boolF(on), motion.OvershootAnim())
			if s > 0.05 {
				ui.Box(c).Size(6, 6).Radius(3).Background(tok.TextOnAccent).Scale(s, s)
			}
		})
		if label != "" {
			ui.Text(c, label).FontSize(tok.Type.Small).TextColor(tok.TextPrimary).SingleLine()
		}
	})
	return rb
}

// Switch 拨动开关（严格对齐 Satin form.css .sn-switch：
// 36×20 胶囊轨道 200ms 过渡 + 16×16 圆钮 260ms EaseOvershoot 弹动 + 按下 160ms 横向拉长至 20px + GPU 真高斯柔影）。
func Switch(c *ui.Context, on *bool, label string, disabled ...bool) ui.Element {
	tok := theme.Of(c)
	off := len(disabled) > 0 && disabled[0]
	active := on != nil && *on

	sw := ui.SwitchBase(c, on).
		Disabled(off).
		AlignItems(ui.Center).
		Gap(10).
		Cursor(ui.CursorPointer)
	if off {
		sw = sw.Cursor(ui.CursorNotAllowed).Opacity(0.4)
	}
	sw.Children(func() {
		trackBg := tok.FillActive
		if active {
			trackBg = tok.Accent
		}
		knobColor := ui.RGB(255, 255, 255)
		knobShadow := ui.RGBA(0, 0, 0, 0.25)
		knobLine := ui.RGBA(0, 0, 0, 0.06)
		if tok.Dark && active {
			accLuma := (0.299*float64(tok.Accent.R) + 0.587*float64(tok.Accent.G) + 0.114*float64(tok.Accent.B)) / 255.0
			if accLuma > 0.72 {
				knobColor = ui.Hex("#1c1c1e")
				knobShadow = ui.RGBA(0, 0, 0, 0.40)
				knobLine = ui.Transparent
			}
		}
		track := ui.Box(c).
			Size(36, 20).
			Radius(10).
			Background(trackBg).
			Border(1, tok.LineSubtle).
			Shrink(0).
			Transition(ui.ElementTransition{
				Duration: 200 * time.Millisecond,
				Ease:     motion.EaseOut,
				Colors:   true,
			})
		pos := track.AnimateTo("sn-sw", boolF(active), motion.SwitchOvershootAnim())
		stretch := track.AnimateWith("sn-sw-p", boolF(!off && sw.Pressed()), 160*time.Millisecond, motion.EaseOut)
		if motion.Reduced(c) {
			pos = boolF(active)
			stretch = 0
		}
		track.Draw(func(pt *ui.Painter, r ui.Rect) {
			d := float32(16)
			w := d + 4*stretch
			x := r.X + 2 + (r.W-w-4)*pos
			y := r.Y + (r.H-d)/2
			kr := ui.Rect{X: x, Y: y, W: w, H: d}
			pt.Shadow(kr, d/2, 0, 1, 2, 0, knobShadow)
			pt.Fill(kr, knobColor, d/2)
			if knobLine.A > 0 {
				pt.Stroke(kr, knobLine, d/2, 0.5)
			}
		})
		if label != "" {
			ui.Text(c, label).FontSize(tok.Type.Small).TextColor(tok.TextPrimary).SingleLine()
		}
	})
	return sw
}

// Segmented 分段控件（严格对齐 Satin form.css .sn-seg + core.js initSeg：
// 32px 高、默认胶囊圆角、双沿差速液态拉伸 + 落定 6% 轻压弹性滑块 .sn-thumb + GPU 真高斯柔和阴影）。
func Segmented(c *ui.Context, selected *int, labels ...string) ui.Element {
	return renderSegmented(c, selected, false, SizeMD, labels...)
}

// SegmentedFull 撑满父容器宽度的等分胶囊分段控件（内置 Satin 双沿差速液态滑块，免疫深浅色主题切换瞬断）。
func SegmentedFull(c *ui.Context, selected *int, labels ...string) ui.Element {
	return renderSegmented(c, selected, true, SizeMD, labels...)
}

// SegmentedIconItem 图标分段控件单项定义（如视图模式：瀑布流 / 规整网格 / 紧凑列表）。
type SegmentedIconItem struct {
	Icon     icons.Def
	Label    string // 无障碍与悬停提示文案
	Shortcut string
}

type segIconState struct {
	edge motion.EdgeTrack
}

// SegmentedIcons 紧凑图标分段切换器（对齐 Satin form.css .sn-seg + core.js 双沿液态滑块与提示，适用于工具栏视图切换）。
func SegmentedIcons(c *ui.Context, selected *int, items []SegmentedIconItem, size ...Size) ui.Element {
	if len(items) == 0 {
		return ui.Element{}
	}
	tok := theme.Of(c)
	sz := SizeMD
	if len(size) > 0 {
		sz = size[0]
	}
	h := float32(32)
	cellW := float32(32)
	icSz := float32(15)
	outerR := tok.Radii.Button
	if sz == SizeSM {
		h, cellW, icSz = 28, 28, 14
		outerR = theme.InnerRadius(tok.Radii.Button, 2)
	}
	innerR := theme.InnerRadius(outerR, 2)

	cur := 0
	if selected != nil {
		cur = *selected
	}
	if cur < 0 {
		cur = 0
	}
	if cur >= len(items) {
		cur = len(items) - 1
	}

	parts := ui.SegmentedBase(c, selected, len(items))
	track := parts.Track.
		Height(h).
		Padding(2).
		Gap(2).
		Radius(outerR).
		Background(tok.FillActive).
		Shrink(0)

	st := ui.Local(track, "sn-segi-edge", func() segIconState {
		return segIconState{}
	})
	reduced := motion.Reduced(c)
	dark := tok.Dark
	thumbBg := tok.Raised
	if dark {
		thumbBg = ui.Hex("#3a3a3c")
	}

	count := len(items)
	const pad float32 = 2
	const gap float32 = 2
	// 基于已知等宽格提前驱动 EdgeTrack，确保点击当帧 0 延迟起跑
	targetL := pad + float32(cur)*(cellW+gap)
	targetR := targetL + cellW
	st.edge.Sync(c.Now(), cur, targetL, targetR, reduced, true)

	track.Draw(func(pt *ui.Painter, r ui.Rect) {
		avail := r.W - pad*2 - float32(count-1)*gap
		if avail <= 0 {
			return
		}
		segW := avail / float32(count)
		tL := pad + float32(cur)*(segW+gap)
		tR := tL + segW
		now := pt.Now()
		st.edge.Sync(now, cur, tL, tR, reduced, true)
		l, ri, sy, moving := st.edge.Sample(now)
		if moving {
			pt.AnimationFrame()
		}
		paintSatinThumb(pt, r.X+l, r.Y+pad, ri-l, r.H-pad*2, sy, innerR, dark, thumbBg)
	})

	track.Children(func() {
		for i, it := range items {
			on := i == cur
			seg := parts.Segment(i).
				Width(cellW).
				FillHeight().
				Center().
				Label(it.Label).
				Radius(innerR).
				Cursor(ui.CursorPointer).
				Transition(motion.HoverColors())
			fg := tok.TextSecondary
			if on || seg.Hovered() {
				fg = tok.TextPrimary
			}
			seg.Children(func() {
				icons.View(c, it.Icon, icSz, fg)
			})
			if it.Label != "" {
				Tooltip(c, seg, it.Label, it.Shortcut)
			}
		}
	})
	return track
}

// paintSatinThumb 按 Satin form.css:175-177 精准绘制滑块：
// 使用 GPU 真实高斯阴影（0 1px 2px rgba(0,0,0,.08)）与极轻发丝微边，彻底告别死板偏移黑底块，并支持落定纵轴轻压 sy。
func paintSatinThumb(pt *ui.Painter, x, y, w, h, sy, innerR float32, dark bool, thumbBg ui.Color) {
	if w <= 1 || h <= 1 {
		return
	}
	if sy > 0 && sy < 1 {
		cy := y + h/2
		h = h * sy
		y = cy - h/2
	}
	rad := min(innerR, h/2)
	rect := ui.Rect{X: x, Y: y, W: w, H: h}
	if dark {
		pt.Shadow(rect, rad, 0, 1, 2.5, 0, ui.RGBA(0, 0, 0, 0.48))
		pt.Fill(rect, thumbBg, rad)
		pt.Stroke(rect, ui.RGBA(255, 255, 255, 0.08), rad, 0.5)
	} else {
		pt.Shadow(rect, rad, 0, 1, 2.5, 0, ui.RGBA(0, 0, 0, 0.09))
		pt.Shadow(rect, rad, 0, 0, 0.5, 0.5, ui.RGBA(0, 0, 0, 0.04))
		pt.Fill(rect, thumbBg, rad)
	}
}

type segSpan struct {
	x float32
	w float32
}

type segThumbState struct {
	trackX float32
	spans  []segSpan
	ready  bool
	edge   motion.EdgeTrack
}

func renderSegmented(c *ui.Context, selected *int, full bool, sz Size, labels ...string) ui.Element {
	tok := theme.Of(c)
	h := float32(32)
	outerR := tok.Radii.Button
	if sz == SizeSM {
		h = 28
		outerR = theme.InnerRadius(tok.Radii.Button, 2)
	}
	innerR := theme.InnerRadius(outerR, 2)
	cur := 0
	if selected != nil {
		cur = *selected
	}
	if cur < 0 {
		cur = 0
	}
	if len(labels) > 0 && cur >= len(labels) {
		cur = len(labels) - 1
	}

	parts := ui.SegmentedBase(c, selected, len(labels))
	track := parts.Track.
		Height(h).
		Padding(2).
		Gap(2).
		Radius(outerR).
		Background(tok.FillActive).
		Shrink(0)
	if full {
		track = track.FillWidth()
	} else {
		track = track.AlignSelf(ui.Start)
	}

	st := ui.Local(track, "sn-seg-thumb", func() segThumbState {
		return segThumbState{}
	})
	if len(st.spans) != len(labels) {
		st.spans = make([]segSpan, len(labels))
		st.ready = false
		st.edge = motion.EdgeTrack{}
	}

	reduced := motion.Reduced(c)
	dark := tok.Dark
	thumbBg := tok.Raised
	if dark {
		thumbBg = ui.Hex("#3a3a3c")
	}

	// 若上一帧已测得各分段实际区间，在构建期即同步 EdgeTrack（零帧延迟、且免疫深浅切换 DisableAnimations）
	if st.ready && cur >= 0 && cur < len(st.spans) && st.spans[cur].w > 1 {
		sp := st.spans[cur]
		st.edge.Sync(c.Now(), cur, sp.x, sp.x+sp.w, reduced, true)
	}

	track.Draw(func(pt *ui.Painter, r ui.Rect) {
		st.trackX = r.X
		if !st.ready || cur < 0 || cur >= len(st.spans) || st.spans[cur].w <= 1 {
			// 等宽 SegmentedFull 在首帧即可由容器宽度精确算出各格区间，首帧不闪跳且不依赖子项回绘
			if full && len(labels) > 0 {
				const pad float32 = 2
				const gap float32 = 2
				avail := r.W - pad*2 - float32(len(labels)-1)*gap
				if avail > 0 {
					segW := avail / float32(len(labels))
					for i := range st.spans {
						st.spans[i] = segSpan{x: pad + float32(i)*(segW+gap), w: segW}
					}
					st.ready = true
				}
			}
		}
		if st.ready && cur >= 0 && cur < len(st.spans) && st.spans[cur].w > 1 {
			now := pt.Now()
			sp := st.spans[cur]
			st.edge.Sync(now, cur, sp.x, sp.x+sp.w, reduced, true)
			l, ri, sy, moving := st.edge.Sample(now)
			if moving {
				pt.AnimationFrame()
			}
			paintSatinThumb(pt, r.X+l, r.Y+2, ri-l, r.H-4, sy, innerR, dark, thumbBg)
		}
	})

	track.Children(func() {
		for i, lbl := range labels {
			idx := i
			on := idx == cur
			seg := parts.Segment(idx).
				FillHeight().
				Padding(0, 14).
				Center().
				Radius(innerR).
				Cursor(ui.CursorPointer).
				Transition(motion.HoverColors())
			if full {
				seg = seg.Grow(1).Basis(0).MinWidth(0)
			}
			fg := tok.TextSecondary
			if on || seg.Hovered() {
				fg = tok.TextPrimary
			}
			seg.Draw(func(pt *ui.Painter, r ui.Rect) {
				if idx < len(st.spans) {
					wasReady := st.ready
					st.spans[idx] = segSpan{x: r.X - st.trackX, w: r.W}
					if idx == len(st.spans)-1 {
						st.ready = true
					}
					// 非等宽首帧尚未拿到 spans 时原地绘制激活白胶囊，零首帧空缺
					if on && !wasReady && !full {
						paintSatinThumb(pt, r.X, r.Y, r.W, r.H, 1, innerR, dark, thumbBg)
					}
				}
			})
			seg.Children(func() {
				// 字重始终 500，严格避免横排选中改字重造成文字宽跳动
				ui.Text(c, lbl).FontSize(tok.Type.Caption).FontWeight(500).TextColor(fg).SingleLine()
			})
		}
	})
	return track
}

// SliderOptions 滑块配置。
type SliderOptions struct {
	Min       float64
	Max       float64
	Step      float64
	ShowValue bool
	Format    string
	Disabled  bool
}

// Slider 水平滑块（基于 SliderBase，支持拖拽与键盘方向键/Home/End，悬停 1.12× / 拖动 1.25× 圆钮微动效与 GPU 柔和投影）。
func Slider(c *ui.Context, value *float64, opts ...SliderOptions) ui.Element {
	tok := theme.Of(c)
	var o SliderOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	if o.Max <= o.Min {
		o.Min, o.Max = 0, 100
	}
	val := o.Min
	if value != nil {
		val = *value
	}

	row := ui.Row(c).AlignItems(ui.Center).Gap(10)
	row.Children(func() {
		s := ui.SliderBase(c, value, o.Min, o.Max).
			Grow(1).
			Height(24).
			PaddingX(9).
			Disabled(o.Disabled).
			Cursor(ui.CursorPointer)
		if o.Step > 0 {
			s = s.Step(o.Step)
		}
		if o.Disabled {
			s = s.Cursor(ui.CursorNotAllowed).Opacity(0.55)
		}

		ratio := float32((val - o.Min) / (o.Max - o.Min))
		if ratio < 0 {
			ratio = 0
		}
		if ratio > 1 {
			ratio = 1
		}
		targetScale := float32(1.0)
		if !o.Disabled && s.Pressed() {
			targetScale = 1.25
		} else if !o.Disabled && s.Hovered() {
			targetScale = 1.12
		}
		knobScale := s.AnimateWith("sn-sl-s", targetScale, 160*time.Millisecond, motion.EaseOut)
		if motion.Reduced(c) {
			knobScale = targetScale
		}
		trackColor := tok.FillActive
		activeColor := tok.Accent
		thumbFill := ui.RGB(255, 255, 255)
		thumbShadow := ui.RGBA(0, 0, 0, 0.28)
		thumbBorder := ui.RGBA(0, 0, 0, 0.08)

		s.Draw(func(pt *ui.Painter, r ui.Rect) {
			pad := float32(9)
			tw := max(float32(1), r.W-2*pad)
			ty := r.Y + r.H/2 - 2
			pt.Fill(ui.Rect{X: r.X + pad, Y: ty, W: tw, H: 4}, trackColor, 2)
			pt.Fill(ui.Rect{X: r.X + pad, Y: ty, W: tw * ratio, H: 4}, activeColor, 2)
			d := 16 * knobScale
			cx := r.X + pad + tw*ratio
			cy := r.Y + r.H/2
			kr := ui.Rect{X: cx - d/2, Y: cy - d/2, W: d, H: d}
			pt.Shadow(kr, d/2, 0, 1, 3, 0, thumbShadow)
			pt.Fill(kr, thumbFill, d/2)
			pt.Stroke(kr, thumbBorder, d/2, 0.5)
		})

		if o.ShowValue {
			f := o.Format
			if f == "" {
				f = "%.0f"
			}
			ui.Text(c, fmt.Sprintf(f, math.Round(val*100)/100)).
				FontSize(tok.Type.Caption).
				FontFeatures("tnum").
				TextColor(tok.TextSecondary).
				MinWidth(32).
				SingleLine()
		}
	})
	return row
}

func boolF(b bool) float32 {
	if b {
		return 1
	}
	return 0
}
