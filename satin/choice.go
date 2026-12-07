package satin

import (
	"fmt"
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kittors/satin-mygo/icons"
	"github.com/kittors/satin-mygo/motion"
	"github.com/kittors/satin-mygo/theme"
)

// Checkbox 复选框（对齐 Web form.css：16×16、4px 圆角、1px 细边、13px 字号、勾选过冲回弹动画）。
func Checkbox(checked *ui.Signal[bool], label string, disabled ...bool) ui.Element {
	off := len(disabled) > 0 && disabled[0]
	hovered := ui.NewSignal(false)

	attrs := []s.Attr{s.Align(s.Center), s.Gap(8)}
	if off {
		attrs = append(attrs, s.Cursor(s.CursorNotAllowed), s.Opacity(0.45))
	} else {
		attrs = append(attrs, s.Cursor(s.CursorPointer))
	}
	cb := ui.CheckboxBase(checked).Disabled(off).Style(attrs...)
	if !off {
		cb.OnHover(func(in bool) { hovered.Set(in) })
	}

	checkScale := ui.AnimateTo(func() float32 {
		return boolF(checked != nil && checked.Get())
	}, motion.OvershootAnim())

	cb.Children(func() {
		ui.Box().Style(
			s.Width(16), s.Height(16), s.BorderWidth(1),
			s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
			motion.HoverColors(),
			theme.Style(func(tok *theme.Tokens) s.Attr {
				on := checked != nil && checked.Get()
				bg, border := tok.FieldBg, tok.TextTertiary
				if on {
					bg, border = tok.Accent, tok.Accent
				} else if hovered.Get() && !off {
					border = tok.TextSecondary
				}
				return s.Of(s.Radius(tok.Radii.XS), s.Background(bg), s.BorderColor(border), s.TextColor(tok.TextOnAccent))
			}),
		).Children(func() {
			ui.Box().Style(
				s.Align(s.Center), s.Justify(s.Center),
				ui.LivePose(ui.AnimatedPose{Scale: checkScale}),
				ui.LiveOpacity(func() float32 { return min(float32(1), max(float32(0), checkScale.Get())) }),
			).Children(func() {
				icons.View(icons.Check, 11)
			})
		})
		if label != "" {
			ui.Text(label).Style(
				s.SingleLine(true),
				theme.Style(func(tok *theme.Tokens) s.Attr {
					return s.Of(s.FontSize(tok.Type.Small), s.TextColor(tok.TextPrimary))
				}),
			)
		}
	})
	return cb
}

// CheckboxTri 三态复选框（未选 / 已选 / 半选，对齐 Web form.css 16×16 规范，常用于表格全选框）。
func CheckboxTri(state *ui.Signal[ui.CheckState], label string) ui.Element {
	hovered := ui.NewSignal(false)
	cb := ui.CheckboxStateBase(state).
		Style(s.Align(s.Center), s.Gap(8), s.Cursor(s.CursorPointer)).
		OnHover(func(in bool) { hovered.Set(in) })

	curState := func() ui.CheckState {
		if state == nil {
			return ui.CheckOff
		}
		return state.Get()
	}

	cb.Children(func() {
		ui.Box().Style(
			s.Width(16), s.Height(16), s.BorderWidth(1),
			s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
			motion.HoverColors(),
			theme.Style(func(tok *theme.Tokens) s.Attr {
				st := curState()
				bg, border := tok.FieldBg, tok.TextTertiary
				if st != ui.CheckOff {
					bg, border = tok.Accent, tok.Accent
				} else if hovered.Get() {
					border = tok.TextSecondary
				}
				return s.Of(s.Radius(tok.Radii.XS), s.Background(bg), s.BorderColor(border), s.TextColor(tok.TextOnAccent))
			}),
		).Children(func() {
			ui.DynamicOn(curState, func(st ui.CheckState) {
				if st == ui.CheckOn {
					icons.View(icons.Check, 11)
				} else if st == ui.CheckMixed {
					ui.Box().Style(
						s.Width(8), s.Height(1.5), s.Radius(1),
						theme.Style(func(tok *theme.Tokens) s.Attr { return s.Background(tok.TextOnAccent) }),
					)
				}
			})
		})
		if label != "" {
			ui.Text(label).Style(
				s.SingleLine(true),
				theme.Style(func(tok *theme.Tokens) s.Attr {
					return s.Of(s.FontSize(tok.Type.Small), s.TextColor(tok.TextPrimary))
				}),
			)
		}
	})
	return cb
}

