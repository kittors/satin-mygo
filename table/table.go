// Package table 提供 Satin 原生表格（简单表 SimpleTable、十万/百万行虚拟数据表格 DataGrid 与虚拟列表 VList）。
//
// 严格对齐 Web data.css 规范：
//   - 0 表头竖线，表头 40px 同色底 + 1px 底横线，数据行 48px（紧凑 36px）+ 1px 行间细横线（末行无底线）；
//   - 表头单行不折行、数字列等宽右对齐、点击表头排序、全选三态框 + 行勾选；
//   - 空状态（带「清除筛选」）/ 加载中骨架 / 出错重试三套状态层；绝不显示调试耗时等 AI 味文案；
//   - DataGrid 底层基于 MyGo ui.List O(1) 视口虚拟滚动，十万行瞬时渲染且保持 100% Satin 视觉。
package table

import (
	"fmt"
	"sort"

	"github.com/egoist/mygo/ui"
	"github.com/kittors/satin-mygo/icons"
	"github.com/kittors/satin-mygo/motion"
	"github.com/kittors/satin-mygo/satin"
	"github.com/kittors/satin-mygo/theme"
)

// Column 描述一列的标题、宽度、对齐、排序与渲染方式。
type Column[T any] struct {
	ID       string
	Title    string
	Width    float32
	MinWidth float32
	Align    ui.Align
	Numeric  bool // true 时自动右对齐并建议在 Cell 内用等宽数字
	Sortable bool
	Fixed    bool
	Less     func(a, b T) bool // 排序比较函数（升序）
	Render   func(c *ui.Context, row T, index int)
}

// State 持有表格的跨帧滚动、排序与选中状态（存在应用状态结构体中）。
type State struct {
	List     ui.ListState
	Sort     ui.SortOrder
	Selected map[string]bool
}

// Options 数据表格配置。
type Options[T any] struct {
	Key        func(T) string // 行唯一主键（用于勾选与稳定渲染）
	Selectable bool           // 是否在最左侧显示勾选列（含表头全选框）
	Compact    bool           // true 时行高 36px，否则默认 48px
	Loading    bool
	Error      string
	EmptyTitle string
	EmptyDesc  string
	OnClear    func() // 空状态时显示「清除筛选」按钮
	OnRetry    func() // 出错状态时显示「重试」按钮
	OnRowClick func(row T, index int)
	Height     float32 // DataGrid 固定视口高度（虚拟滚动必需，默认 360）
}

// DataGrid 虚拟化高性能数据表格（基于 ui.List O(1) 视口虚拟滚动，支持十万/百万行、表头排序、全选与三套状态层，严格无竖线）。
func DataGrid[T any](c *ui.Context, st *State, cols []Column[T], rows []T, opts Options[T]) ui.Element {
	tok := theme.Of(c)
	h := opts.Height
	if h <= 0 {
		h = 360
	}
	if st == nil {
		st = &State{}
	}
	if st.Selected == nil {
		st.Selected = map[string]bool{}
	}

	wrap := ui.Column(c).
		FillWidth().
		Height(h).
		Radius(tok.Radii.LG).
		Background(tok.Raised).
		Border(1, tok.LineSubtle).
		Clip()

	wrap.Children(func() {
		if renderTableStates(c, len(rows), opts, true) {
			return
		}
		order := sortedOrder(st, cols, rows)
		renderHeader(c, st, cols, rows, order, opts)

		rowH := rowHeight(opts.Compact)
		if opts.Key != nil {
			st.List.Key = func(i int) any {
				if i < 0 || i >= len(order) {
					return i
				}
				return opts.Key(rows[order[i]])
			}
		}

		ui.List(c, &st.List, len(order), func(visIdx int) {
			if visIdx < 0 || visIdx >= len(order) {
				return
			}
			origIdx := order[visIdx]
			renderRow(c, st, cols, rows[origIdx], origIdx, visIdx == len(order)-1, rowH, opts)
		}).Grow(1).FillWidth()
	})

	return wrap
}

