// Package lightbox 提供 Satin 原生看图大图组件。
//
// 特性：全屏深色半透明幕布、缩放（50%–300%）、旋转、左右切换、键盘 Esc/左右方向键、
// 以及无闪白无内容位移的平滑出入过渡。
package lightbox

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kittors/satin-mygo/icons"
	"github.com/kittors/satin-mygo/motion"
	"github.com/kittors/satin-mygo/satin"
	"github.com/kittors/satin-mygo/theme"
)

// Item 单张待预览图片。
type Item struct {
	Src     ui.ImageSource
	Caption string
}

// State 看图器响应式状态。
type State struct {
	Open   *ui.Signal[bool]
	Index  *ui.Signal[int]
	Zoom   *ui.Signal[float32] // 1.0 为原始适配尺寸
	Rotate *ui.Signal[float32] // 0 / 90 / 180 / 270
}

// NewState 创建已初始化信号的看图器状态。
func NewState() *State {
	return &State{
		Open:   ui.NewSignal(false),
		Index:  ui.NewSignal(0),
		Zoom:   ui.NewSignal[float32](1),
		Rotate: ui.NewSignal[float32](0),
	}
}

func ensureState(st *State) *State {
	if st == nil {
		return NewState()
	}
	if st.Open == nil {
		st.Open = ui.NewSignal(false)
	}
	if st.Index == nil {
		st.Index = ui.NewSignal(0)
	}
	if st.Zoom == nil {
		st.Zoom = ui.NewSignal[float32](1)
	}
	if st.Rotate == nil {
		st.Rotate = ui.NewSignal[float32](0)
	}
	return st
}

// OpenAt 打开指定索引的大图并重置缩放与旋转。
func (st *State) OpenAt(index int) {
	ensureState(st)
	st.Index.Set(index)
	st.Zoom.Set(1)
	st.Rotate.Set(0)
	st.Open.Set(true)
}

// Close 关闭看图器。
func (st *State) Close() {
	if st == nil || st.Open == nil {
		return
	}
	st.Open.Set(false)
}