// Radio 单选框（对齐 Web form.css：16×16 圆形，选中为实心主色圆 + 中心 6px 过冲弹出反白圆点）。
func Radio[T comparable](selected *ui.Signal[T], value T, label string, disabled ...bool) ui.Element {
	off := len(disabled) > 0 && disabled[0]
	hovered := ui.NewSignal(false)

	attrs := []s.Attr{s.Align(s.Center), s.Gap(8)}
	if off {
		attrs = append(attrs, s.Cursor(s.CursorNotAllowed), s.Opacity(0.45))
	} else {
		attrs = append(attrs, s.Cursor(s.CursorPointer))
	}
	rb := ui.RadioBase(selected, value).Disabled(off).Style(attrs...)
	if !off {
		rb.OnHover(func(in bool) { hovered.Set(in) })
	}

	isOn := func() bool {
		return selected != nil && selected.Get() == value
	}
	dotScale := ui.AnimateTo(func() float32 {
		return boolF(isOn())
	}, motion.OvershootAnim())

	rb.Children(func() {
		ui.Box().Style(
			s.Width(16), s.Height(16), s.Radius(8), s.BorderWidth(1),
			s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
			motion.HoverColors(),
			theme.Style(func(tok *theme.Tokens) s.Attr {
				bg, border := tok.FieldBg, tok.TextTertiary
				if isOn() {
					bg, border = tok.Accent, tok.Accent
				} else if hovered.Get() && !off {
					border = tok.TextSecondary
				}
				return s.Of(s.Background(bg), s.BorderColor(border))
			}),
		).Children(func() {
			ui.Box().Style(
				s.Width(6), s.Height(6), s.Radius(3),
				ui.LivePose(ui.AnimatedPose{Scale: dotScale}),
				ui.LiveOpacity(func() float32 { return min(float32(1), max(float32(0), dotScale.Get())) }),
				theme.Style(func(tok *theme.Tokens) s.Attr { return s.Background(tok.TextOnAccent) }),
			)
		})
		if label != "" {
			ui.Text(label).Style(
				s.SingleLine(true),
				theme.Style(func(tok *theme.Tokens) s.Attr {
					return s.Of(s.FontSize(tok.Type.Small), s.TextColor(tok.TextPrimary))
				}),
			)
		}
	})
	return rb
}