// SimpleTable 轻量自适应表格（适合 50 行以内的常规后台列表/设置/账单表：自适应内容高度不留空盒、0 竖线、1px 行横线、支持排序勾选与三套状态层）。
func SimpleTable[T any](c *ui.Context, cols []Column[T], rows []T, opts Options[T], state ...*State) ui.Element {
	tok := theme.Of(c)
	var st *State
	if len(state) > 0 && state[0] != nil {
		st = state[0]
		if st.Selected == nil {
			st.Selected = map[string]bool{}
		}
	}

	return ui.Column(c).
		FillWidth().
		Radius(tok.Radii.LG).
		Background(tok.Raised).
		Border(1, tok.LineSubtle).
		Clip().
		Children(func() {
			if renderTableStates(c, len(rows), opts, false) {
				return
			}
			order := sortedOrder(st, cols, rows)
			renderHeader(c, st, cols, rows, order, opts)

			rowH := rowHeight(opts.Compact)
			for visIdx, origIdx := range order {
				renderRow(c, st, cols, rows[origIdx], origIdx, visIdx == len(order)-1, rowH, opts)
			}
		})
}

func rowHeight(compact bool) float32 {
	if compact {
		return 36
	}
	return 48
}

func renderTableStates[T any](c *ui.Context, count int, opts Options[T], fill bool) bool {
	tok := theme.Of(c)
	wrapBox := func(fn func()) {
		b := ui.Box(c).FillWidth().Center()
		if fill {
			b = b.Fill()
		} else {
			b = b.Padding(24, 16)
		}
		b.Children(fn)
	}
	if opts.Loading {
		col := ui.Column(c).FillWidth().Padding(16).Gap(12)
		if fill {
			col = col.Fill()
		}
		col.Children(func() {
			satin.Skeleton(c, 0, 20, tok.Radii.SM)
			for i := 0; i < 5; i++ {
				satin.Skeleton(c, 0, 28, tok.Radii.SM)
			}
		})
		return true
	}
	if opts.Error != "" {
		wrapBox(func() {
			satin.Empty(c, satin.EmptyOptions{
				Icon:        icons.CircleAlert,
				Title:       "加载失败",
				Description: opts.Error,
				ActionLabel: "重试",
				OnAction:    opts.OnRetry,
			})
		})
		return true
	}
	if count == 0 {
		title := opts.EmptyTitle
		if title == "" {
			title = "没有符合条件的数据"
		}
		act := ""
		if opts.OnClear != nil {
			act = "清除筛选"
		}
		wrapBox(func() {
			satin.Empty(c, satin.EmptyOptions{
				Icon:        icons.Inbox,
				Title:       title,
				Description: opts.EmptyDesc,
				ActionLabel: act,
				OnAction:    opts.OnClear,
			})
		})
		return true
	}
	return false
}

func sortedOrder[T any](st *State, cols []Column[T], rows []T) []int {
	order := make([]int, len(rows))
	for i := range order {
		order[i] = i
	}
	if st == nil || st.Sort.Column == "" {
		return order
	}
	for _, col := range cols {
		cid := colID(col)
		if cid == st.Sort.Column && col.Less != nil {
			desc := st.Sort.Descending
			sort.SliceStable(order, func(i, j int) bool {
				a, b := rows[order[i]], rows[order[j]]
				if desc {
					return col.Less(b, a)
				}
				return col.Less(a, b)
			})
			break
		}
	}
	return order
}

func colID[T any](col Column[T]) string {
	if col.ID != "" {
		return col.ID
	}
	return col.Title
}

func rowKey[T any](item T, idx int, opts Options[T]) string {
	if opts.Key != nil {
		return opts.Key(item)
	}
	return fmt.Sprint(idx)
}

