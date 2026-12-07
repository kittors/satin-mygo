// Package flow 提供 Satin 原生节点流程图画布组件（基于 ui.Painter 矢量自绘与 MyGo 1.0 Signals）。
//
// 支持点阵网格、平滑三次贝塞尔连线、节点选中、缩放与平移、状态光点、顶部克制工具栏与缩略小地图。
package flow

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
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

// State 画布响应式状态（缩放、平移偏移、选中节点；零值可用，亦可通过 NewState 创建）。
type State struct {
	Zoom       *ui.Signal[float32] // 默认 1.0（0.4–2.0）
	PanX       *ui.Signal[float32]
	PanY       *ui.Signal[float32]
	SelectedID *ui.Signal[string]
}

// NewState 创建一个默认缩放 1.0 的流程图状态。
func NewState(selectedID ...string) *State {
	sel := ""
	if len(selectedID) > 0 {
		sel = selectedID[0]
	}
	return &State{
		Zoom:       ui.NewSignal[float32](1),
		PanX:       ui.NewSignal[float32](0),
		PanY:       ui.NewSignal[float32](0),
		SelectedID: ui.NewSignal(sel),
	}
}

func clampZoom(z float32) float32 {
	if z <= 0 {
		return 1
	}
	return z
}

func ensureState(st *State) *State {
	if st == nil {
		return NewState()
	}
	if st.Zoom == nil {
		st.Zoom = ui.NewSignal[float32](1)
	}
	if st.PanX == nil {
		st.PanX = ui.NewSignal[float32](0)
	}
	if st.PanY == nil {
		st.PanY = ui.NewSignal[float32](0)
	}
	if st.SelectedID == nil {
		st.SelectedID = ui.NewSignal("")
	}
	return st
}

// Options 画布配置。
type Options struct {
	Height   float32
	Minimap  bool
	OnSelect func(id string)
}

