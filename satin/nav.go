package satin

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/kittors/satin-mygo/icons"
	"github.com/kittors/satin-mygo/motion"
	"github.com/kittors/satin-mygo/theme"
)

type tabSpan struct {
	x float32
	w float32
}

type tabsInkState struct {
	listX float32
	spans []tabSpan
	ready bool
	edge  motion.EdgeTrack
}

// Tabs 横排标签页（严格对齐 Satin nav.css .sn-tabs + nav.js：
// 40px 高、20px 间距、13px 字重恒定 500、底部 2px 指示条 .sn-ink 采用双沿差速前缘先走后缘跟上拉伸滑移）。
func Tabs(c *ui.Context, selected *int, labels ...string) ui.Element {
	tok := theme.Of(c)
	parts := ui.TabsBase(c, selected, len(labels))
	cur := 0
	if selected != nil {
		cur = *selected
	}
	if cur < 0 {
		cur = 0
	}
	if len(labels) > 0 && cur >= len(labels) {
		cur = len(labels) - 1
	}

	list := parts.List.
		Row().
		Gap(20)
	st := ui.Local(list, "sn-tabs-ink", func() tabsInkState {
		return tabsInkState{}
	})
	if len(st.spans) != len(labels) {
		st.spans = make([]tabSpan, len(labels))
		st.ready = false
		st.edge = motion.EdgeTrack{}
	}

	reduced := motion.Reduced(c)
	if st.ready && cur >= 0 && cur < len(st.spans) && st.spans[cur].w > 1 {
		sp := st.spans[cur]
		st.edge.Sync(c.Now(), cur, sp.x, sp.x+sp.w, reduced, false)
	}

	accent := tok.Accent
	list.Draw(func(pt *ui.Painter, r ui.Rect) {
		st.listX = r.X
		if st.ready && cur >= 0 && cur < len(st.spans) && st.spans[cur].w > 1 {
			now := pt.Now()
			sp := st.spans[cur]
			st.edge.Sync(now, cur, sp.x, sp.x+sp.w, reduced, false)
			l, ri, _, moving := st.edge.Sample(now)
			if moving {
				pt.AnimationFrame()
			}
			if ri-l > 1 {
				pt.Fill(ui.Rect{X: r.X + l, Y: r.Y + r.H - 2, W: ri - l, H: 2}, accent, 1)
			}
		}
	})

	list.Children(func() {
		for i, lbl := range labels {
			idx := i
			on := idx == cur
			tab := parts.Tab(idx).
				Column().
				Height(40).
				Justify(ui.Center).
				AlignItems(ui.Center).
				Cursor(ui.CursorPointer).
				Transition(motion.HoverColors())
			fg := tok.TextTertiary
			if on {
				fg = tok.TextPrimary
			} else if tab.Hovered() {
				fg = tok.TextSecondary
			}
			tab.Draw(func(pt *ui.Painter, r ui.Rect) {
				if idx < len(st.spans) {
					wasReady := st.ready
					st.spans[idx] = tabSpan{x: r.X - st.listX, w: r.W}
					if idx == len(st.spans)-1 {
						st.ready = true
					}
					// 首帧尚未拿到 spans 时原地画激活下划线，彻底消除首帧闪跳
					if on && !wasReady {
						pt.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 2, W: r.W, H: 2}, accent, 1)
					}
				}
			})
			tab.Children(func() {
				ui.Text(c, lbl).FontSize(tok.Type.Small).FontWeight(500).TextColor(fg).SingleLine()
			})
		}
	})
	return list
}

type tabPanelSlideState struct {
	inited  bool
	lastIdx int
	dir     float32 // +1 从右滑入，-1 从左滑入
	startAt time.Time
}