func renderHeader[T any](c *ui.Context, st *State, cols []Column[T], rows []T, order []int, opts Options[T]) {
	tok := theme.Of(c)
	ui.Row(c).
		FillWidth().
		Height(40).
		AlignItems(ui.Center).
		Padding(0, 12).
		Gap(12).
		Background(tok.Raised).
		BorderWidth(0, 0, 1, 0).
		BorderColor(tok.LineSubtle).
		Children(func() {
			if opts.Selectable && st != nil {
				selCount := 0
				for _, idx := range order {
					if st.Selected[rowKey(rows[idx], idx, opts)] {
						selCount++
					}
				}
				tri := ui.CheckOff
				if selCount > 0 && selCount == len(order) {
					tri = ui.CheckOn
				} else if selCount > 0 {
					tri = ui.CheckMixed
				}
				ui.Box(c).Width(28).Center().Shrink(0).Children(func() {
					cb := satin.CheckboxTri(c, &tri, "")
					if cb.Changed() {
						if tri == ui.CheckOn {
							for _, idx := range order {
								st.Selected[rowKey(rows[idx], idx, opts)] = true
							}
						} else {
							for _, idx := range order {
								delete(st.Selected, rowKey(rows[idx], idx, opts))
							}
						}
					}
				})
			}

			for _, col := range cols {
				cDef := col
				cid := colID(cDef)
				cell := colBox(c, cDef)
				cell.Children(func() {
					if cDef.Sortable && st != nil {
						active := st.Sort.Column == cid
						btn := ui.ButtonBase(c).
							Height(24).
							Padding(0, 6).
							AlignItems(ui.Center).
							Gap(4).
							Radius(tok.Radii.SM).
							Cursor(ui.CursorPointer).
							Transition(motion.HoverColors())
						fg := tok.TextTertiary
						if active {
							fg = tok.TextPrimary
						} else if btn.Hovered() {
							fg = tok.TextSecondary
							btn = btn.Background(tok.BtnGhostHover)
						}
						btn.Children(func() {
							if cDef.Numeric || cDef.Align == ui.End {
								if active {
									ic := icons.ArrowUp
									if st.Sort.Descending {
										ic = icons.ArrowDown
									}
									icons.View(c, ic, 12, fg)
								}
								ui.Text(c, cDef.Title).FontSize(tok.Type.Caption).FontWeight(500).TextColor(fg).SingleLine()
							} else {
								ui.Text(c, cDef.Title).FontSize(tok.Type.Caption).FontWeight(500).TextColor(fg).SingleLine()
								if active {
									ic := icons.ArrowUp
									if st.Sort.Descending {
										ic = icons.ArrowDown
									}
									icons.View(c, ic, 12, fg)
								}
							}
						})
						if btn.Clicked() {
							if st.Sort.Column != cid {
								st.Sort.Column = cid
								st.Sort.Descending = false
							} else if !st.Sort.Descending {
								st.Sort.Descending = true
							} else {
								st.Sort.Column = ""
								st.Sort.Descending = false
							}
						}
					} else if cDef.Title != "" {
						ui.Text(c, cDef.Title).FontSize(tok.Type.Caption).FontWeight(500).TextColor(tok.TextTertiary).SingleLine()
					}
				})
			}
		})
}

func renderRow[T any](c *ui.Context, st *State, cols []Column[T], item T, origIdx int, isLast bool, h float32, opts Options[T]) {
	tok := theme.Of(c)
	key := rowKey(item, origIdx, opts)
	selected := st != nil && st.Selected[key]

	rowEl := ui.Row(c).
		FillWidth().
		Height(h).
		AlignItems(ui.Center).
		Padding(0, 12).
		Gap(12).
		Transition(motion.HoverColors())
	if !isLast {
		rowEl = rowEl.BorderWidth(0, 0, 1, 0).BorderColor(tok.LineSubtle)
	}
	bg := tok.Raised
	if selected {
		bg = tok.FillActiveSolid
	} else if rowEl.Hovered() {
		bg = tok.FillHoverSolid
	}
	rowEl = rowEl.Background(bg)
	if opts.OnRowClick != nil {
		rowEl = rowEl.Cursor(ui.CursorPointer)
	}

	rowEl.Children(func() {
		if opts.Selectable && st != nil {
			checked := selected
			ui.Box(c).Width(28).Center().Shrink(0).Children(func() {
				cb := satin.Checkbox(c, &checked, "")
				if cb.Changed() {
					if checked {
						st.Selected[key] = true
					} else {
						delete(st.Selected, key)
					}
				}
			})
		}
		for _, col := range cols {
			cell := colBox(c, col)
			cell.Children(func() {
				if col.Render != nil {
					col.Render(c, item, origIdx)
				}
			})
		}
	})
	if opts.OnRowClick != nil && rowEl.Clicked() {
		opts.OnRowClick(item, origIdx)
	}
}

func colBox[T any](c *ui.Context, col Column[T]) ui.Element {
	cell := ui.Row(c).AlignItems(ui.Center)
	if col.Width > 0 {
		cell = cell.Width(col.Width).Shrink(0)
	} else {
		cell = cell.Grow(1).Shrink(1)
		if col.MinWidth > 0 {
			cell = cell.MinWidth(col.MinWidth)
		}
	}
	if col.Numeric || col.Align == ui.End {
		cell = cell.Justify(ui.End)
	} else if col.Align == ui.Center {
		cell = cell.Justify(ui.Center)
	}
	return cell
}