// View 在打开时叠加渲染全屏看图器（不占用原页面布局流，关闭时 0 位移）。
func View(st *State, items []Item) {
	if len(items) == 0 {
		return
	}
	st = ensureState(st)
	clampIdx := func(i int) int {
		if i < 0 {
			return 0
		}
		if i >= len(items) {
			return len(items) - 1
		}
		return i
	}
	curIdx := func() int { return clampIdx(st.Index.Get()) }
	curZoom := func() float32 {
		z := st.Zoom.Get()
		if z <= 0 {
			return 1
		}
		return z
	}

	ui.DialogBase(st.Open, func(backdrop, panel ui.Element) {
		// 深色沉浸幕布（不闪白，固定低亮纯黑 94% 避免底页文字干扰前景计数）
		backdrop.Style(s.Background(s.RGBA(0, 0, 0, 0.94)))

		// 键盘快捷键：左右切换
		ui.Shortcut(0, ui.KeyLeft, func() {
			if idx := clampIdx(st.Index.Peek()); idx > 0 {
				st.Index.Set(idx - 1)
				st.Zoom.Set(1)
				st.Rotate.Set(0)
			}
		})
		ui.Shortcut(0, ui.KeyRight, func() {
			if idx := clampIdx(st.Index.Peek()); idx < len(items)-1 {
				st.Index.Set(idx + 1)
				st.Zoom.Set(1)
				st.Rotate.Set(0)
			}
		})

		panel.Style(
			s.Width(s.Fill), s.Height(s.Fill), s.Direction(s.Vertical), s.Justify(s.SpaceBetween),
			motion.SmallFade(),
		)

		// 顶栏：计数 + 标题 + 关闭按钮
		ui.Row().Style(
			s.Width(s.Fill), s.Height(52), s.Padding(0, 18),
			s.Align(s.Center), s.Justify(s.SpaceBetween),
		).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
				ui.Text(func() string {
					return fmt.Sprintf("%d / %d", curIdx()+1, len(items))
				}).Style(
					s.FontSize(13), s.FontFeatures("tnum"),
					s.TextColor(s.RGBA(255, 255, 255, 0.72)), s.SingleLine(true),
				)
				ui.Show(func() bool { return items[curIdx()].Caption != "" }, func() {
					ui.Text(func() string { return items[curIdx()].Caption }).Style(
						s.FontSize(14), s.TextColor(s.RGB(245, 245, 247)), s.SingleLine(true),
					)
				})
			})
			barBtn(icons.X, "关闭预览", func() { st.Open.Set(false) })
		})

		// 中央图像舞台
		ui.Row().Style(
			s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Padding(0, 16),
		).Children(func() {
			ui.Show(func() bool { return curIdx() > 0 }, func() {
				barBtn(icons.ChevronLeft, "上一张", func() {
					if idx := clampIdx(st.Index.Peek()); idx > 0 {
						st.Index.Set(idx - 1)
						st.Zoom.Set(1)
						st.Rotate.Set(0)
					}
				})
			}, func() {
				ui.Box().Style(s.Width(36), s.Height(36), s.NoShrink(true))
			})

			z := ui.AnimateTo(curZoom, ui.Animation{Duration: motion.DurationSmall, Ease: motion.EaseOutStrong})
			rot := ui.AnimateTo(st.Rotate.Get, ui.Animation{Duration: motion.DurationSmall, Ease: motion.EaseOutStrong})

			ui.Box().Style(
				s.Grow(1), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Overflow(s.Clip),
			).Children(func() {
				ui.Show(func() bool { return items[curIdx()].Src != nil }, func() {
					ui.Image(func() ui.ImageSource { return items[curIdx()].Src }).
						Fit(ui.Contain).
						Style(
							s.MaxWidth(s.Percent(84)), s.MaxHeight(s.Percent(84)),
							ui.LivePose(ui.AnimatedPose{Scale: z, Rotate: rot}),
						)
				}, func() {
					satin.Empty(satin.EmptyOptions{Icon: icons.ImageOff, Title: "图片不可用"})
				})
			})

			ui.Show(func() bool { return curIdx() < len(items)-1 }, func() {
				barBtn(icons.ChevronRight, "下一张", func() {
					if idx := clampIdx(st.Index.Peek()); idx < len(items)-1 {
						st.Index.Set(idx + 1)
						st.Zoom.Set(1)
						st.Rotate.Set(0)
					}
				})
			}, func() {
				ui.Box().Style(s.Width(36), s.Height(36), s.NoShrink(true))
			})
		})

		// 底部胶囊工具栏：缩小 / 缩放比例 / 放大 / 顺时针旋转 / 还原
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center), s.Padding(0, 0, 20, 0)).Children(func() {
			ui.Row().Style(
				s.Align(s.Center), s.Gap(4), s.Padding(5, 10),
				s.Radius(theme.RadiusFull), s.Background(s.RGBA(28, 28, 30, 0.88)),
				s.BorderWidth(1), s.BorderColor(s.RGBA(255, 255, 255, 0.14)),
			).Children(func() {
				barBtn(icons.ZoomOut, "缩小", func() {
					st.Zoom.Set(max(float32(0.5), st.Zoom.Peek()-0.25))
				})
				ui.Text(func() string {
					return fmt.Sprintf("%d%%", int(curZoom()*100+0.5))
				}).Style(
					s.FontSize(12), s.FontFeatures("tnum"), s.TextColor(s.RGB(245, 245, 247)),
					s.MinWidth(44), s.Align(s.Center), s.Justify(s.Center), s.SingleLine(true),
				)
				barBtn(icons.ZoomIn, "放大", func() {
					st.Zoom.Set(min(float32(3.0), st.Zoom.Peek()+0.25))
				})
				barBtn(icons.RotateCw, "顺时针旋转", func() {
					st.Rotate.Set(st.Rotate.Peek() + 90)
				})
				barBtn(icons.Scan, "原始比例", func() {
					st.Zoom.Set(1)
					st.Rotate.Set(0)
				})
			})
		})
	})
}

func barBtn(ic icons.Def, label string, onClick func()) {
	b := ui.ButtonBase().Label(label).Tooltip(label).Style(
		s.Width(34), s.Height(34), s.Radius(17),
		s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
		s.Background(s.RGBA(255, 255, 255, 0.08)),
		s.TextColor(s.RGB(245, 245, 247)),
		s.Hover(s.Background(s.RGBA(255, 255, 255, 0.15))),
		s.Pressed(s.Background(s.RGBA(255, 255, 255, 0.22))),
		motion.HoverColors(),
	)
	if onClick != nil {
		b.OnClick(onClick)
	}
	b.Children(func() {
		icons.View(ic, 16)
	})
}