// TabPanel 标签页内容过渡容器（严格对齐 Satin nav.js:194-198：
// 切换页签时按切换方向从 ±16px + opacity 0 以 260ms EaseOutStrong 丝滑滑入，避免生硬切图）。
func TabPanel(c *ui.Context, active int, body func()) ui.Element {
	wrap := ui.Column(c).FillWidth()
	st := ui.Local(wrap, "sn-tab-panel", func() tabPanelSlideState {
		return tabPanelSlideState{inited: true, lastIdx: active}
	})
	now := c.Now()
	if !st.inited {
		st.inited = true
		st.lastIdx = active
	} else if active != st.lastIdx {
		if active > st.lastIdx {
			st.dir = 1
		} else {
			st.dir = -1
		}
		st.lastIdx = active
		st.startAt = now
	}

	dx := float32(0)
	op := float32(1)
	if !st.startAt.IsZero() && !motion.Reduced(c) {
		const dur = 260.0
		elapsed := float64(now.Sub(st.startAt)) / float64(time.Millisecond)
		if elapsed < dur {
			if elapsed < 0 {
				elapsed = 0
			}
			k := motion.EaseOutStrong(float32(elapsed / dur))
			dx = st.dir * 16 * (1 - k)
			op = min(1, motion.EaseOut(float32(min(1, elapsed/160.0))))
			c.AnimationFrame()
		} else {
			st.startAt = time.Time{}
		}
	}

	wrap = wrap.Translate(dx, 0).Opacity(op)
	if body != nil {
		wrap.Children(body)
	}
	return wrap
}

// SidebarItemDef 侧栏导航项定义。
type SidebarItemDef struct {
	ID    string
	Label string
	Icon  icons.Def
	Badge string
}

// SidebarSectionDef 侧栏分组定义。
type SidebarSectionDef struct {
	Title string
	Items []SidebarItemDef
}

// Sidebar 桌面左侧导航栏（宽度默认 220px，竖排选中项允许字重 500 与清晰柔和底色，符合 nav-selected 规范）。
func Sidebar(c *ui.Context, width float32, active *string, sections []SidebarSectionDef, header func(), footer func()) ui.Element {
	tok := theme.Of(c)
	if width <= 0 {
		width = 220
	}
	cur := ""
	if active != nil {
		cur = *active
	}

	return ui.Column(c).
		Width(width).
		FillHeight().
		Shrink(0).
		Background(tok.Canvas).
		BorderWidth(0, 1, 0, 0).
		BorderColor(tok.LineSubtle).
		Padding(12, 10).
		Gap(12).
		Children(func() {
			if header != nil {
				ui.Box(c).Padding(4, 6).Children(header)
			}
			ScrollArea(c, func() {
				ui.Column(c).Gap(14).Children(func() {
					for _, sec := range sections {
						ui.Column(c).Gap(2).Children(func() {
							if sec.Title != "" {
								ui.Box(c).Padding(4, 8).Children(func() {
									Micro(c, sec.Title)
								})
							}
							for _, it := range sec.Items {
								on := it.ID == cur
								btn := ui.ButtonBase(c).
									FillWidth().
									Height(32).
									Justify(ui.SpaceBetween).
									AlignItems(ui.Center).
									Padding(0, 12).
									Gap(10).
									Radius(tok.Radii.MD).
									Cursor(ui.CursorPointer).
									Transition(motion.HoverColors())

								bg := ui.Transparent
								var border ui.Color
								fg := tok.TextSecondary
								weight := 400
								if on {
									bg = tok.Raised
									border = tok.CardLine
									if tok.Dark {
										bg = tok.Overlay
										border = tok.LineSubtle
									}
									fg = tok.TextPrimary
									weight = 500
								} else if btn.Hovered() {
									bg = tok.BtnGhostHover
									fg = tok.TextPrimary
								}
								btn = btn.Background(bg)
								if border.A > 0 {
									btn = btn.Border(1, border)
								}
								btn.Children(func() {
									ui.Row(c).AlignItems(ui.Center).Gap(10).Grow(1).Shrink(1).Children(func() {
										if it.Icon != "" {
											icons.View(c, it.Icon, 16, fg)
										}
										ui.Text(c, it.Label).FontSize(tok.Type.Small).FontWeight(weight).TextColor(fg).SingleLine()
									})
									if it.Badge != "" {
										ui.Text(c, it.Badge).
											FontSize(tok.Type.Caption).
											FontWeight(400).
											FontFeatures("tnum").
											TextColor(tok.TextTertiary).
											SingleLine().
											Shrink(0)
									}
								})
								if btn.Clicked() && active != nil {
									*active = it.ID
								}
							}
						})
					}
				})
			}).Grow(1)
			if footer != nil {
				Divider(c)
				ui.Box(c).Padding(4, 6).Children(footer)
			}
		})
}