// Switch 拨动开关（严格对齐 Satin form.css .sn-switch：
// 36×20 胶囊轨道 200ms 过渡 + 16×16 圆钮 260ms EaseOvershoot 弹动 + 按下 160ms 横向拉长至 20px + GPU 真高斯柔影）。
func Switch(on *ui.Signal[bool], label string, disabled ...bool) ui.Element {
	off := len(disabled) > 0 && disabled[0]
	pressed := ui.NewSignal(false)

	attrs := []s.Attr{s.Align(s.Center), s.Gap(10)}
	if off {
		attrs = append(attrs, s.Cursor(s.CursorNotAllowed), s.Opacity(0.4))
	} else {
		attrs = append(attrs, s.Cursor(s.CursorPointer))
	}
	sw := ui.SwitchBase(on).Disabled(off).Style(attrs...)
	if !off {
		sw.OnPress(func(down bool) { pressed.Set(down) })
	}

	isOn := func() bool {
		return on != nil && on.Get()
	}
	pos := ui.AnimateTo(func() float32 {
		return boolF(isOn())
	}, motion.SwitchOvershootAnim())
	stretch := ui.AnimateTo(func() float32 {
		return boolF(!off && pressed.Get())
	}, ui.Animation{Duration: 160 * time.Millisecond, Ease: motion.EaseOut})

	sw.Children(func() {
		track := ui.Box().Style(
			s.Width(36), s.Height(20), s.Radius(10), s.BorderWidth(1), s.NoShrink(true),
			ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: motion.EaseOut}, Colors: true}),
			theme.Style(func(tok *theme.Tokens) s.Attr {
				trackBg := tok.FillActive
				if isOn() {
					trackBg = tok.Accent
				}
				return s.Of(s.Background(trackBg), s.BorderColor(tok.LineSubtle))
			}),
		)
		ui.Effect(func() {
			pos.Get()
			stretch.Get()
			if on != nil {
				on.Get()
			}
			theme.Of()
			track.Repaint()
		})
		track.Draw(func(pt *ui.Painter, r ui.Rect) {
			tok := theme.OfPainter(pt)
			active := on != nil && on.Peek()
			knobColor := s.RGB(255, 255, 255)
			knobShadow := s.RGBA(0, 0, 0, 0.25)
			knobLine := s.RGBA(0, 0, 0, 0.06)
			if tok.Dark && active {
				accLuma := (0.299*float64(tok.Accent.R) + 0.587*float64(tok.Accent.G) + 0.114*float64(tok.Accent.B)) / 255.0
				if accLuma > 0.72 {
					knobColor = s.Hex("#1c1c1e")
					knobShadow = s.RGBA(0, 0, 0, 0.40)
					knobLine = s.Transparent
				}
			}
			d := float32(16)
			w := d + 4*stretch.Peek()
			x := r.X + 2 + (r.W-w-4)*pos.Peek()
			y := r.Y + (r.H-d)/2
			kr := ui.Rect{X: x, Y: y, W: w, H: d}
			pt.Shadow(kr, d/2, 0, 1, 2, 0, knobShadow)
			pt.Fill(kr, knobColor, d/2)
			if knobLine.A > 0 {
				pt.Border(kr, knobLine, 0.5, d/2)
			}
		})
		if label != "" {
			ui.Text(label).Style(
				s.SingleLine(true),
				theme.Style(func(tok *theme.Tokens) s.Attr {
					return s.Of(s.FontSize(tok.Type.Small), s.TextColor(tok.TextPrimary))
				}),
			)
		}
	})
	return sw
}

// Segmented 分段控件（严格对齐 Satin form.css .sn-seg + core.js initSeg：
// 32px 高、默认胶囊圆角、双沿差速液态拉伸 + 落定 6% 轻压弹性滑块 .sn-thumb + GPU 真高斯柔和阴影）。
func Segmented(selected *ui.Signal[int], labels ...string) ui.Element {
	return renderSegmented(selected, false, SizeMD, labels...)
}

