package satin

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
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
func Tabs(selected *ui.Signal[int], labels ...string) ui.Element {
	clampIdx := func(v int) int {
		if v < 0 {
			return 0
		}
		if len(labels) > 0 && v >= len(labels) {
			return len(labels) - 1
		}
		return v
	}

	parts := ui.TabsBase(selected)
	list := parts.List.Style(s.Direction(s.Horizontal), s.Gap(20))
	st := &tabsInkState{spans: make([]tabSpan, len(labels))}

	ui.Effect(func() {
		if selected != nil {
			cur := clampIdx(selected.Get())
			if st.ready && cur >= 0 && cur < len(st.spans) && st.spans[cur].w > 1 {
				sp := st.spans[cur]
				st.edge.Sync(ui.Current().Now(), cur, sp.x, sp.x+sp.w, motion.Reduced(), false)
			}
		}
		theme.Of()
		list.Repaint()
	})

	list.Draw(func(pt *ui.Painter, r ui.Rect) {
		st.listX = r.X
		cur := 0
		if selected != nil {
			cur = clampIdx(selected.Peek())
		}
		if st.ready && cur >= 0 && cur < len(st.spans) && st.spans[cur].w > 1 {
			now := pt.Now()
			sp := st.spans[cur]
			st.edge.Sync(now, cur, sp.x, sp.x+sp.w, pt.ReduceMotion(), false)
			l, ri, _, moving := st.edge.Sample(now)
			if moving {
				pt.RepaintNext()
			}
			if ri-l > 1 {
				tok := theme.OfPainter(pt)
				pt.Fill(ui.Rect{X: r.X + l, Y: r.Y + r.H - 2, W: ri - l, H: 2}, tok.Accent, 1)
			}
		}
	})

	list.Children(func() {
		for i, lbl := range labels {
			idx := i
			tab := parts.Tab().Style(
				s.Direction(s.Vertical), s.Height(40),
				s.Justify(s.Center), s.Align(s.Center), s.Cursor(s.CursorPointer),
				motion.HoverColors(),
				theme.Style(func(tok *theme.Tokens) s.Attr {
					return s.Of(
						s.TextColor(tok.TextTertiary),
						s.Hover(s.TextColor(tok.TextSecondary)),
						s.Checked(s.TextColor(tok.TextPrimary)),
					)
				}),
			)
			tab.Draw(func(pt *ui.Painter, r ui.Rect) {
				if idx < len(st.spans) {
					wasReady := st.ready
					st.spans[idx] = tabSpan{x: r.X - st.listX, w: r.W}
					if idx == len(st.spans)-1 {
						st.ready = true
					}
					cur := 0
					if selected != nil {
						cur = clampIdx(selected.Peek())
					}
					if idx == cur && !wasReady {
						tok := theme.OfPainter(pt)
						pt.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 2, W: r.W, H: 2}, tok.Accent, 1)
					}
				}
			})
			tab.Children(func() {
				ui.Text(lbl).Style(
					s.FontWeight(500), s.SingleLine(true),
					theme.Style(func(tok *theme.Tokens) s.Attr {
						cur := 0
						if selected != nil {
							cur = clampIdx(selected.Get())
						}
						if idx == cur {
							return s.Of(s.FontSize(tok.Type.Small), s.TextColor(tok.TextPrimary))
						}
						return s.FontSize(tok.Type.Small)
					}),
				)
			})
		}
	})
	return list
}