// Breadcrumb 面包屑导航（最后一项为主文字不可点击）。
func Breadcrumb(c *ui.Context, items []string, onSelect func(index int)) ui.Element {
	tok := theme.Of(c)
	return ui.Row(c).AlignItems(ui.Center).Gap(4).Children(func() {
		for i, label := range items {
			if i > 0 {
				icons.View(c, icons.ChevronRight, 13, tok.TextDisabled)
			}
			isLast := i == len(items)-1
			if isLast {
				ui.Text(c, label).FontSize(tok.Type.Small).FontWeight(500).TextColor(tok.TextPrimary).SingleLine()
				continue
			}
			idx := i
			b := ui.ButtonBase(c).Padding(2, 4).Radius(tok.Radii.XS).Cursor(ui.CursorPointer).Transition(motion.HoverColors())
			fg := tok.TextTertiary
			if b.Hovered() {
				fg = tok.TextPrimary
				b.Background(tok.FillHover)
			}
			b.Children(func() {
				ui.Text(c, label).FontSize(tok.Type.Small).TextColor(fg).SingleLine()
			})
			if b.Clicked() && onSelect != nil {
				onSelect(idx)
			}
		}
	})
}

// Pagination 分页器（1-based page，等宽数字、自动省略号、边界禁用）。
func Pagination(c *ui.Context, page *int, totalPages int) ui.Element {
	tok := theme.Of(c)
	if totalPages <= 1 {
		return ui.Element{}
	}
	cur := 1
	if page != nil {
		cur = *page
	}
	if cur < 1 {
		cur = 1
	}
	if cur > totalPages {
		cur = totalPages
	}
	setPage := func(p int) {
		if page != nil && p >= 1 && p <= totalPages {
			*page = p
		}
	}

	pages := paginationNumbers(cur, totalPages)
	return ui.Row(c).AlignItems(ui.Center).Gap(2).Shrink(0).Children(func() {
		IconButton(c, icons.ChevronLeft, "上一页", IconButtonOptions{
			Size:     SizeSM,
			Disabled: cur <= 1,
			OnClick:  func() { setPage(cur - 1) },
		})
		for _, p := range pages {
			if p == -1 {
				ui.Box(c).Size(32, 32).Center().Children(func() {
					Caption(c, "…")
				})
				continue
			}
			num := p
			on := num == cur
			b := ui.ButtonBase(c).
				MinWidth(32).
				Height(32).
				Padding(0, 6).
				Center().
				Radius(tok.Radii.Button).
				Cursor(ui.CursorPointer).
				Transition(motion.HoverColors())
			bg, fg := ui.Transparent, tok.TextSecondary
			if on {
				bg, fg = tok.Accent, tok.TextOnAccent
			} else if b.Hovered() {
				bg, fg = tok.BtnGhostHover, tok.TextPrimary
			}
			scale := motion.PressScale(b, b.Pressed(), theme.PressScaleIcon)
			b.Background(bg).Scale(scale, scale).Children(func() {
				ui.Text(c, fmt.Sprint(num)).FontSize(tok.Type.Small).FontWeight(500).FontFeatures("tnum").TextColor(fg).SingleLine()
			})
			if b.Clicked() {
				setPage(num)
			}
		}
		IconButton(c, icons.ChevronRight, "下一页", IconButtonOptions{
			Size:     SizeSM,
			Disabled: cur >= totalPages,
			OnClick:  func() { setPage(cur + 1) },
		})
	})
}

