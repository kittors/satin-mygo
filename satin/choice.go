package satin

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/kittors/satin-mygo/icons"
	"github.com/kittors/satin-mygo/motion"
	"github.com/kittors/satin-mygo/theme"
)

// Checkbox 复选框（基于 CheckboxBase，支持键盘空格、禁用态与勾选回弹动画）。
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
		cb = cb.Cursor(ui.CursorNotAllowed).Opacity(0.55)
	}

	cb.Children(func() {
		bg := tok.FieldBg
		border := tok.LineControl
		if on {
			bg, border = tok.Accent, tok.Accent
		} else if cb.Hovered() && !off {
			border = tok.LineControlHover
		}
		box := ui.Box(c).
			Size(17, 17).
			Radius(5).
			Background(bg).
			Border(1.5, border).
			Center().
			Shrink(0).
			Transition(motion.HoverColors())
		box.Children(func() {
			s := box.AnimateTo("sn-chk", boolF(on), motion.OvershootAnim())
			if s > 0.05 {
				ui.Box(c).Scale(s, s).Opacity(min(1, s)).Children(func() {
					icons.View(c, icons.Check, 12, tok.TextOnAccent)
				})
			}
		})
		if label != "" {
			ui.Text(c, label).FontSize(tok.Type.Body).TextColor(tok.TextPrimary).SingleLine()
		}
	})
	return cb
}

// CheckboxTri 三态复选框（未选 / 已选 / 半选，常用于表格全选框）。
func CheckboxTri(c *ui.Context, state *ui.CheckState, label string) ui.Element {
	tok := theme.Of(c)
	st := ui.CheckOff
	if state != nil {
		st = *state
	}
	cb := ui.CheckboxStateBase(c, state).AlignItems(ui.Center).Gap(8).Cursor(ui.CursorPointer)
	cb.Children(func() {
		active := st != ui.CheckOff
		bg, border := tok.FieldBg, tok.LineControl
		if active {
			bg, border = tok.Accent, tok.Accent
		} else if cb.Hovered() {
			border = tok.LineControlHover
		}
		ui.Box(c).
			Size(17, 17).
			Radius(5).
			Background(bg).
			Border(1.5, border).
			Center().
			Shrink(0).
			Transition(motion.HoverColors()).
			Children(func() {
				if st == ui.CheckOn {
					icons.View(c, icons.Check, 12, tok.TextOnAccent)
				} else if st == ui.CheckMixed {
					icons.View(c, icons.Minus, 12, tok.TextOnAccent)
				}
			})
		if label != "" {
			ui.Text(c, label).FontSize(tok.Type.Body).TextColor(tok.TextPrimary).SingleLine()
		}
	})
	return cb
}

// Radio 单选框（泛型值绑定，圆点平滑缩放）。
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
		rb = rb.Cursor(ui.CursorNotAllowed).Opacity(0.55)
	}
	rb.Children(func() {
		border := tok.LineControl
		if on {
			border = tok.Accent
		} else if rb.Hovered() && !off {
			border = tok.LineControlHover
		}
		ring := ui.Box(c).
			Size(17, 17).
			Radius(9).
			Background(tok.FieldBg).
			Border(1.5, border).
			Center().
			Shrink(0).
			Transition(motion.HoverColors())
		ring.Children(func() {
			s := ring.AnimateTo("sn-rad", boolF(on), motion.OvershootAnim())
			if s > 0.05 {
				ui.Box(c).Size(8, 8).Radius(4).Background(tok.Accent).Scale(s, s)
			}
		})
		if label != "" {
			ui.Text(c, label).FontSize(tok.Type.Body).TextColor(tok.TextPrimary).SingleLine()
		}
	})
	return rb
}

// Switch 拨动开关（苹果式胶囊轨道 + 平滑过冲圆钮，支持键盘空格与无障碍 RoleSwitch）。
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
		sw = sw.Cursor(ui.CursorNotAllowed).Opacity(0.55)
	}
	sw.Children(func() {
		trackBg := tok.Sunken
		if active {
			trackBg = tok.Accent
		}
		knobColor := ui.RGB(255, 255, 255)
		if tok.Dark && active {
			knobColor = tok.TextOnAccent
		}
		track := ui.Box(c).
			Size(40, 24).
			Radius(12).
			Background(trackBg).
			Border(1, tok.LineSubtle).
			Shrink(0).
			Transition(motion.HoverColors())
		pos := track.AnimateTo("sn-sw", boolF(active), motion.OvershootAnim())
		track.Draw(func(pt *ui.Painter, r ui.Rect) {
			d := float32(18)
			x := r.X + 3 + (r.W-d-6)*pos
			y := r.Y + (r.H-d)/2
			pt.Fill(ui.Rect{X: x, Y: y, W: d, H: d}, knobColor, d/2)
		})
		if label != "" {
			ui.Text(c, label).FontSize(tok.Type.Body).TextColor(tok.TextPrimary).SingleLine()
		}
	})
	return sw
}

// Segmented 分段控件（基于 SegmentedBase，支持方向键切换；严格遵守 nav-selected：横排选中前后字重固定 500 不跳动）。
func Segmented(c *ui.Context, selected *int, labels ...string) ui.Element {
	tok := theme.Of(c)
	parts := ui.SegmentedBase(c, selected, len(labels))
	parts.Track.
		Padding(3).
		Gap(2).
		Radius(tok.Radii.MD + 2).
		Background(tok.Sunken).
		Border(1, tok.LineSubtle).
		Shrink(0).
		Children(func() {
			cur := 0
			if selected != nil {
				cur = *selected
			}
			for i, lbl := range labels {
				on := i == cur
				seg := parts.Segment(i).
					Padding(5, 12).
					Radius(tok.Radii.MD).
					Cursor(ui.CursorPointer).
					Transition(motion.HoverColors())
				fg := tok.TextSecondary
				if on {
					fg = tok.TextPrimary
					seg = seg.Background(tok.Raised)
					theme.ApplyShadows(seg, tok.Shadow.Card)
				} else if seg.Hovered() {
					fg = tok.TextPrimary
					seg = seg.Background(tok.FillHover)
				}
				seg.Children(func() {
					// 字重始终 500，严格避免横排选中改字重造成文字宽跳动
					ui.Text(c, lbl).FontSize(tok.Type.Small).FontWeight(500).TextColor(fg).SingleLine()
				})
			}
		})
	return parts.Track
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
		trackColor := tok.Sunken
		activeColor := tok.Accent
		thumbFill := tok.Raised
		thumbBorder := tok.LineControlHover
		if tok.Dark {
			thumbFill = tok.TextPrimary
			thumbBorder = tok.LineSubtle
		}

		s.Draw(func(pt *ui.Painter, r ui.Rect) {
			pad := float32(9)
			tw := max(float32(1), r.W-2*pad)
			ty := r.Y + r.H/2 - 2
			pt.Fill(ui.Rect{X: r.X + pad, Y: ty, W: tw, H: 4}, trackColor, 2)
			pt.Fill(ui.Rect{X: r.X + pad, Y: ty, W: tw * ratio, H: 4}, activeColor, 2)
			d := 16 + 2*thumbHover
			cx := r.X + pad + tw*ratio
			cy := r.Y + r.H/2
			pt.Fill(ui.Rect{X: cx - d/2, Y: cy - d/2, W: d, H: d}, thumbFill, d/2)
			pt.Stroke(ui.Rect{X: cx - d/2, Y: cy - d/2, W: d, H: d}, thumbBorder, d/2, 1)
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
