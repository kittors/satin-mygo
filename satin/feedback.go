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

// BannerOptions 横幅提示选项。
type BannerOptions struct {
	Tone      Tone
	Title     string
	Message   string
	Action    string
	OnAction  func()
	Dismissed *bool
}

// Banner 持续状态横幅（语义色只用于左侧图标与微弱底色，不堆重边框与渐变）。
func Banner(c *ui.Context, opts BannerOptions) ui.Element {
	if opts.Dismissed != nil && *opts.Dismissed {
		return ui.Element{}
	}
	tok := theme.Of(c)
	bg, fg, _ := toneColors(tok, opts.Tone)
	ic := icons.Info
	switch opts.Tone {
	case ToneSuccess:
		ic = icons.CircleCheck
	case ToneWarning:
		ic = icons.TriangleAlert
	case ToneDanger:
		ic = icons.CircleAlert
	}

	return ui.Row(c).
		AlignItems(ui.Center).
		MinHeight(44).
		Gap(10).
		Padding(8, 10, 8, 14).
		Radius(tok.Radii.LG).
		Background(bg).
		Transition(motion.SmallFade()).
		Children(func() {
			icons.View(c, ic, 16, fg)
			ui.Column(c).Gap(2).Grow(1).Shrink(1).Children(func() {
				if opts.Title != "" {
					ui.Text(c, opts.Title).FontSize(tok.Type.Small).FontWeight(600).TextColor(tok.TextPrimary)
				}
				if opts.Message != "" {
					ui.Text(c, opts.Message).FontSize(tok.Type.Caption).TextColor(tok.TextSecondary)
				}
			})
			if opts.Action != "" {
				Button(c, opts.Action, ButtonOptions{Variant: ButtonGhost, Size: SizeSM, OnClick: opts.OnAction})
			}
			if opts.Dismissed != nil {
				IconButton(c, icons.X, "关闭提示", IconButtonOptions{
					Size: SizeSM,
					OnClick: func() {
						*opts.Dismissed = true
					},
				})
			}
		})
}

// EmptyOptions 空状态配置（简洁克制，绝不写自说自话的操作废话）。
type EmptyOptions struct {
	Icon        icons.Def
	Title       string
	Description string
	ActionLabel string
	OnAction    func()
}

// Empty 空状态占位（表格无结果、空列表、新对话引导统一使用）。
func Empty(c *ui.Context, opts EmptyOptions) ui.Element {
	tok := theme.Of(c)
	ic := opts.Icon
	if ic == "" {
		ic = icons.Inbox
	}
	return ui.Column(c).
		Center().
		Padding(theme.Sp32, theme.Sp24).
		Gap(tok.Space.GapInline).
		Children(func() {
			ui.Box(c).
				Size(44, 44).
				Radius(tok.Radii.LG).
				Background(tok.FillSubtle).
				Center().
				Children(func() {
					icons.View(c, ic, 20, tok.TextSecondary)
				})
			if opts.Title != "" {
				ui.Text(c, opts.Title).FontSize(tok.Type.Body).FontWeight(500).TextColor(tok.TextPrimary)
			}
			if opts.Description != "" {
				ui.Text(c, opts.Description).FontSize(tok.Type.Small).TextColor(tok.TextTertiary)
			}
			if opts.ActionLabel != "" {
				ui.Box(c).Margin(theme.Sp6, 0, 0, 0).Children(func() {
					Button(c, opts.ActionLabel, ButtonOptions{Variant: ButtonOutline, Size: SizeSM, OnClick: opts.OnAction})
				})
			}
		})
}

// ProgressOptions 进度条配置。
type ProgressOptions struct {
	Tone          Tone
	Height        float32
	Indeterminate bool
	ShowValue     bool
}

// Progress 线性进度条（value 范围 0..1，平滑线性插值）。
func Progress(c *ui.Context, value float32, opts ...ProgressOptions) ui.Element {
	tok := theme.Of(c)
	var o ProgressOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	if value < 0 {
		value = 0
	}
	if value > 1 {
		value = 1
	}
	h := o.Height
	if h <= 0 {
		h = 4
	}
	fillColor := tok.Accent
	switch o.Tone {
	case ToneSuccess:
		fillColor = tok.Success
	case ToneWarning:
		fillColor = tok.Warning
	case ToneDanger:
		fillColor = tok.Danger
	}

	row := ui.Row(c).AlignItems(ui.Center).Gap(tok.Space.GapInline)
	row.Children(func() {
		track := ui.Box(c).Height(h).Grow(1).Radius(h / 2).Background(tok.FillSubtle).Clip()
		if o.Indeterminate {
			p := track.Loop("sn-prog-ind", 1400*time.Millisecond, motion.EaseInOut)
			track.Draw(func(pt *ui.Painter, r ui.Rect) {
				segW := r.W * 0.34
				x := r.X - segW + (r.W+segW)*p
				pt.Fill(ui.Rect{X: x, Y: r.Y, W: segW, H: r.H}, fillColor, r.H/2)
			})
		} else {
			cur := track.AnimateWith("sn-prog-val", value, motion.DurationSmall, motion.EaseOut)
			track.Draw(func(pt *ui.Painter, r ui.Rect) {
				if cur <= 0.001 {
					return
				}
				pt.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * cur, H: r.H}, fillColor, r.H/2)
			})
		}
		if o.ShowValue && !o.Indeterminate {
			ui.Textf(c, "%d%%", int(math.Round(float64(value*100)))).
				FontSize(tok.Type.Caption).
				FontFeatures("tnum").
				TextColor(tok.TextSecondary).
				SingleLine()
		}
	})
	return row
}