// SegmentedFull 撑满父容器宽度的等分胶囊分段控件（内置 Satin 双沿差速液态滑块）。
func SegmentedFull(selected *ui.Signal[int], labels ...string) ui.Element {
	return renderSegmented(selected, true, SizeMD, labels...)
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
func SegmentedIcons(selected *ui.Signal[int], items []SegmentedIconItem, size ...Size) ui.Element {
	if len(items) == 0 {
		return ui.Element{}
	}
	sz := SizeMD
	if len(size) > 0 {
		sz = size[0]
	}
	h, cellW, icSz := float32(32), float32(32), float32(15)
	if sz == SizeSM {
		h, cellW, icSz = 28, 28, 14
	}
	clampIdx := func(v int) int {
		if v < 0 {
			return 0
		}
		if v >= len(items) {
			return len(items) - 1
		}
		return v
	}

	parts := ui.SegmentedBase(selected)
	track := parts.Group.Style(
		s.Height(h), s.Padding(2), s.Gap(2), s.NoShrink(true),
		theme.Style(func(tok *theme.Tokens) s.Attr {
			outerR := tok.Radii.Button
			if sz == SizeSM {
				outerR = theme.InnerRadius(tok.Radii.Button, 2)
			}
			return s.Of(s.Radius(outerR), s.Background(tok.FillActive))
		}),
	)

	st := &segIconState{}
	count := len(items)
	const pad float32 = 2
	const gap float32 = 2

	ui.Effect(func() {
		if selected != nil {
			cur := clampIdx(selected.Get())
			tL := pad + float32(cur)*(cellW+gap)
			st.edge.Sync(ui.Current().Now(), cur, tL, tL+cellW, motion.Reduced(), true)
		}
		theme.Of()
		track.Repaint()
	})

	track.Draw(func(pt *ui.Painter, r ui.Rect) {
		avail := r.W - pad*2 - float32(count-1)*gap
		if avail <= 0 {
			return
		}
		tok := theme.OfPainter(pt)
		outerR := tok.Radii.Button
		if sz == SizeSM {
			outerR = theme.InnerRadius(tok.Radii.Button, 2)
		}
		innerR := theme.InnerRadius(outerR, 2)
		thumbBg := tok.Raised
		if tok.Dark {
			thumbBg = s.Hex("#3a3a3c")
		}

		cur := 0
		if selected != nil {
			cur = clampIdx(selected.Peek())
		}
		segW := avail / float32(count)
		tL := pad + float32(cur)*(segW+gap)
		now := pt.Now()
		st.edge.Sync(now, cur, tL, tL+segW, pt.ReduceMotion(), true)
		l, ri, sy, moving := st.edge.Sample(now)
		if moving {
			pt.RepaintNext()
		}
		paintSatinThumb(pt, r.X+l, r.Y+pad, ri-l, r.H-pad*2, sy, innerR, tok.Dark, thumbBg)
	})

	track.Children(func() {
		for _, item := range items {
			it := item
			seg := parts.Segment().Label(it.Label).Style(
				s.Width(cellW), s.Height(s.Fill),
				s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
				motion.HoverColors(),
				theme.Style(func(tok *theme.Tokens) s.Attr {
					outerR := tok.Radii.Button
					if sz == SizeSM {
						outerR = theme.InnerRadius(tok.Radii.Button, 2)
					}
					return s.Of(
						s.Radius(theme.InnerRadius(outerR, 2)),
						s.TextColor(tok.TextSecondary),
						s.Hover(s.TextColor(tok.TextPrimary)),
						s.Checked(s.TextColor(tok.TextPrimary)),
					)
				}),
			)
			seg.Children(func() {
				icons.View(it.Icon, icSz)
			})
			if it.Label != "" {
				Tooltip(seg, it.Label, it.Shortcut)
			}
		}
	})
	return track
}

// paintSatinThumb 按 Satin form.css:175-177 精准绘制滑块：
// 使用 GPU 真实高斯阴影（0 1px 2px rgba(0,0,0,.08)）与极轻发丝微边，支持落定纵轴轻压 sy。
func paintSatinThumb(pt *ui.Painter, x, y, w, h, sy, innerR float32, dark bool, thumbBg s.Color) {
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
		pt.Shadow(rect, rad, 0, 1, 2.5, 0, s.RGBA(0, 0, 0, 0.48))
		pt.Fill(rect, thumbBg, rad)
		pt.Border(rect, s.RGBA(255, 255, 255, 0.08), 0.5, rad)
	} else {
		pt.Shadow(rect, rad, 0, 1, 2.5, 0, s.RGBA(0, 0, 0, 0.09))
		pt.Shadow(rect, rad, 0, 0, 0.5, 0.5, s.RGBA(0, 0, 0, 0.04))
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

func renderSegmented(selected *ui.Signal[int], full bool, sz Size, labels ...string) ui.Element {
	h := float32(32)
	if sz == SizeSM {
		h = 28
	}
	clampIdx := func(v int) int {
		if v < 0 {
			return 0
		}
		if len(labels) > 0 && v >= len(labels) {
			return len(labels) - 1
		}
		return v
	}

	parts := ui.SegmentedBase(selected)
	trackAttrs := []s.Attr{
		s.Height(h), s.Padding(2), s.Gap(2), s.NoShrink(true),
		theme.Style(func(tok *theme.Tokens) s.Attr {
			outerR := tok.Radii.Button
			if sz == SizeSM {
				outerR = theme.InnerRadius(tok.Radii.Button, 2)
			}
			return s.Of(s.Radius(outerR), s.Background(tok.FillActive))
		}),
	}
	if full {
		trackAttrs = append(trackAttrs, s.Width(s.Fill))
	} else {
		trackAttrs = append(trackAttrs, s.AlignSelf(s.Start))
	}
	track := parts.Group.Style(trackAttrs...)

	st := &segThumbState{spans: make([]segSpan, len(labels))}

	ui.Effect(func() {
		if selected != nil {
			cur := clampIdx(selected.Get())
			if st.ready && cur >= 0 && cur < len(st.spans) && st.spans[cur].w > 1 {
				sp := st.spans[cur]
				st.edge.Sync(ui.Current().Now(), cur, sp.x, sp.x+sp.w, motion.Reduced(), true)
			}
		}
		theme.Of()
		track.Repaint()
	})

	track.Draw(func(pt *ui.Painter, r ui.Rect) {
		st.trackX = r.X
		tok := theme.OfPainter(pt)
		outerR := tok.Radii.Button
		if sz == SizeSM {
			outerR = theme.InnerRadius(tok.Radii.Button, 2)
		}
		innerR := theme.InnerRadius(outerR, 2)
		thumbBg := tok.Raised
		if tok.Dark {
			thumbBg = s.Hex("#3a3a3c")
		}

		cur := 0
		if selected != nil {
			cur = clampIdx(selected.Peek())
		}
		if !st.ready || cur < 0 || cur >= len(st.spans) || st.spans[cur].w <= 1 {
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
			st.edge.Sync(now, cur, sp.x, sp.x+sp.w, pt.ReduceMotion(), true)
			l, ri, sy, moving := st.edge.Sample(now)
			if moving {
				pt.RepaintNext()
			}
			paintSatinThumb(pt, r.X+l, r.Y+2, ri-l, r.H-4, sy, innerR, tok.Dark, thumbBg)
		}
	})

	track.Children(func() {
		for i, lbl := range labels {
			idx := i
			segAttrs := []s.Attr{
				s.Height(s.Fill), s.Padding(0, 14),
				s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
				motion.HoverColors(),
				theme.Style(func(tok *theme.Tokens) s.Attr {
					outerR := tok.Radii.Button
					if sz == SizeSM {
						outerR = theme.InnerRadius(tok.Radii.Button, 2)
					}
					return s.Of(
						s.Radius(theme.InnerRadius(outerR, 2)),
						s.TextColor(tok.TextSecondary),
						s.Hover(s.TextColor(tok.TextPrimary)),
						s.Checked(s.TextColor(tok.TextPrimary)),
					)
				}),
			}
			if full {
				segAttrs = append(segAttrs, s.Grow(1), s.Basis(0), s.MinWidth(0))
			}
			seg := parts.Segment().Style(segAttrs...)
			seg.Draw(func(pt *ui.Painter, r ui.Rect) {
				if idx < len(st.spans) {
					wasReady := st.ready
					st.spans[idx] = segSpan{x: r.X - st.trackX, w: r.W}
					if idx == len(st.spans)-1 {
						st.ready = true
					}
					cur := 0
					if selected != nil {
						cur = clampIdx(selected.Peek())
					}
					if idx == cur && !wasReady && !full {
						tok := theme.OfPainter(pt)
						outerR := tok.Radii.Button
						if sz == SizeSM {
							outerR = theme.InnerRadius(tok.Radii.Button, 2)
						}
						thumbBg := tok.Raised
						if tok.Dark {
							thumbBg = s.Hex("#3a3a3c")
						}
						paintSatinThumb(pt, r.X, r.Y, r.W, r.H, 1, theme.InnerRadius(outerR, 2), tok.Dark, thumbBg)
					}
				}
			})
			seg.Children(func() {
				// 字重始终 500，严格避免横排选中改字重造成文字宽跳动
				ui.Text(lbl).Style(
					s.FontWeight(500), s.SingleLine(true),
					theme.Style(func(tok *theme.Tokens) s.Attr { return s.FontSize(tok.Type.Caption) }),
				)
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
func Slider(value *ui.Signal[float64], opts ...SliderOptions) ui.Element {
	var o SliderOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	if o.Max <= o.Min {
		o.Min, o.Max = 0, 100
	}

	hovered := ui.NewSignal(false)
	pressed := ui.NewSignal(false)
	knobScale := ui.AnimateTo(func() float32 {
		if !o.Disabled && pressed.Get() {
			return 1.25
		}
		if !o.Disabled && hovered.Get() {
			return 1.12
		}
		return 1.0
	}, ui.Animation{Duration: 160 * time.Millisecond, Ease: motion.EaseOut})

	row := ui.Row().Style(s.Align(s.Center), s.Gap(10))
	row.Children(func() {
		slAttrs := []s.Attr{s.Grow(1), s.Height(24), s.Padding(0, 9)}
		if o.Disabled {
			slAttrs = append(slAttrs, s.Cursor(s.CursorNotAllowed), s.Opacity(0.55))
		} else {
			slAttrs = append(slAttrs, s.Cursor(s.CursorPointer))
		}
		sl := ui.SliderBase(value, o.Min, o.Max, ui.SliderOptions{Step: o.Step}).
			Disabled(o.Disabled).
			Style(slAttrs...)
		if !o.Disabled {
			sl.OnHover(func(in bool) { hovered.Set(in) }).
				OnPress(func(down bool) { pressed.Set(down) })
		}

		ui.Effect(func() {
			if value != nil {
				value.Get()
			}
			knobScale.Get()
			theme.Of()
			sl.Repaint()
		})

		sl.Draw(func(pt *ui.Painter, r ui.Rect) {
			tok := theme.OfPainter(pt)
			val := o.Min
			if value != nil {
				val = value.Peek()
			}
			ratio := float32((val - o.Min) / (o.Max - o.Min))
			if ratio < 0 {
				ratio = 0
			}
			if ratio > 1 {
				ratio = 1
			}
			pad := float32(9)
			tw := max(float32(1), r.W-2*pad)
			ty := r.Y + r.H/2 - 2
			pt.Fill(ui.Rect{X: r.X + pad, Y: ty, W: tw, H: 4}, tok.FillActive, 2)
			pt.Fill(ui.Rect{X: r.X + pad, Y: ty, W: tw * ratio, H: 4}, tok.Accent, 2)
			d := 16 * knobScale.Peek()
			cx := r.X + pad + tw*ratio
			cy := r.Y + r.H/2
			kr := ui.Rect{X: cx - d/2, Y: cy - d/2, W: d, H: d}
			pt.Shadow(kr, d/2, 0, 1, 3, 0, s.RGBA(0, 0, 0, 0.28))
			pt.Fill(kr, s.RGB(255, 255, 255), d/2)
			pt.Border(kr, s.RGBA(0, 0, 0, 0.08), 0.5, d/2)
		})

		if o.ShowValue {
			f := o.Format
			if f == "" {
				f = "%.0f"
			}
			ui.Text(func() string {
				v := o.Min
				if value != nil {
					v = value.Get()
				}
				return fmt.Sprintf(f, math.Round(v*100)/100)
			}).Style(
				s.FontFeatures("tnum"), s.MinWidth(32), s.SingleLine(true),
				theme.Style(func(tok *theme.Tokens) s.Attr {
					return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
				}),
			)
		}
	})
	return row
}