// TabPanel 标签页内容过渡容器（严格对齐 Satin nav.js:194-198：
// 切换页签时按切换方向从 ±16px + opacity 0 以 260ms EaseOutStrong 丝滑滑入，避免生硬切图）。
func TabPanel(active *ui.Signal[int], body func()) ui.Element {
	dx := ui.NewAnimated(0, ui.Animation{Duration: 260 * time.Millisecond, Ease: motion.EaseOutStrong})
	op := ui.NewAnimated(1, ui.Animation{Duration: 160 * time.Millisecond, Ease: motion.EaseOut, NonMotion: true})

	if active != nil {
		ui.Watch(active.Get, func(cur, prev int) {
			if cur == prev || motion.Reduced() {
				return
			}
			dir := float32(1)
			if cur < prev {
				dir = -1
			}
			dx.Jump(dir * 16)
			dx.Set(0)
			op.Jump(0)
			op.Set(1)
		})
	}

	wrap := ui.Column().Style(
		s.Width(s.Fill),
		ui.LivePose(ui.AnimatedPose{X: dx}),
		ui.LiveOpacity(op),
	)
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
func Sidebar(width float32, active *ui.Signal[string], sections []SidebarSectionDef, header func(), footer func()) ui.Element {
	if width <= 0 {
		width = 220
	}
	return ui.Column().Style(
		s.Width(width), s.Height(s.Fill), s.NoShrink(true),
		s.Padding(12, 10), s.Gap(12), s.BorderWidth(0, 1, 0, 0),
		theme.Style(func(tok *theme.Tokens) s.Attr {
			return s.Of(s.Background(tok.Canvas), s.BorderColor(tok.LineSubtle))
		}),
	).Children(func() {
		if header != nil {
			ui.Box().Style(s.Padding(4, 6)).Children(header)
		}
		ScrollArea(func() {
			ui.Column().Style(s.Gap(14)).Children(func() {
				for _, sec := range sections {
					section := sec
					ui.Column().Style(s.Gap(2)).Children(func() {
						if section.Title != "" {
							ui.Box().Style(s.Padding(4, 8)).Children(func() {
								Micro(section.Title)
							})
						}
						for _, item := range section.Items {
							it := item
							isOn := func() bool {
								return active != nil && active.Get() == it.ID
							}
							btn := ui.ButtonBase().Style(
								s.Width(s.Fill), s.Height(32),
								s.Justify(s.SpaceBetween), s.Align(s.Center),
								s.Padding(0, 12), s.Gap(10), s.Cursor(s.CursorPointer),
								motion.HoverColors(),
								theme.Style(func(tok *theme.Tokens) s.Attr {
									if isOn() {
										bg, border := tok.Raised, tok.CardLine
										if tok.Dark {
											bg, border = tok.Overlay, tok.LineSubtle
										}
										return s.Of(
											s.Radius(tok.Radii.MD),
											s.Background(bg),
											s.BorderWidth(1),
											s.BorderColor(border),
											s.TextColor(tok.TextPrimary),
										)
									}
									return s.Of(
										s.Radius(tok.Radii.MD),
										s.Background(s.Transparent),
										s.BorderWidth(0),
										s.TextColor(tok.TextSecondary),
										s.Hover(s.Background(tok.BtnGhostHover), s.TextColor(tok.TextPrimary)),
									)
								}),
							)
							if active != nil {
								btn.OnClick(func() { active.Set(it.ID) })
							}
							btn.Children(func() {
								ui.Row().Style(s.Align(s.Center), s.Gap(10), s.Grow(1), s.Shrink(1)).Children(func() {
									if it.Icon != "" {
										icons.View(it.Icon, 16)
									}
									ui.Text(it.Label).Style(
										s.SingleLine(true),
										theme.Style(func(tok *theme.Tokens) s.Attr {
											w := s.Weight(400)
											if isOn() {
												w = 500
											}
											return s.Of(s.FontSize(tok.Type.Small), s.FontWeight(w))
										}),
									)
								})
								if it.Badge != "" {
									ui.Text(it.Badge).Style(
										s.FontWeight(400), s.FontFeatures("tnum"), s.SingleLine(true), s.NoShrink(true),
										theme.Style(func(tok *theme.Tokens) s.Attr {
											return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextTertiary))
										}),
									)
								}
							})
						}
					})
				}
			})
		}).Style(s.Grow(1))
		if footer != nil {
			Divider()
			ui.Box().Style(s.Padding(4, 6)).Children(footer)
		}
	})
}

// Breadcrumb 面包屑导航（最后一项为主文字不可点击）。
func Breadcrumb(items []string, onSelect func(index int)) ui.Element {
	return ui.Row().Style(s.Align(s.Center), s.Gap(4)).Children(func() {
		for i, label := range items {
			if i > 0 {
				icons.View(icons.ChevronRight, 13).Style(theme.Style(func(tok *theme.Tokens) s.Attr {
					return s.TextColor(tok.TextDisabled)
				}))
			}
			isLast := i == len(items)-1
			if isLast {
				ui.Text(label).Style(
					s.FontWeight(500), s.SingleLine(true),
					theme.Style(func(tok *theme.Tokens) s.Attr {
						return s.Of(s.FontSize(tok.Type.Small), s.TextColor(tok.TextPrimary))
					}),
				)
				continue
			}
			idx := i
			b := ui.ButtonBase().Style(
				s.Padding(2, 4), s.Cursor(s.CursorPointer),
				motion.HoverColors(),
				theme.Style(func(tok *theme.Tokens) s.Attr {
					return s.Of(
						s.Radius(tok.Radii.XS),
						s.TextColor(tok.TextTertiary),
						s.Hover(s.Background(tok.FillHover), s.TextColor(tok.TextPrimary)),
					)
				}),
			)
			if onSelect != nil {
				b.OnClick(func() { onSelect(idx) })
			}
			b.Children(func() {
				ui.Text(label).Style(
					s.SingleLine(true),
					theme.Style(func(tok *theme.Tokens) s.Attr { return s.FontSize(tok.Type.Small) }),
				)
			})
		}
	})
}

