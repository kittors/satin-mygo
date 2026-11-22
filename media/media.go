// Package media 提供 Satin 原生图片缩略图、音频与视频控制条组件。
//
// 严格对齐 Web 端 #29：音量条向左展开，不把右侧静音按钮推走导致悬停提示错位；
// 按钮切换播放/暂停时状态标签同步更新。
package media

import (
	"fmt"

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
func ImageCard(c *ui.Context, src ui.ImageSource, opts ImageOptions) ui.Element {
	tok := theme.Of(c)
	r := opts.Radius
	if r <= 0 {
		r = tok.Radii.LG
	}
	box := ui.Box(c).Radius(r).Background(tok.Sunken).Border(1, tok.Ring).Clip()
	if opts.Width > 0 {
		box = box.Width(opts.Width)
	}
	if opts.Height > 0 {
		box = box.Height(opts.Height)
	}
	if opts.OnClick != nil {
		box = box.Cursor(ui.CursorPointer)
	}
	box.Children(func() {
		switch {
		case opts.Loading:
			satin.Skeleton(c, 0, opts.Height, r)
		case opts.Failed || src == nil:
			ui.Box(c).Fill().Center().Children(func() {
				icons.View(c, icons.ImageOff, 20, tok.TextTertiary)
			})
		default:
			ui.Image(c, src).Fill().Fit(opts.Fit)
		}
	})
	if opts.OnClick != nil && box.Clicked() {
		opts.OnClick()
	}
	return box
}

// PlayerState 音视频播放控制器状态。
type PlayerState struct {
	Playing    bool
	Muted      bool
	Volume     float64 // 0..1
	CurrentSec float64
	TotalSec   float64
	ShowVolume bool
}

// AudioPlayer Satin 原生音频条（等宽时间、进度拖动、音量条向左展开不挤按钮）。
func AudioPlayer(c *ui.Context, title string, st *PlayerState) ui.Element {
	tok := theme.Of(c)
	if st.TotalSec <= 0 {
		st.TotalSec = 180
	}
	if st.Volume == 0 && !st.Muted {
		st.Volume = 0.8
	}

	return ui.Row(c).
		FillWidth().
		AlignItems(ui.Center).
		Gap(10).
		Padding(10, 14).
		Radius(tok.Radii.LG).
		Background(tok.Raised).
		Border(1, tok.CardLine).
		Children(func() {
			playIcon := icons.Play
			playLabel := "播放"
			if st.Playing {
				playIcon = icons.Pause
				playLabel = "暂停"
			}
			satin.IconButton(c, playIcon, playLabel, satin.IconButtonOptions{
				Variant: satin.ButtonPrimary,
				Round:   true,
				OnClick: func() { st.Playing = !st.Playing },
			})

			ui.Column(c).Grow(1).Shrink(1).Gap(4).Children(func() {
				ui.Row(c).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
					ui.Text(c, title).FontSize(tok.Type.Small).FontWeight(500).TextColor(tok.TextPrimary).SingleLine()
					ui.Textf(c, "%s / %s", fmtClock(st.CurrentSec), fmtClock(st.TotalSec)).
						FontSize(tok.Type.Caption).
						FontFeatures("tnum").
						TextColor(tok.TextTertiary).
						SingleLine()
				})
				satin.Slider(c, &st.CurrentSec, satin.SliderOptions{Min: 0, Max: st.TotalSec})
			})

			// 音量区：滑块向左展开，右侧静音键位置始终稳固（对齐 Web #29）
			volWrap := ui.Row(c).AlignItems(ui.Center).Gap(6).Shrink(0)
			expand := volWrap.AnimateWith("sn-vol-exp", boolF(st.ShowVolume || volWrap.Hovered()), motion.DurationSmall, motion.EaseOutStrong)
			volWrap.Children(func() {
				if expand > 0.02 {
					ui.Box(c).Width(72 * expand).Opacity(expand).Clip().Children(func() {
						satin.Slider(c, &st.Volume, satin.SliderOptions{Min: 0, Max: 1})
					})
				}
				muteLbl := "静音"
				if st.Muted || st.Volume == 0 {
					muteLbl = "取消静音"
				}
				satin.IconButton(c, icons.Volume2, muteLbl, satin.IconButtonOptions{
					Size: satin.SizeSM,
					OnClick: func() {
						st.Muted = !st.Muted
					},
				})
			})
		})
}

func fmtClock(sec float64) string {
	if sec < 0 {
		sec = 0
	}
	s := int(sec + 0.5)
	return fmt.Sprintf("%02d:%02d", s/60, s%60)
}

func boolF(b bool) float32 {
	if b {
		return 1
	}
	return 0
}