// Steps 水平编号步骤条（对齐 Web data.css .sn-steps：22×22 编号圆圈 + 2px 进度连接线，已完成实心主色、当前描边、未完成浅灰）。
func Steps(c *ui.Context, current int, labels ...string) ui.Element {
	tok := theme.Of(c)
	return ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
		for i, lbl := range labels {
			done := i < current
			cur := i == current

			circleBg := ui.Transparent
			circleBorder := tok.LineControlHover
			numFg := tok.TextTertiary
			txtFg := tok.TextTertiary
			if done {
				circleBg = tok.Accent
				circleBorder = tok.Accent
				numFg = tok.TextOnAccent
				txtFg = tok.TextSecondary
			} else if cur {
				circleBorder = tok.TextPrimary
				numFg = tok.TextPrimary
				txtFg = tok.TextPrimary
			}

			ui.Row(c).AlignItems(ui.Center).Gap(8).Shrink(0).Children(func() {
				cBox := ui.Box(c).Size(22, 22).Radius(11).Background(circleBg).Center().Shrink(0).Transition(motion.HoverColors())
				if !done {
					cBox = cBox.Border(1.5, circleBorder)
				}
				cBox.Children(func() {
					ui.Text(c, fmt.Sprint(i+1)).FontSize(tok.Type.Micro).FontWeight(600).FontFeatures("tnum").TextColor(numFg).SingleLine()
				})
				ui.Text(c, lbl).FontSize(tok.Type.Small).FontWeight(500).TextColor(txtFg).SingleLine()
			})

			if i < len(labels)-1 {
				lineCol := tok.LineSubtle
				if i < current {
					lineCol = tok.Accent
				}
				ui.Box(c).Grow(1).Shrink(1).MinWidth(16).Height(2).Margin(0, 12).Radius(1).Background(lineCol).Transition(motion.HoverColors())
			}
		}
	})
}

func paginationNumbers(cur, total int) []int {
	if total <= 7 {
		out := make([]int, total)
		for i := range out {
			out[i] = i + 1
		}
		return out
	}
	out := []int{1}
	if cur > 3 {
		out = append(out, -1)
	}
	lo := max(2, cur-1)
	hi := min(total-1, cur+1)
	for i := lo; i <= hi; i++ {
		out = append(out, i)
	}
	if cur < total-2 {
		out = append(out, -1)
	}
	out = append(out, total)
	return out
}

// Toolbar 水平工具条（左侧主区域 + 右侧辅助操作，自动垂直居中）。
func Toolbar(c *ui.Context, left func(), right func()) ui.Element {
	tok := theme.Of(c)
	return ui.Row(c).
		FillWidth().
		AlignItems(ui.Center).
		Justify(ui.SpaceBetween).
		Gap(tok.Space.GapStack).
		Padding(8, 12).
		Radius(tok.Radii.MD).
		Background(tok.Raised).
		Border(1, tok.CardLine).
		Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(tok.Space.GapInline).Children(func() {
				if left != nil {
					left()
				}
			})
			ui.Row(c).AlignItems(ui.Center).Gap(tok.Space.GapInline).Children(func() {
				if right != nil {
					right()
				}
			})
		})
}

// Collapse 折叠面板（基于 CollapsibleBase，箭头 200ms EaseOutStrong 平滑旋转 + 内容平滑折叠展开）。
func Collapse(c *ui.Context, title string, open *bool, body func()) ui.Element {
	tok := theme.Of(c)
	isOpen := open != nil && *open
	return ui.Column(c).
		Radius(tok.Radii.MD).
		Background(tok.Raised).
		Border(1, tok.CardLine).
		Clip().
		Children(func() {
			parts := ui.CollapsibleBase(c, open)
			parts.Trigger.
				FillWidth().
				Justify(ui.SpaceBetween).
				AlignItems(ui.Center).
				Padding(10, 14).
				Cursor(ui.CursorPointer).
				Transition(motion.HoverColors())
			if parts.Trigger.Hovered() {
				parts.Trigger.Background(tok.FillHover)
			}
			parts.Trigger.Children(func() {
				ui.Text(c, title).FontSize(tok.Type.Body).FontWeight(500).TextColor(tok.TextPrimary).SingleLine()
				rot := parts.Trigger.AnimateWith("sn-col-chev", boolF(isOpen)*180, 200*time.Millisecond, motion.EaseOutStrong)
				if motion.Reduced(c) {
					rot = boolF(isOpen) * 180
				}
				ui.Box(c).Size(15, 15).Rotate(rot).TransformOrigin(0.5, 0.5).Shrink(0).Children(func() {
					icons.View(c, icons.ChevronDown, 15, tok.TextTertiary)
				})
			})
			parts.Panel(func() {
				Divider(c)
				ui.Box(c).Padding(12, 14).Children(body)
			}).Transition(motion.Collapse())
		})
}

// ScrollArea 统一纵向滚动区域。
func ScrollArea(c *ui.Context, fn func()) ui.Element {
	return ui.Scroll(c).Children(fn)
}