// Pagination 分页器（1-based page，等宽数字、自动省略号、边界禁用）。
func Pagination(page *ui.Signal[int], totalPages int) ui.Element {
	if totalPages <= 1 {
		return ui.Element{}
	}
	curPage := func() int {
		cur := 1
		if page != nil {
			cur = page.Get()
		}
		if cur < 1 {
			cur = 1
		}
		if cur > totalPages {
			cur = totalPages
		}
		return cur
	}
	setPage := func(p int) {
		if page != nil && p >= 1 && p <= totalPages {
			page.Set(p)
		}
	}

	return ui.Row().Style(s.Align(s.Center), s.Gap(2), s.NoShrink(true)).Children(func() {
		ui.DynamicOn(curPage, func(cur int) {
			IconButton(icons.ChevronLeft, "上一页", IconButtonOptions{
				Size:     SizeSM,
				Disabled: cur <= 1,
				OnClick:  func() { setPage(cur - 1) },
			})
			for _, p := range paginationNumbers(cur, totalPages) {
				if p == -1 {
					ui.Box().Style(s.Width(32), s.Height(32), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
						Caption("…")
					})
					continue
				}
				num := p
				on := num == cur
				b := ui.ButtonBase().Style(
					s.MinWidth(32), s.Height(32), s.Padding(0, 6),
					s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
					motion.ButtonTransition(),
					motion.PressScaleState(theme.PressScaleIcon),
					theme.Style(func(tok *theme.Tokens) s.Attr {
						if on {
							return s.Of(s.Radius(tok.Radii.Button), s.Background(tok.Accent), s.TextColor(tok.TextOnAccent))
						}
						return s.Of(
							s.Radius(tok.Radii.Button),
							s.Background(s.Transparent),
							s.TextColor(tok.TextSecondary),
							s.Hover(s.Background(tok.BtnGhostHover), s.TextColor(tok.TextPrimary)),
						)
					}),
				).OnClick(func() { setPage(num) })
				b.Children(func() {
					ui.Text(fmt.Sprint(num)).Style(
						s.FontWeight(500), s.FontFeatures("tnum"), s.SingleLine(true),
						theme.Style(func(tok *theme.Tokens) s.Attr { return s.FontSize(tok.Type.Small) }),
					)
				})
			}
			IconButton(icons.ChevronRight, "下一页", IconButtonOptions{
				Size:     SizeSM,
				Disabled: cur >= totalPages,
				OnClick:  func() { setPage(cur + 1) },
			})
		})
	})
}