// Spinner 单色 1.5px 线性旋转加载指示器（匀速线性旋转）。
func Spinner(c *ui.Context, size ...float32) ui.Element {
	tok := theme.Of(c)
	sz := float32(16)
	if len(size) > 0 && size[0] > 0 {
		sz = size[0]
	}
	box := ui.Box(c).Size(sz, sz).Shrink(0)
	angle := box.Loop("sn-spin", 850*time.Millisecond, motion.EaseLinear) * 360
	return box.Rotate(angle).TransformOrigin(0.5, 0.5).Children(func() {
		icons.View(c, icons.LoaderCircle, sz, tok.TextSecondary)
	})
}

// Skeleton 柔和扫光骨架占位块（绝不闪烁刺眼）。
func Skeleton(c *ui.Context, w, h, radius float32) ui.Element {
	tok := theme.Of(c)
	if h <= 0 {
		h = 14
	}
	if radius <= 0 {
		radius = tok.Radii.SM
	}
	el := ui.Box(c).Height(h).Radius(radius).Background(tok.Sunken).Clip()
	if w > 0 {
		el = el.Width(w)
	} else {
		el = el.FillWidth()
	}
	p := el.Loop("sn-skel", 1600*time.Millisecond, motion.EaseInOut)
	shine := tok.SkeletonShine
	el.Draw(func(pt *ui.Painter, r ui.Rect) {
		bandW := max(float32(48), r.W*0.35)
		x := r.X - bandW + (r.W+bandW)*p
		pt.Fill(ui.Rect{X: x, Y: r.Y, W: bandW, H: r.H}, shine, 0)
	})
	return el
}

// StatItem 单项数字指标定义（对齐 Web page.css .sn-stat：标签 13px 灰、数值 22px 半粗等宽、变化 12px 纯色文字无花胶囊）。
type StatItem struct {
	Label string
	Value string
	Delta string
	Tone  Tone // ToneSuccess=涨(绿) ToneDanger=跌(红) ToneNeutral=平(灰)
}

// StatGroup 指标组面板（对齐 Web .sn-panel > .sn-stats：3~4 项指标合在一张干净白卡内自然分列，绝不碎成多张卡片或套花胶囊）。
func StatGroup(c *ui.Context, items []StatItem) ui.Element {
	tok := theme.Of(c)
	return Card(c, CardOptions{Padding: 20}, func() {
		ui.Row(c).FillWidth().Gap(24).Children(func() {
			for _, it := range items {
				ui.Column(c).Grow(1).Shrink(1).Gap(4).Children(func() {
					ui.Text(c, it.Label).FontSize(tok.Type.Small).TextColor(tok.TextTertiary).SingleLine()
					ui.Text(c, it.Value).FontSize(tok.Type.H1).FontWeight(600).FontFeatures("tnum").TextColor(tok.TextPrimary).SingleLine()
					if it.Delta != "" {
						deltaCol := tok.TextTertiary
						switch it.Tone {
						case ToneSuccess:
							deltaCol = tok.SuccessText()
						case ToneDanger:
							deltaCol = tok.DangerText()
						case ToneWarning:
							deltaCol = tok.Warning
						}
						ui.Text(c, it.Delta).FontSize(tok.Type.Caption).FontFeatures("tnum").TextColor(deltaCol).SingleLine()
					}
				})
			}
		})
	})
}

// NumFlow 数字变化平滑过渡组件（等宽数字 tnum，无抖动）。
func NumFlow(c *ui.Context, key any, value float64, format string, fontSize ...float32) ui.Element {
	tok := theme.Of(c)
	sz := tok.Type.H2
	if len(fontSize) > 0 && fontSize[0] > 0 {
		sz = fontSize[0]
	}
	if format == "" {
		format = "%.0f"
	}
	box := ui.Box(c).Key(key).Shrink(0)
	cur := box.AnimateWith("sn-num", float32(value), motion.DurationMedium, motion.EaseOutStrong)
	box.Children(func() {
		ui.Text(c, fmt.Sprintf(format, float64(cur))).
			FontSize(sz).
			FontWeight(600).
			FontFeatures("tnum").
			TextColor(tok.TextPrimary).
			SingleLine()
	})
	return box
}
