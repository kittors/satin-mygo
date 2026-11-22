package satin

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/kittors/satin-mygo/icons"
	"github.com/kittors/satin-mygo/motion"
	"github.com/kittors/satin-mygo/theme"
)

// Tabs 横排标签页（基于 TabsBase，支持方向键切换；严格遵守 nav-selected：横排选中前后字重恒定 500 不跳动）。
func Tabs(c *ui.Context, selected *int, labels ...string) ui.Element {
	tok := theme.Of(c)
	parts := ui.TabsBase(c, selected, len(labels))
	parts.List.
		Row().
		Gap(2).
		BorderWidth(0, 0, 1, 0).
		BorderColor(tok.LineSubtle).
		Children(func() {
			cur := 0
			if selected != nil {
				cur = *selected
			}
			for i, lbl := range labels {
				on := i == cur
				tab := parts.Tab(i).
					Column().
					AlignItems(ui.Center).
					Padding(8, 12).
					Cursor(ui.CursorPointer).
					Transition(motion.HoverColors())
				fg := tok.TextSecondary
				if on {
					fg = tok.TextPrimary
				} else if tab.Hovered() {
					fg = tok.TextPrimary
				}
				tab.Children(func() {
					ui.Text(c, lbl).FontSize(tok.Type.Body).FontWeight(500).TextColor(fg).SingleLine()
					indH := float32(2)
					indColor := ui.Transparent
					if on {
						indColor = tok.Accent
					}
					ui.Box(c).
						Height(indH).
						FillWidth().
						Radius(1).
						Background(indColor).
						Absolute().Left(8).Right(8).Bottom(0)
				})
			}
		})
	return parts.List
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
									Justify(ui.SpaceBetween).
									AlignItems(ui.Center).
									Padding(7, 10).
									Gap(8).
									Radius(tok.Radii.MD).
									Cursor(ui.CursorPointer).
									Transition(motion.HoverColors())

								bg := ui.Transparent
								fg := tok.TextSecondary
								weight := 400
								if on {
									bg = tok.Raised
									if tok.Dark {
										bg = tok.FillActive
									}
									fg = tok.TextPrimary
									weight = 500
								} else if btn.Hovered() {
									bg = tok.FillHover
									fg = tok.TextPrimary
								}
								btn = btn.Background(bg)
								if on && !tok.Dark {
									theme.ApplyShadows(btn, tok.Shadow.Card)
								}
								btn.Children(func() {
									ui.Row(c).AlignItems(ui.Center).Gap(8).Grow(1).Shrink(1).Children(func() {
										if it.Icon != "" {
											icons.View(c, it.Icon, 15, fg)
										}
										ui.Text(c, it.Label).FontSize(tok.Type.Small).FontWeight(weight).TextColor(fg).SingleLine()
									})
									if it.Badge != "" {
										ui.Text(c, it.Badge).FontSize(tok.Type.Micro).FontFeatures("tnum").TextColor(tok.TextTertiary).SingleLine()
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
	return ui.Row(c).AlignItems(ui.Center).Gap(4).Shrink(0).Children(func() {
		IconButton(c, icons.ChevronLeft, "上一页", IconButtonOptions{
			Variant:  ButtonOutline,
			Size:     SizeSM,
			Disabled: cur <= 1,
			OnClick:  func() { setPage(cur - 1) },
		})
		for _, p := range pages {
			if p == -1 {
				ui.Box(c).Size(26, 26).Center().Children(func() {
					Caption(c, "…")
				})
				continue
			}
			num := p
			on := num == cur
			b := ui.ButtonBase(c).
				MinWidth(28).
				Height(28).
				Padding(0, 6).
				Center().
				Radius(tok.Radii.SM).
				Cursor(ui.CursorPointer).
				Transition(motion.HoverColors())
			bg, fg := ui.Transparent, tok.TextSecondary
			if on {
				bg, fg = tok.Accent, tok.TextOnAccent
			} else if b.Hovered() {
				bg, fg = tok.FillHover, tok.TextPrimary
			}
			b.Background(bg).Children(func() {
				ui.Text(c, fmt.Sprint(num)).FontSize(tok.Type.Caption).FontWeight(500).FontFeatures("tnum").TextColor(fg).SingleLine()
			})
			if b.Clicked() {
				setPage(num)
			}
		}
		IconButton(c, icons.ChevronRight, "下一页", IconButtonOptions{
			Variant:  ButtonOutline,
			Size:     SizeSM,
			Disabled: cur >= totalPages,
			OnClick:  func() { setPage(cur + 1) },
		})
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

// Collapse 折叠面板（基于 CollapsibleBase，箭头平滑旋转 + 内容平滑折叠展开）。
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
				rot := parts.Trigger.AnimateWith("sn-col-chev", boolF(isOpen)*180, motion.DurationSmall, motion.EaseOut)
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
