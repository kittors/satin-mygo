// Package media 提供 Satin 原生图片缩略图、音频与视频控制条组件。
//
// 严格对齐 Web 端 #29：音量条向左展开，不把右侧静音按钮推走导致悬停提示错位；
// 按钮切换播放/暂停时状态标签同步更新。
package media

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kittors/satin-mygo/icons"
	"github.com/kittors/satin-mygo/motion"
	"github.com/kittors/satin-mygo/satin"
	"github.com/kittors/satin-mygo/theme"
)

// ImageOptions 图片容器配置。
type ImageOptions struct {
	Width   float32
	Height  float32
	Radius  float32
	Fit     ui.Fit
	Loading bool
	Failed  bool
	OnClick func()
}

// ImageCard Satin 图片容器（带柔和描边、加载骨架与失败回退态）。
func ImageCard(src ui.ImageSource, opts ImageOptions) ui.Element {
	attrs := []s.Attr{
		s.BorderWidth(1), s.Overflow(s.Clip),
		theme.Style(func(tok *theme.Tokens) s.Attr {
			r := opts.Radius
			if r <= 0 {
				r = tok.Radii.LG
			}
			return s.Of(s.Radius(r), s.Background(tok.Sunken), s.BorderColor(tok.Ring))
		}),
	}
	if opts.Width > 0 {
		attrs = append(attrs, s.Width(opts.Width))
	}
	if opts.Height > 0 {
		attrs = append(attrs, s.Height(opts.Height))
	}
	if opts.OnClick != nil {
		attrs = append(attrs, s.Cursor(s.CursorPointer))
	}
	box := ui.Box().Style(attrs...)
	if opts.OnClick != nil {
		box.OnClick(opts.OnClick)
	}
	box.Children(func() {
		switch {
		case opts.Loading:
			satin.Skeleton(0, opts.Height, opts.Radius)
		case opts.Failed || src == nil:
			ui.Box().Style(
				s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center),
				theme.Style(func(tok *theme.Tokens) s.Attr { return s.TextColor(tok.TextTertiary) }),
			).Children(func() {
				icons.View(icons.ImageOff, 20)
			})
		default:
			ui.Image(func() ui.ImageSource { return src }).Fit(opts.Fit).Style(s.Width(s.Fill), s.Height(s.Fill))
		}
	})
	return box
}

// PlayerState 音视频播放控制器响应式状态。
type PlayerState struct {
	Playing    *ui.Signal[bool]
	Muted      *ui.Signal[bool]
	Volume     *ui.Signal[float64] // 0..1
	CurrentSec *ui.Signal[float64]
	TotalSec   float64
	ShowVolume *ui.Signal[bool]
}

// NewPlayerState 创建已初始化信号的音频播放器状态。
func NewPlayerState(totalSec float64) *PlayerState {
	if totalSec <= 0 {
		totalSec = 180
	}
	return &PlayerState{
		Playing:    ui.NewSignal(false),
		Muted:      ui.NewSignal(false),
		Volume:     ui.NewSignal(0.8),
		CurrentSec: ui.NewSignal(0.0),
		TotalSec:   totalSec,
		ShowVolume: ui.NewSignal(false),
	}
}

func ensurePlayerState(st *PlayerState) *PlayerState {
	if st == nil {
		return NewPlayerState(180)
	}
	if st.TotalSec <= 0 {
		st.TotalSec = 180
	}
	if st.Playing == nil {
		st.Playing = ui.NewSignal(false)
	}
	if st.Muted == nil {
		st.Muted = ui.NewSignal(false)
	}
	if st.Volume == nil {
		st.Volume = ui.NewSignal(0.8)
	}
	if st.CurrentSec == nil {
		st.CurrentSec = ui.NewSignal(0.0)
	}
	if st.ShowVolume == nil {
		st.ShowVolume = ui.NewSignal(false)
	}
	return st
}

