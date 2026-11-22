package satin

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/kittors/satin-mygo/icons"
	"github.com/kittors/satin-mygo/motion"
	"github.com/kittors/satin-mygo/theme"
)

// Checkbox 复选框（对齐 Web form.css：16×16、4px 圆角、1px 细边、13px 字号、勾选回弹动画）。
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

// Radio 单选框（对齐 Web form.css：16×16 圆形，选中为实心主色圆 + 中心 6px 反白圆点）。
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

// Switch 拨动开关（对齐 Web form.css：36×20 胶囊轨道 + 16×16 过冲圆钮，深色开启圆钮 #1c1c1e）。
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
		if tok.Dark && active {
			knobColor = tok.Raised
		}
		track := ui.Box(c).
			Size(36, 20).
			Radius(10).
			Background(trackBg).
			Border(1, tok.LineSubtle).
			Shrink(0).
			Transition(motion.HoverColors())
		pos := track.AnimateTo("sn-sw", boolF(active), motion.OvershootAnim())
		track.Draw(func(pt *ui.Painter, r ui.Rect) {
			d := float32(16)
			x := r.X + 2 + (r.W-d-4)*pos
			y := r.Y + (r.H-d)/2
			pt.Fill(ui.Rect{X: x, Y: y + 0.5, W: d, H: d}, ui.RGBA(0, 0, 0, 0.22), d/2)
			pt.Fill(ui.Rect{X: x, Y: y, W: d, H: d}, knobColor, d/2)
		})
		if label != "" {
			ui.Text(c, label).FontSize(tok.Type.Small).TextColor(tok.TextPrimary).SingleLine()
		}
	})
	return sw
}

// Segmented 分段控件（对齐 Web form.css .sn-seg：32px 高、外圆角随按钮圆角默认胶囊、等宽不留空槽、横排字重恒定 500）。
func Segmented(c *ui.Context, selected *int, labels ...string) ui.Element {
	return renderSegmented(c, selected, false, labels...)
}

// SegmentedFull 撑满父容器宽度的等分胶囊分段控件（适合订单规格、向导来源选择等全宽表单行）。
func SegmentedFull(c *ui.Context, selected *int, labels ...string) ui.Element {
	return renderSegmented(c, selected, true, labels...)
}

func renderSegmented(c *ui.Context, selected *int, full bool, labels ...string) ui.Element {
	tok := theme.Of(c)
	outerR := tok.Radii.Button
	innerR := theme.InnerRadius(outerR, 2)
	parts := ui.SegmentedBase(c, selected, len(labels))
	track := parts.Track.
		Height(32).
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
	track.Children(func() {
		cur := 0
		if selected != nil {
			cur = *selected
		}
		thumbBg := tok.Raised
		if tok.Dark {
			thumbBg = ui.Hex("#3a3a3c")
		}
		for i, lbl := range labels {
			on := i == cur
			seg := parts.Segment(i).
				FillHeight().
				Padding(0, 14).
				Center().
				Radius(innerR).
				Cursor(ui.CursorPointer).
				Transition(motion.HoverColors())
			if full {
				seg = seg.Grow(1).Shrink(1)
			}
			fg := tok.TextSecondary
			if on {
				fg = tok.TextPrimary
				seg = seg.Background(thumbBg)
				if tok.Dark {
					seg = seg.Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, 0.5)).InsetShadow(0, 1, 0, 0, ui.RGBA(255, 255, 255, 0.08))
				} else {
					seg = seg.Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, 0.08)).Border(0.5, ui.RGBA(0, 0, 0, 0.07))
				}
			} else if seg.Hovered() {
				fg = tok.TextPrimary
			}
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

// Slider 水平滑块（基于 SliderBase，支持拖拽与键盘方向键/Home/End，平滑轨道与高对比度圆钮）。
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
		thumbHover := s.AnimateWith("sn-sl-h", boolF(s.Hovered() || s.Pressed()), motion.DurationInstant, motion.EaseOut)
		trackColor := tok.FillActive
		activeColor := tok.Accent
		thumbFill := ui.RGB(255, 255, 255)
		thumbShadow := ui.RGBA(0, 0, 0, 0.26)
		thumbBorder := ui.RGBA(0, 0, 0, 0.09)

		s.Draw(func(pt *ui.Painter, r ui.Rect) {
			pad := float32(9)
			tw := max(float32(1), r.W-2*pad)
			ty := r.Y + r.H/2 - 2
			pt.Fill(ui.Rect{X: r.X + pad, Y: ty, W: tw, H: 4}, trackColor, 2)
			pt.Fill(ui.Rect{X: r.X + pad, Y: ty, W: tw * ratio, H: 4}, activeColor, 2)
			d := 16 + 2*thumbHover
			cx := r.X + pad + tw*ratio
			cy := r.Y + r.H/2
			pt.Fill(ui.Rect{X: cx - d/2, Y: cy - d/2 + 1, W: d, H: d}, thumbShadow, d/2)
			pt.Fill(ui.Rect{X: cx - d/2, Y: cy - d/2, W: d, H: d}, thumbFill, d/2)
			pt.Stroke(ui.Rect{X: cx - d/2, Y: cy - d/2, W: d, H: d}, thumbBorder, d/2, 0.75)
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
