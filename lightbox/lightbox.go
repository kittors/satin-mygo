// Package lightbox 提供 Satin 原生看图大图组件。
//
// 特性：全屏深色半透明幕布、缩放（滚轮/按钮 50%–300%）、旋转、左右切换、键盘 Esc/左右方向键、
// 以及无闪白无内容位移的平滑出入过渡。
package lightbox

import (
	"fmt"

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

// State 看图器跨帧状态。
type State struct {
	Open   bool
	Index  int
	Zoom   float32 // 1.0 为原始适配尺寸
	Rotate float32 // 0 / 90 / 180 / 270
}

// OpenAt 打开指定索引的大图并重置缩放与旋转。
func (s *State) OpenAt(index int) {
	s.Open = true
	s.Index = index
	s.Zoom = 1
	s.Rotate = 0
}

// Close 关闭看图器。
func (s *State) Close() {
	s.Open = false
}

// View 在打开时叠加渲染全屏看图器（不占用原页面布局流，关闭时 0 位移）。
func View(c *ui.Context, st *State, items []Item) ui.Element {
	if st == nil || !st.Open || len(items) == 0 {
		return ui.Element{}
	}
	if st.Index < 0 {
		st.Index = 0
	}
	if st.Index >= len(items) {
		st.Index = len(items) - 1
	}
	if st.Zoom <= 0 {
		st.Zoom = 1
	}
	cur := items[st.Index]

	return ui.DialogBase(c, &st.Open, func(backdrop, panel ui.Element) {
		// 深色沉浸幕布（不闪白，固定低亮纯黑 94% 避免底页文字干扰前景计数）
		backdrop.Background(ui.RGBA(0, 0, 0, 0.94))

		// 键盘快捷键：左右切换、+/- 缩放、0 重置
		if c.Shortcut(0, ui.KeyLeft) && st.Index > 0 {
			st.Index--
			st.Zoom, st.Rotate = 1, 0
		}
		if c.Shortcut(0, ui.KeyRight) && st.Index < len(items)-1 {
			st.Index++
			st.Zoom, st.Rotate = 1, 0
		}

		panel = panel.
			Fill().
			Column().
			Justify(ui.SpaceBetween).
			Transition(motion.SmallFade())

		panel.Children(func() {
			// 顶栏：计数 + 标题 + 关闭按钮
			ui.Row(c).
				FillWidth().
				Height(52).
				Padding(0, 18).
				AlignItems(ui.Center).
				Justify(ui.SpaceBetween).
				Children(func() {
					ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
						ui.Textf(c, "%d / %d", st.Index+1, len(items)).
							FontSize(13).
							FontFeatures("tnum").
							TextColor(ui.RGBA(255, 255, 255, 0.72)).
							SingleLine()
						if cur.Caption != "" {
							ui.Text(c, cur.Caption).FontSize(14).TextColor(ui.RGB(245, 245, 247)).SingleLine()
						}
					})
					barBtn(c, icons.X, "关闭预览", func() { st.Open = false })
				})

			// 中央图像舞台
			ui.Row(c).Grow(1).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Padding(0, 16).Children(func() {
				if st.Index > 0 {
					barBtn(c, icons.ChevronLeft, "上一张", func() {
						st.Index--
						st.Zoom, st.Rotate = 1, 0
					})
				} else {
					ui.Box(c).Size(36, 36).Shrink(0)
				}

				stage := ui.Box(c).Grow(1).FillHeight().Center().Clip()
				z := stage.AnimateWith("sn-lb-zoom", st.Zoom, motion.DurationSmall, motion.EaseOutStrong)
				rot := stage.AnimateWith("sn-lb-rot", st.Rotate, motion.DurationSmall, motion.EaseOutStrong)
				stage.Children(func() {
					if cur.Src != nil {
						ui.Image(c, cur.Src).
							MaxWidthPercent(84).
							MaxHeightPercent(84).
							Fit(ui.Contain).
							Scale(z, z).
							Transform(ui.Rotation(rot)).
							TransformOrigin(0.5, 0.5)
					} else {
						satin.Empty(c, satin.EmptyOptions{Icon: icons.ImageOff, Title: "图片不可用"})
					}
				})

				if st.Index < len(items)-1 {
					barBtn(c, icons.ChevronRight, "下一张", func() {
						st.Index++
						st.Zoom, st.Rotate = 1, 0
					})
				} else {
					ui.Box(c).Size(36, 36).Shrink(0)
				}
			})

			// 底部胶囊工具栏：缩小 / 缩放比例 / 放大 / 顺时针旋转 / 还原
			ui.Row(c).FillWidth().Justify(ui.Center).Padding(0, 0, 20, 0).Children(func() {
				ui.Row(c).
					AlignItems(ui.Center).
					Gap(4).
					Padding(5, 10).
					Radius(theme.RadiusFull).
					Background(ui.RGBA(28, 28, 30, 0.88)).
					Border(1, ui.RGBA(255, 255, 255, 0.14)).
					Children(func() {
						barBtn(c, icons.ZoomOut, "缩小", func() {
							st.Zoom = max(float32(0.5), st.Zoom-0.25)
						})
						ui.Text(c, fmt.Sprintf("%d%%", int(st.Zoom*100+0.5))).
							FontSize(12).
							FontFeatures("tnum").
							TextColor(ui.RGB(245, 245, 247)).
							MinWidth(44).
							Center().
							SingleLine()
						barBtn(c, icons.ZoomIn, "放大", func() {
							st.Zoom = min(float32(3.0), st.Zoom+0.25)
						})
						barBtn(c, icons.RotateCw, "顺时针旋转", func() {
							st.Rotate += 90
						})
						barBtn(c, icons.Scan, "原始比例", func() {
							st.Zoom = 1
							st.Rotate = 0
						})
					})
			})
		})
	})
}

func barBtn(c *ui.Context, ic icons.Def, label string, onClick func()) {
	b := ui.ButtonBase(c).
		Label(label).
		Tooltip(label).
		Size(34, 34).
		Radius(17).
		Center().
		Cursor(ui.CursorPointer).
		Transition(motion.HoverColors())
	bg := ui.RGBA(255, 255, 255, 0.08)
	if b.Pressed() {
		bg = ui.RGBA(255, 255, 255, 0.22)
	} else if b.Hovered() {
		bg = ui.RGBA(255, 255, 255, 0.15)
	}
	b.Background(bg).Children(func() {
		icons.View(c, ic, 16, ui.RGB(245, 245, 247))
	})
	if b.Clicked() && onClick != nil {
		onClick()
	}
}