// AudioPlayer Satin 原生音频条（等宽时间、进度拖动、音量条向左展开不挤按钮）。
func AudioPlayer(title string, st *PlayerState) ui.Element {
	st = ensurePlayerState(st)
	volHovered := ui.NewSignal(false)

	expand := ui.AnimateTo(func() float32 {
		return boolF(st.ShowVolume.Get() || volHovered.Get())
	}, ui.Animation{Duration: motion.DurationSmall, Ease: motion.EaseOutStrong})

	return ui.Row().Style(
		s.Width(s.Fill), s.Align(s.Center), s.Gap(10), s.Padding(10, 14), s.BorderWidth(1),
		theme.Style(func(tok *theme.Tokens) s.Attr {
			return s.Of(s.Radius(tok.Radii.LG), s.Background(tok.Raised), s.BorderColor(tok.CardLine))
		}),
	).Children(func() {
		// 播放 / 暂停圆形主按钮（响应式图标与标签同步切换）
		playBtn := ui.ButtonBase().
			Label(func() string {
				if st.Playing.Get() {
					return "暂停"
				}
				return "播放"
			}).
			Tooltip(func() string {
				if st.Playing.Get() {
					return "暂停"
				}
				return "播放"
			}).
			Style(
				s.Width(32), s.Height(32), s.Radius(16),
				s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true), s.Cursor(s.CursorPointer),
				motion.ButtonTransition(),
				motion.PressScaleState(theme.PressScaleIcon),
				theme.Style(func(tok *theme.Tokens) s.Attr {
					return s.Of(
						s.Background(tok.BtnPrimary),
						s.TextColor(tok.BtnOnPrimary),
						s.Hover(s.Background(tok.BtnPrimaryHover)),
						s.Pressed(s.Background(tok.BtnPrimaryActive)),
					)
				}),
			).
			OnClick(func() { st.Playing.Set(!st.Playing.Peek()) })
		playBtn.Children(func() {
			ui.Icon(func() *ui.SVG {
				if st.Playing.Get() {
					return icons.SVG(icons.Pause)
				}
				return icons.SVG(icons.Play)
			}).Style(s.Width(16), s.Height(16), s.NoShrink(true))
		})

		ui.Column().Style(s.Grow(1), s.Shrink(1), s.Gap(4)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
				ui.Text(title).Style(
					s.FontWeight(500), s.SingleLine(true),
					theme.Style(func(tok *theme.Tokens) s.Attr {
						return s.Of(s.FontSize(tok.Type.Small), s.TextColor(tok.TextPrimary))
					}),
				)
				ui.Text(func() string {
					return fmt.Sprintf("%s / %s", fmtClock(st.CurrentSec.Get()), fmtClock(st.TotalSec))
				}).Style(
					s.FontFeatures("tnum"), s.SingleLine(true),
					theme.Style(func(tok *theme.Tokens) s.Attr {
						return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextTertiary))
					}),
				)
			})
			satin.Slider(st.CurrentSec, satin.SliderOptions{Min: 0, Max: st.TotalSec})
		})

		// 音量区：滑块向左展开，右侧静音键位置始终稳固（对齐 Web #29）
		volWrap := ui.Row().
			Style(s.Align(s.Center), s.Gap(6), s.NoShrink(true)).
			OnHover(func(in bool) { volHovered.Set(in) })
		volWrap.Children(func() {
			ui.Box().Style(
				s.Width(func() s.Length { return s.Px(72 * expand.Get()) }),
				s.Overflow(s.Clip),
				ui.LiveOpacity(expand),
			).Children(func() {
				satin.Slider(st.Volume, satin.SliderOptions{Min: 0, Max: 1})
			})

			muteBtn := ui.ButtonBase().
				Label(func() string {
					if st.Muted.Get() || st.Volume.Get() == 0 {
						return "取消静音"
					}
					return "静音"
				}).
				Tooltip(func() string {
					if st.Muted.Get() || st.Volume.Get() == 0 {
						return "取消静音"
					}
					return "静音"
				}).
				Style(
					s.Width(28), s.Height(28),
					s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true), s.Cursor(s.CursorPointer),
					motion.ButtonTransition(),
					motion.PressScaleState(theme.PressScaleIcon),
					theme.Style(func(tok *theme.Tokens) s.Attr {
						return s.Of(
							s.Radius(theme.InnerRadius(tok.Radii.Button, 2)),
							s.Background(s.Transparent),
							s.TextColor(tok.TextSecondary),
							s.Hover(s.Background(tok.BtnGhostHover), s.TextColor(tok.TextPrimary)),
							s.Pressed(s.Background(tok.BtnGhostActive), s.TextColor(tok.TextPrimary)),
						)
					}),
				).
				OnClick(func() { st.Muted.Set(!st.Muted.Peek()) })
			muteBtn.Children(func() {
				icons.View(icons.Volume2, 15).Style(s.Dynamic(func() s.Attr {
					if st.Muted.Get() || st.Volume.Get() == 0 {
						return s.Opacity(0.45)
					}
					return s.Opacity(1)
				}))
			})
		})
	})
}

func fmtClock(sec float64) string {
	if sec < 0 {
		sec = 0
	}
	v := int(sec + 0.5)
	return fmt.Sprintf("%02d:%02d", v/60, v%60)
}

func boolF(b bool) float32 {
	if b {
		return 1
	}
	return 0
}