// View 绘制可交互原生流程图画布。
func View(st *State, nodes []Node, edges []Edge, opts Options) ui.Element {
	st = ensureState(st)
	h := opts.Height
	if h <= 0 {
		h = 420
	}

	normNodes := make([]Node, len(nodes))
	nodeMap := make(map[string]Node, len(nodes))
	for i, n := range nodes {
		if n.W <= 0 {
			n.W = 176
		}
		if n.H <= 0 {
			n.H = 68
		}
		normNodes[i] = n
		nodeMap[n.ID] = n
	}

	return ui.Box().Style(
		s.Width(s.Fill), s.Height(h), s.BorderWidth(1), s.Overflow(s.Clip),
		theme.Style(func(tok *theme.Tokens) s.Attr {
			return s.Of(s.Radius(tok.Radii.LG), s.Background(tok.Canvas), s.BorderColor(tok.CardLine))
		}),
	).Children(func() {
		// 1. 底层画布：点阵网格 + 三次贝塞尔连线
		canvas := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill))
		ui.Effect(func() {
			st.Zoom.Get()
			st.PanX.Get()
			st.PanY.Get()
			st.SelectedID.Get()
			theme.Of()
			canvas.Repaint()
		})
		canvas.Draw(func(pt *ui.Painter, r ui.Rect) {
			tok := theme.OfPainter(pt)
			zoom := st.Zoom.Peek()
			if zoom <= 0 {
				zoom = 1
			}
			panX, panY := st.PanX.Peek(), st.PanY.Peek()
			selID := st.SelectedID.Peek()

			// 点阵网格（间距随缩放变化）
			step := max(float32(12), 20*zoom)
			ox := float32(math.Mod(float64(panX), float64(step)))
			oy := float32(math.Mod(float64(panY), float64(step)))
			for x := r.X + ox; x < r.X+r.W; x += step {
				for y := r.Y + oy; y < r.Y+r.H; y += step {
					pt.Fill(ui.Rect{X: x - 1, Y: y - 1, W: 2, H: 2}, tok.FlowDot, 1)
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

				col := tok.LineControlHover
				w := float32(1.5)
				if e.From == selID || e.To == selID {
					col = tok.Accent
					w = 2
				}
				var p ui.Path
				p.MoveTo(x1, y1)
				p.CubeTo(x1+dx, y1, x2-dx, y2, x2, y2)
				pt.StrokePath(&p, w, col)
			}
		})

		// 2. 节点层（真实 MyGo 元素，支持点击选中、键盘焦点与清晰高分屏文字）
		for _, item := range normNodes {
			n := item
			card := ui.ButtonBase().Key(n.ID).Style(
				s.Position(s.Absolute), s.Padding(10, 12), s.BorderWidth(1.5),
				s.Align(s.Start), s.Direction(s.Vertical), s.Gap(4), s.Cursor(s.CursorGrab),
				theme.Style(func(tok *theme.Tokens) s.Attr {
					zoom := st.Zoom.Get()
					if zoom <= 0 {
						zoom = 1
					}
					panX, panY := st.PanX.Get(), st.PanY.Get()
					selected := st.SelectedID.Get() == n.ID
					borderCol := tok.LineControl
					attrs := []s.Attr{
						s.Left(panX + n.X*zoom),
						s.Top(panY + n.Y*zoom),
						s.Width(n.W * zoom),
						s.Height(n.H * zoom),
						s.Radius(tok.Radii.MD),
						s.Background(tok.Raised),
					}
					if selected {
						borderCol = tok.Accent
						attrs = append(attrs, theme.ShadowAttr(tok.Shadow.E1))
					} else {
						attrs = append(attrs, s.Shadow(s.BoxShadow{}))
					}
					attrs = append(attrs, s.BorderColor(borderCol))
					return s.Of(attrs...)
				}),
			).OnClick(func() {
				st.SelectedID.Set(n.ID)
				if opts.OnSelect != nil {
					opts.OnSelect(n.ID)
				}
			})

			card.Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(6)).Children(func() {
					ui.Text(n.Title).Style(
						s.FontWeight(600), s.SingleLine(true),
						theme.Style(func(tok *theme.Tokens) s.Attr {
							return s.Of(s.FontSize(max(float32(11), 13*clampZoom(st.Zoom.Get()))), s.TextColor(tok.TextPrimary))
						}),
					)
					satin.Dot(n.Tone, 7)
				})
				if n.Detail != "" {
					ui.Text(n.Detail).Style(
						s.SingleLine(true),
						theme.Style(func(tok *theme.Tokens) s.Attr {
							return s.Of(s.FontSize(max(float32(10), 11*clampZoom(st.Zoom.Get()))), s.TextColor(tok.TextTertiary))
						}),
					)
				}
			})
		}

		// 3. 右上角克制缩放工具条
		ui.Row().Style(
			s.Position(s.Absolute), s.Right(12), s.Top(12),
			s.Align(s.Center), s.Gap(2), s.Padding(4), s.BorderWidth(1),
			theme.Style(func(tok *theme.Tokens) s.Attr {
				return s.Of(
					s.Radius(tok.Radii.MD),
					s.Background(tok.Overlay),
					s.BorderColor(tok.CardLine),
					theme.ShadowAttr(tok.Shadow.Card),
				)
			}),
		).Children(func() {
			satin.IconButton(icons.ZoomOut, "缩小画布", satin.IconButtonOptions{
				Size:    satin.SizeSM,
				OnClick: func() { st.Zoom.Set(max(float32(0.4), clampZoom(st.Zoom.Peek())-0.15)) },
			})
			ui.Text(func() string {
				return fmt.Sprintf("%d%%", int(clampZoom(st.Zoom.Get())*100+0.5))
			}).Style(
				s.FontFeatures("tnum"), s.MinWidth(40),
				s.Align(s.Center), s.Justify(s.Center), s.SingleLine(true),
				theme.Style(func(tok *theme.Tokens) s.Attr {
					return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
				}),
			)
			satin.IconButton(icons.ZoomIn, "放大画布", satin.IconButtonOptions{
				Size:    satin.SizeSM,
				OnClick: func() { st.Zoom.Set(min(float32(2.0), clampZoom(st.Zoom.Peek())+0.15)) },
			})
			satin.IconButton(icons.LocateFixed, "重置视角", satin.IconButtonOptions{
				Size: satin.SizeSM,
				OnClick: func() {
					st.Zoom.Set(1)
					st.PanX.Set(0)
					st.PanY.Set(0)
				},
			})
		})

		// 4. 可选右下角缩略小地图
		if opts.Minimap && len(normNodes) > 0 {
			mm := ui.Box().Style(
				s.Position(s.Absolute), s.Right(12), s.Bottom(12),
				s.Width(124), s.Height(74), s.BorderWidth(1),
				theme.Style(func(tok *theme.Tokens) s.Attr {
					return s.Of(
						s.Radius(tok.Radii.MD),
						s.Background(tok.Overlay.Alpha(0.92)),
						s.BorderColor(tok.CardLine),
						theme.ShadowAttr(tok.Shadow.Card),
					)
				}),
			)
			ui.Effect(func() {
				st.SelectedID.Get()
				theme.Of()
				mm.Repaint()
			})
			mm.Draw(func(pt *ui.Painter, r ui.Rect) {
				tok := theme.OfPainter(pt)
				selID := st.SelectedID.Peek()
				minX, minY := normNodes[0].X, normNodes[0].Y
				maxX, maxY := normNodes[0].X+normNodes[0].W, normNodes[0].Y+normNodes[0].H
				for _, n := range normNodes[1:] {
					minX = min(minX, n.X)
					minY = min(minY, n.Y)
					maxX = max(maxX, n.X+n.W)
					maxY = max(maxY, n.Y+n.H)
				}
				spanX := max(float32(100), maxX-minX+40)
				spanY := max(float32(80), maxY-minY+40)
				sc := min((r.W-12)/spanX, (r.H-12)/spanY)
				for _, n := range normNodes {
					col := tok.LineControlHover
					if n.ID == selID {
						col = tok.Accent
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
