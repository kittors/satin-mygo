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

// BannerOptions 横幅提示选项。
type BannerOptions struct {
	Tone      Tone
	Title     string
	Message   string
	Action    string
	OnAction  func()
	Dismissed *ui.Signal[bool]
}

// Banner 持续状态横幅（语义色只用于左侧图标与微弱底色，不堆重边框与渐变）。
func Banner(opts BannerOptions) ui.Element {
	render := func() ui.Element {
		ic := icons.Info
		switch opts.Tone {
		case ToneSuccess:
			ic = icons.CircleCheck
		case ToneWarning:
			ic = icons.TriangleAlert
		case ToneDanger:
			ic = icons.CircleAlert
		}
		return ui.Row().Style(
			s.Align(s.Center), s.MinHeight(44), s.Gap(10), s.Padding(8, 10, 8, 14),
			motion.SmallFade(),
			theme.Style(func(tok *theme.Tokens) s.Attr {
				bg, _, _ := toneColors(tok, opts.Tone)
				return s.Of(s.Radius(tok.Radii.LG), s.Background(bg))
			}),
		).Children(func() {
			icons.View(ic, 16).Style(theme.Style(func(tok *theme.Tokens) s.Attr {
				_, fg, _ := toneColors(tok, opts.Tone)
				return s.TextColor(fg)
			}))
			ui.Column().Style(s.Gap(2), s.Grow(1), s.Shrink(1)).Children(func() {
				if opts.Title != "" {
					ui.Text(opts.Title).Style(
						s.FontWeight(600),
						theme.Style(func(tok *theme.Tokens) s.Attr {
							return s.Of(s.FontSize(tok.Type.Small), s.TextColor(tok.TextPrimary))
						}),
					)
				}
				if opts.Message != "" {
					ui.Text(opts.Message).Style(
						theme.Style(func(tok *theme.Tokens) s.Attr {
							return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
						}),
					)
				}
			})
			if opts.Action != "" {
				Button(opts.Action, ButtonOptions{Variant: ButtonGhost, Size: SizeSM, OnClick: opts.OnAction})
			}
			if opts.Dismissed != nil {
				IconButton(icons.X, "关闭提示", IconButtonOptions{
					Size: SizeSM,
					OnClick: func() {
						opts.Dismissed.Set(true)
					},
				})
			}
		})
	}
	if opts.Dismissed == nil {
		return render()
	}
	return ui.Box().Style(s.Width(s.Fill)).Children(func() {
		ui.Show(func() bool { return !opts.Dismissed.Get() }, func() {
			render()
		})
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
func Empty(opts EmptyOptions) ui.Element {
	ic := opts.Icon
	if ic == "" {
		ic = icons.Inbox
	}
	return ui.Column().Style(
		s.Align(s.Center), s.Justify(s.Center), s.Padding(theme.Sp32, theme.Sp24),
		theme.Style(func(tok *theme.Tokens) s.Attr { return s.Gap(tok.Space.GapInline) }),
	).Children(func() {
		ui.Box().Style(
			s.Width(44), s.Height(44), s.Align(s.Center), s.Justify(s.Center),
			theme.Style(func(tok *theme.Tokens) s.Attr {
				return s.Of(s.Radius(tok.Radii.LG), s.Background(tok.FillSubtle), s.TextColor(tok.TextSecondary))
			}),
		).Children(func() {
			icons.View(ic, 20)
		})
		if opts.Title != "" {
			ui.Text(opts.Title).Style(
				s.FontWeight(500),
				theme.Style(func(tok *theme.Tokens) s.Attr {
					return s.Of(s.FontSize(tok.Type.Body), s.TextColor(tok.TextPrimary))
				}),
			)
		}
		if opts.Description != "" {
			ui.Text(opts.Description).Style(
				theme.Style(func(tok *theme.Tokens) s.Attr {
					return s.Of(s.FontSize(tok.Type.Small), s.TextColor(tok.TextTertiary))
				}),
			)
		}
		if opts.ActionLabel != "" {
			ui.Box().Style(s.Margin(theme.Sp6, 0, 0, 0)).Children(func() {
				Button(opts.ActionLabel, ButtonOptions{Variant: ButtonOutline, Size: SizeSM, OnClick: opts.OnAction})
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

func progressFillColor(tok *theme.Tokens, tone Tone) s.Color {
	switch tone {
	case ToneSuccess:
		return tok.Success
	case ToneWarning:
		return tok.Warning
	case ToneDanger:
		return tok.Danger
	default:
		return tok.Accent
	}
}

// Progress 线性进度条（value 范围 0..1，支持静态数值或响应式信号/函数，平滑线性插值）。
func Progress[V ui.FloatValue](value V, opts ...ProgressOptions) ui.Element {
	var o ProgressOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	h := o.Height
	if h <= 0 {
		h = 4
	}
	clampVal := func() float32 {
		v := float32(readFloat(value))
		if v < 0 {
			return 0
		}
		if v > 1 {
			return 1
		}
		return v
	}

	row := ui.Row().Style(
		s.Align(s.Center),
		theme.Style(func(tok *theme.Tokens) s.Attr { return s.Gap(tok.Space.GapInline) }),
	)
	row.Children(func() {
		track := ui.Box().Style(
			s.Height(h), s.Grow(1), s.Radius(h/2), s.Overflow(s.Clip),
			theme.Style(func(tok *theme.Tokens) s.Attr { return s.Background(tok.FillSubtle) }),
		)
		if o.Indeterminate {
			p := ui.Loop(1400*time.Millisecond, motion.EaseInOut)
			ui.Effect(func() {
				p.Get()
				track.Repaint()
			})
			track.Draw(func(pt *ui.Painter, r ui.Rect) {
				tok := theme.OfPainter(pt)
				segW := r.W * 0.34
				x := r.X - segW + (r.W+segW)*p.Peek()
				pt.Fill(ui.Rect{X: x, Y: r.Y, W: segW, H: r.H}, progressFillColor(tok, o.Tone), r.H/2)
			})
		} else if isDynamicFloat(value) {
			cur := ui.AnimateTo(clampVal, ui.Animation{Duration: motion.DurationSmall, Ease: motion.EaseOut})
			ui.Effect(func() {
				cur.Get()
				track.Repaint()
			})
			track.Draw(func(pt *ui.Painter, r ui.Rect) {
				v := cur.Peek()
				if v <= 0.001 {
					return
				}
				tok := theme.OfPainter(pt)
				pt.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * v, H: r.H}, progressFillColor(tok, o.Tone), r.H/2)
			})
		} else {
			staticVal := clampVal()
			track.Draw(func(pt *ui.Painter, r ui.Rect) {
				if staticVal <= 0.001 {
					return
				}
				tok := theme.OfPainter(pt)
				pt.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * staticVal, H: r.H}, progressFillColor(tok, o.Tone), r.H/2)
			})
		}
		if o.ShowValue && !o.Indeterminate {
			if isDynamicFloat(value) {
				ui.Text(func() string {
					return fmt.Sprintf("%d%%", int(math.Round(float64(clampVal()*100))))
				}).Style(
					s.FontFeatures("tnum"), s.SingleLine(true),
					theme.Style(func(tok *theme.Tokens) s.Attr {
						return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
					}),
				)
			} else {
				ui.Textf("%d%%", int(math.Round(float64(clampVal()*100)))).Style(
					s.FontFeatures("tnum"), s.SingleLine(true),
					theme.Style(func(tok *theme.Tokens) s.Attr {
						return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
					}),
				)
			}
		}
	})
	return row
}

// Spinner 单色 1.5px 线性旋转加载指示器（匀速线性旋转，纯绘制层 LivePose 零重排）。
func Spinner(size ...float32) ui.Element {
	sz := float32(16)
	if len(size) > 0 && size[0] > 0 {
		sz = size[0]
	}
	spin := ui.Loop(850*time.Millisecond, motion.EaseLinear)
	return ui.Box().Style(
		s.Width(sz), s.Height(sz), s.NoShrink(true),
		ui.LivePose(func() s.Transform {
			return s.Transform{Rotate: spin.Get() * 360}
		}),
		theme.Style(func(tok *theme.Tokens) s.Attr {
			return s.TextColor(tok.TextSecondary)
		}),
	).Children(func() {
		icons.View(icons.LoaderCircle, sz)
	})
}

// Skeleton 柔和扫光骨架占位块（绝不闪烁刺眼）。
func Skeleton(w, h, radius float32) ui.Element {
	if h <= 0 {
		h = 14
	}
	attrs := []s.Attr{
		s.Height(h), s.Overflow(s.Clip),
		theme.Style(func(tok *theme.Tokens) s.Attr {
			r := radius
			if r <= 0 {
				r = tok.Radii.SM
			}
			return s.Of(s.Radius(r), s.Background(tok.Sunken))
		}),
	}
	if w > 0 {
		attrs = append(attrs, s.Width(w))
	} else {
		attrs = append(attrs, s.Width(s.Fill))
	}
	el := ui.Box().Style(attrs...)
	p := ui.Loop(1600*time.Millisecond, motion.EaseInOut)
	ui.Effect(func() {
		p.Get()
		el.Repaint()
	})
	el.Draw(func(pt *ui.Painter, r ui.Rect) {
		tok := theme.OfPainter(pt)
		bandW := max(float32(48), r.W*0.35)
		x := r.X - bandW + (r.W+bandW)*p.Peek()
		pt.Fill(ui.Rect{X: x, Y: r.Y, W: bandW, H: r.H}, tok.SkeletonShine, 0)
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
func StatGroup(items []StatItem) ui.Element {
	return Card(CardOptions{Padding: 20}, func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(24)).Children(func() {
			for _, item := range items {
				it := item
				ui.Column().Style(s.Grow(1), s.Shrink(1), s.Gap(4)).Children(func() {
					ui.Text(it.Label).Style(
						s.SingleLine(true),
						theme.Style(func(tok *theme.Tokens) s.Attr {
							return s.Of(s.FontSize(tok.Type.Small), s.TextColor(tok.TextTertiary))
						}),
					)
					ui.Text(it.Value).Style(
						s.FontWeight(600), s.FontFeatures("tnum"), s.SingleLine(true),
						theme.Style(func(tok *theme.Tokens) s.Attr {
							return s.Of(s.FontSize(tok.Type.H1), s.TextColor(tok.TextPrimary))
						}),
					)
					if it.Delta != "" {
						ui.Text(it.Delta).Style(
							s.FontFeatures("tnum"), s.SingleLine(true),
							theme.Style(func(tok *theme.Tokens) s.Attr {
								deltaCol := tok.TextTertiary
								switch it.Tone {
								case ToneSuccess:
									deltaCol = tok.SuccessText()
								case ToneDanger:
									deltaCol = tok.DangerText()
								case ToneWarning:
									deltaCol = tok.Warning
								}
								return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(deltaCol))
							}),
						)
					}
				})
			}
		})
	})
}

// NumFlow 数字变化平滑过渡组件（等宽数字 tnum，支持静态数值或响应式信号/函数，无抖动）。
func NumFlow[V ui.FloatValue](key any, value V, format string, fontSize ...float32) ui.Element {
	if format == "" {
		format = "%.0f"
	}
	var customSz float32
	if len(fontSize) > 0 && fontSize[0] > 0 {
		customSz = fontSize[0]
	}
	if !isDynamicFloat(value) {
		txt := fmt.Sprintf(format, readFloat(value))
		return ui.Box().Key(key).Style(s.NoShrink(true)).Children(func() {
			ui.Text(txt).Style(
				s.FontWeight(600), s.FontFeatures("tnum"), s.SingleLine(true),
				theme.Style(func(tok *theme.Tokens) s.Attr {
					sz := customSz
					if sz <= 0 {
						sz = tok.Type.H2
					}
					return s.Of(s.FontSize(sz), s.TextColor(tok.TextPrimary))
				}),
			)
		})
	}
	cur := ui.AnimateTo(func() float32 {
		return float32(readFloat(value))
	}, ui.Animation{Duration: motion.DurationMedium, Ease: motion.EaseOutStrong})

	return ui.Box().Key(key).Style(s.NoShrink(true)).Children(func() {
		ui.Text(func() string {
			return fmt.Sprintf(format, float64(cur.Get()))
		}).Style(
			s.FontWeight(600), s.FontFeatures("tnum"), s.SingleLine(true),
			theme.Style(func(tok *theme.Tokens) s.Attr {
				sz := customSz
				if sz <= 0 {
					sz = tok.Type.H2
				}
				return s.Of(s.FontSize(sz), s.TextColor(tok.TextPrimary))
			}),
		)
	})
}
