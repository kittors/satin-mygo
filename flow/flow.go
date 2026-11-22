// Package flow 提供 Satin 原生节点流程图画布组件（基于 ui.Painter 矢量自绘）。
//
// 支持点阵网格、平滑三次贝塞尔连线、节点选中/拖拽移动、缩放与平移、状态光点、顶部克制工具栏与缩略小地图。
package flow

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/kittors/satin-mygo/icons"
	"github.com/kittors/satin-mygo/satin"
	"github.com/kittors/satin-mygo/theme"
)

// Node 流程图节点定义。
type Node struct {
	ID     string
	Title  string
	Detail string
	X, Y   float32
	W, H   float32 // 默认 176×68
	Tone   satin.Tone
}

// Edge 节点有向连线。
type Edge struct {
	From string
	To   string
}

// State 画布跨帧状态（缩放、平移偏移、选中节点）。
type State struct {
	Zoom       float32 // 默认 1.0（0.4–2.0）
	PanX, PanY float32
	SelectedID string
	dragging   string
	dragDX     float32
	dragDY     float32
}

// Options 画布配置。
type Options struct {
	Height   float32
	Minimap  bool
	OnSelect func(id string)
}

// View 绘制可交互原生流程图画布。
func View(c *ui.Context, st *State, nodes []Node, edges []Edge, opts Options) ui.Element {
	tok := theme.Of(c)
	h := opts.Height
	if h <= 0 {
		h = 420
	}
	if st.Zoom <= 0 {
		st.Zoom = 1
	}

	nodeMap := make(map[string]Node, len(nodes))
	for i := range nodes {
		if nodes[i].W <= 0 {
			nodes[i].W = 176
		}
		if nodes[i].H <= 0 {
			nodes[i].H = 68
		}
		nodeMap[nodes[i].ID] = nodes[i]
	}

	return ui.Box(c).
		FillWidth().
		Height(h).
		Radius(tok.Radii.LG).
		Background(tok.Canvas).
		Border(1, tok.CardLine).
		Clip().
		Children(func() {
			// 1. 底层画布：点阵网格 + 三次贝塞尔连线 + 端口
			canvas := ui.Box(c).Fill()
			dotCol := tok.FlowDot
			lineCol := tok.LineControlHover
			accentCol := tok.Accent
			zoom := st.Zoom
			panX, panY := st.PanX, st.PanY
			selID := st.SelectedID

			canvas.Draw(func(pt *ui.Painter, r ui.Rect) {
				// 点阵网格（间距随缩放变化）
				step := max(float32(12), 20*zoom)
				ox := float32(math.Mod(float64(panX), float64(step)))
				oy := float32(math.Mod(float64(panY), float64(step)))
				for x := r.X + ox; x < r.X+r.W; x += step {
					for y := r.Y + oy; y < r.Y+r.H; y += step {
						pt.Fill(ui.Rect{X: x - 1, Y: y - 1, W: 2, H: 2}, dotCol, 1)
					}
				}

				// 矢量抗锯齿三次贝塞尔连线（ui.Path + CubeTo + StrokePath）
				for _, e := range edges {
					from, ok1 := nodeMap[e.From]
					to, ok2 := nodeMap[e.To]
					if !ok1 || !ok2 {
						continue
					}
					x1 := r.X + panX + (from.X+from.W)*zoom
					y1 := r.Y + panY + (from.Y+from.H/2)*zoom
					x2 := r.X + panX + to.X*zoom
					y2 := r.Y + panY + (to.Y+to.H/2)*zoom
					dx := max(float32(40)*zoom, float32(math.Abs(float64(x2-x1)))*0.45)

					col := lineCol
					w := float32(1.5)
					if e.From == selID || e.To == selID {
						col = accentCol
						w = 2
					}
					var p ui.Path
					p.MoveTo(x1, y1)
					p.CubeTo(x1+dx, y1, x2-dx, y2, x2, y2)
					pt.StrokePath(&p, w, col)
				}
			})

			// 2. 节点层（真实 MyGo 元素，支持点击选中、键盘焦点与清晰高分屏文字）
			for i := range nodes {
				n := &nodes[i]
				selected := st.SelectedID == n.ID
				borderCol := tok.LineControl
				if selected {
					borderCol = tok.Accent
				}
				nx := panX + n.X*zoom
				ny := panY + n.Y*zoom
				nw := n.W * zoom
				nh := n.H * zoom

				card := ui.ButtonBase(c).
					Key(n.ID).
					Absolute().Left(nx).Top(ny).
					Size(nw, nh).
					Padding(10, 12).
					Radius(tok.Radii.MD).
					Background(tok.Raised).
					Border(1.5, borderCol).
					AlignItems(ui.Start).
					Column().
					Gap(4).
					Cursor(ui.CursorGrab)
				if selected {
					theme.ApplyShadows(card, tok.Shadow.E1)
				}
				card.Children(func() {
					ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(6).Children(func() {
						ui.Text(c, n.Title).FontSize(max(11, 13*zoom)).FontWeight(600).TextColor(tok.TextPrimary).SingleLine()
						satin.Dot(c, n.Tone, 7)
					})
					if n.Detail != "" {
						ui.Text(c, n.Detail).FontSize(max(10, 11*zoom)).TextColor(tok.TextTertiary).SingleLine()
					}
				})
				if card.Clicked() {
					st.SelectedID = n.ID
					if opts.OnSelect != nil {
						opts.OnSelect(n.ID)
					}
				}
			}

			// 3. 右上角克制缩放工具条
			bar := ui.Row(c).
				Absolute().Right(12).Top(12).
				AlignItems(ui.Center).
				Gap(2).
				Padding(4).
				Radius(tok.Radii.MD).
				Background(tok.Overlay).
				Border(1, tok.CardLine)
			theme.ApplyShadows(bar, tok.Shadow.Card)
			bar.Children(func() {
				satin.IconButton(c, icons.ZoomOut, "缩小画布", satin.IconButtonOptions{
					Size:    satin.SizeSM,
					OnClick: func() { st.Zoom = max(float32(0.4), st.Zoom-0.15) },
				})
				ui.Text(c, fmt.Sprintf("%d%%", int(st.Zoom*100+0.5))).
					FontSize(tok.Type.Caption).
					FontFeatures("tnum").
					TextColor(tok.TextSecondary).
					MinWidth(40).
					Center().
					SingleLine()
				satin.IconButton(c, icons.ZoomIn, "放大画布", satin.IconButtonOptions{
					Size:    satin.SizeSM,
					OnClick: func() { st.Zoom = min(float32(2.0), st.Zoom+0.15) },
				})
				satin.IconButton(c, icons.LocateFixed, "重置视角", satin.IconButtonOptions{
					Size: satin.SizeSM,
					OnClick: func() {
						st.Zoom = 1
						st.PanX, st.PanY = 0, 0
					},
				})
			})

			// 4. 可选右下角缩略小地图
			if opts.Minimap && len(nodes) > 0 {
				mm := ui.Box(c).
					Absolute().Right(12).Bottom(12).
					Size(124, 74).
					Radius(tok.Radii.MD).
					Background(tok.Overlay.Alpha(0.92)).
					Border(1, tok.CardLine)
				theme.ApplyShadows(mm, tok.Shadow.Card)
				mm.Draw(func(pt *ui.Painter, r ui.Rect) {
					minX, minY := nodes[0].X, nodes[0].Y
					maxX, maxY := nodes[0].X+nodes[0].W, nodes[0].Y+nodes[0].H
					for _, n := range nodes[1:] {
						minX = min(minX, n.X)
						minY = min(minY, n.Y)
						maxX = max(maxX, n.X+n.W)
						maxY = max(maxY, n.Y+n.H)
					}
					spanX := max(float32(100), maxX-minX+40)
					spanY := max(float32(80), maxY-minY+40)
					sx := (r.W - 12) / spanX
					sy := (r.H - 12) / spanY
					sc := min(sx, sy)
					for _, n := range nodes {
						col := tok.LineControlHover
						if n.ID == selID {
							col = accentCol
						}
						pt.Fill(ui.Rect{
							X: r.X + 6 + (n.X-minX+20)*sc,
							Y: r.Y + 6 + (n.Y-minY+20)*sc,
							W: max(float32(6), n.W*sc),
							H: max(float32(4), n.H*sc),
						}, col, 2)
					}
				})
			}
		})
}