// Steps 水平编号步骤条（对齐 Web data.css .sn-steps：22×22 编号圆圈 + 2px 进度连接线，已完成实心主色、当前描边、未完成浅灰）。
func Steps[V IntValue](current V, labels ...string) ui.Element {
	return ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
		for i, lbl := range labels {
			idx := i
			ui.Row().Style(s.Align(s.Center), s.Gap(8), s.NoShrink(true)).Children(func() {
				cBox := ui.Box().Style(
					s.Width(22), s.Height(22), s.Radius(11),
					s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
					motion.HoverColors(),
					theme.Style(func(tok *theme.Tokens) s.Attr {
						curVal := readInt(current)
						done := idx < curVal
						cur := idx == curVal
						if done {
							return s.Of(s.Background(tok.Accent), s.BorderWidth(0), s.TextColor(tok.TextOnAccent))
						}
						border := tok.LineControlHover
						numFg := tok.TextTertiary
						if cur {
							border = tok.TextPrimary
							numFg = tok.TextPrimary
						}
						return s.Of(s.Background(s.Transparent), s.BorderWidth(1.5), s.BorderColor(border), s.TextColor(numFg))
					}),
				)
				cBox.Children(func() {
					ui.Text(fmt.Sprint(idx+1)).Style(
						s.FontWeight(600), s.FontFeatures("tnum"), s.SingleLine(true),
						theme.Style(func(tok *theme.Tokens) s.Attr { return s.FontSize(tok.Type.Micro) }),
					)
				})
				ui.Text(lbl).Style(
					s.FontWeight(500), s.SingleLine(true),
					theme.Style(func(tok *theme.Tokens) s.Attr {
						curVal := readInt(current)
						fg := tok.TextTertiary
						if idx < curVal {
							fg = tok.TextSecondary
						} else if idx == curVal {
							fg = tok.TextPrimary
						}
						return s.Of(s.FontSize(tok.Type.Small), s.TextColor(fg))
					}),
				)
			})

			if idx < len(labels)-1 {
				ui.Box().Style(
					s.Grow(1), s.Shrink(1), s.MinWidth(16), s.Height(2), s.Margin(0, 12), s.Radius(1),
					motion.HoverColors(),
					theme.Style(func(tok *theme.Tokens) s.Attr {
						if idx < readInt(current) {
							return s.Background(tok.Accent)
						}
						return s.Background(tok.LineSubtle)
					}),
				)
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
func Toolbar(left func(), right func()) ui.Element {
	return ui.Row().Style(
		s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Padding(8, 12), s.BorderWidth(1),
		theme.Style(func(tok *theme.Tokens) s.Attr {
			return s.Of(
				s.Gap(tok.Space.GapStack),
				s.Radius(tok.Radii.MD),
				s.Background(tok.Raised),
				s.BorderColor(tok.CardLine),
			)
		}),
	).Children(func() {
		ui.Row().Style(
			s.Align(s.Center),
			theme.Style(func(tok *theme.Tokens) s.Attr { return s.Gap(tok.Space.GapInline) }),
		).Children(func() {
			if left != nil {
				left()
			}
		})
		ui.Row().Style(
			s.Align(s.Center),
			theme.Style(func(tok *theme.Tokens) s.Attr { return s.Gap(tok.Space.GapInline) }),
		).Children(func() {
			if right != nil {
				right()
			}
		})
	})
}

// Collapse 折叠面板（基于 CollapsibleBase，箭头 200ms EaseOutStrong 平滑旋转 + 内容平滑折叠展开）。
func Collapse(title string, open *ui.Signal[bool], body func()) ui.Element {
	chevRot := ui.AnimateTo(func() float32 {
		return boolF(open != nil && open.Get()) * 180
	}, ui.Animation{Duration: 200 * time.Millisecond, Ease: motion.EaseOutStrong})

	return ui.Column().Style(
		s.BorderWidth(1), s.Overflow(s.Clip),
		theme.Style(func(tok *theme.Tokens) s.Attr {
			return s.Of(s.Radius(tok.Radii.MD), s.Background(tok.Raised), s.BorderColor(tok.CardLine))
		}),
	).Children(func() {
		parts := ui.CollapsibleBase(open)
		parts.Trigger.Style(
			s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center),
			s.Padding(10, 14), s.Cursor(s.CursorPointer),
			motion.HoverColors(),
			theme.Style(func(tok *theme.Tokens) s.Attr {
				return s.Hover(s.Background(tok.FillHover))
			}),
		)
		parts.Trigger.Children(func() {
			ui.Text(title).Style(
				s.FontWeight(500), s.SingleLine(true),
				theme.Style(func(tok *theme.Tokens) s.Attr {
					return s.Of(s.FontSize(tok.Type.Body), s.TextColor(tok.TextPrimary))
				}),
			)
			ui.Box().Style(
				s.Width(15), s.Height(15), s.NoShrink(true),
				ui.LivePose(ui.AnimatedPose{Rotate: chevRot}),
				theme.Style(func(tok *theme.Tokens) s.Attr { return s.TextColor(tok.TextTertiary) }),
			).Children(func() {
				icons.View(icons.ChevronDown, 15)
			})
		})
		parts.Panel(func(panel ui.Element) {
			panel.Style(motion.Collapse())
			Divider()
			ui.Box().Style(s.Padding(12, 14)).Children(body)
		})
	})
}

// ScrollArea 统一纵向滚动区域。
func ScrollArea(fn func()) ui.Element {
	return ui.ScrollView().Children(fn)
}
