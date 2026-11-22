// Package table 提供 Satin 原生表格（简单表 SimpleTable、十万/百万行虚拟数据表格 DataGrid 与虚拟列表 VList）。
//
// 所有表格统一支持：自定义列、表头单行不折行、数字列等宽右对齐、排序、勾选、
// 以及空状态（带清除筛选）/ 加载中骨架 / 出错重试三套状态层；绝不显示调试耗时等 AI 味文案。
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

// State 持有虚拟数据表格的跨帧滚动、排序与选中状态（存在应用状态结构体中）。
type State struct {
	List       ui.ListState
	Sort       ui.SortOrder
	Selected   map[string]bool
	RowHovered int
}

// Options 数据表格配置。
type Options[T any] struct {
	Key        func(T) string // 行唯一主键（用于勾选与稳定渲染）
	Selectable bool           // 是否在最左侧显示勾选列
	Loading    bool
	Error      string
	EmptyTitle string
	EmptyDesc  string
	OnClear    func() // 空状态时显示「清除筛选」按钮
	OnRetry    func() // 出错状态时显示「重试」按钮
	OnRowClick func(row T, index int)
	Height     float32 // 固定高度（虚拟滚动必需，默认 360）
}

// DataGrid 虚拟化高性能数据表格（底层基于 MyGo ui.Table，支持十万/百万行 O(1) 视口渲染、列宽拖拽与表头排序）。
func DataGrid[T any](c *ui.Context, st *State, cols []Column[T], rows []T, opts Options[T]) ui.Element {
	tok := theme.Of(c)
	h := opts.Height
	if h <= 0 {
		h = 360
	}
	if st.Selected == nil {
		st.Selected = map[string]bool{}
	}

	wrap := ui.Column(c).
		FillWidth().
		Height(h).
		Radius(tok.Radii.LG).
		Background(tok.Raised).
		Border(1, tok.CardLine).
		Clip()

	wrap.Children(func() {
		// 1. 加载态：5 行柔和骨架
		if opts.Loading {
			ui.Column(c).Fill().Padding(16).Gap(12).Children(func() {
				satin.Skeleton(c, 0, 26, tok.Radii.SM)
				for i := 0; i < 5; i++ {
					satin.Skeleton(c, 0, 32, tok.Radii.SM)
				}
			})
			return
		}
		// 2. 出错态：清晰报错 + 重试按钮
		if opts.Error != "" {
			ui.Box(c).Fill().Center().Children(func() {
				satin.Empty(c, satin.EmptyOptions{
					Icon:        icons.CircleAlert,
					Title:       "加载失败",
					Description: opts.Error,
					ActionLabel: "重试",
					OnAction:    opts.OnRetry,
				})
			})
			return
		}
		// 3. 空态：简洁提示 + 可选清除筛选
		if len(rows) == 0 {
			title := opts.EmptyTitle
			if title == "" {
				title = "没有符合条件的数据"
			}
			act := ""
			if opts.OnClear != nil {
				act = "清除筛选"
			}
			ui.Box(c).Fill().Center().Children(func() {
				satin.Empty(c, satin.EmptyOptions{
					Icon:        icons.Inbox,
					Title:       title,
					Description: opts.EmptyDesc,
					ActionLabel: act,
					OnAction:    opts.OnClear,
				})
			})
			return
		}

		// 构建索引视图以便表头排序不改动调用方原切片
		order := make([]int, len(rows))
		for i := range order {
			order[i] = i
		}
		st.List.Sort = &st.Sort
		if st.Sort.Column != "" {
			for _, col := range cols {
				cid := col.ID
				if cid == "" {
					cid = col.Title
				}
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
		}

		uiCols := make([]ui.TableColumn, 0, len(cols)+1)
		if opts.Selectable {
			uiCols = append(uiCols, ui.TableColumn{
				ID:    "_sel",
				Title: "",
				Width: 40,
				Fixed: true,
				Align: ui.Center,
			})
		}
		for _, col := range cols {
			align := col.Align
			if col.Numeric {
				align = ui.End
			}
			uiCols = append(uiCols, ui.TableColumn{
				ID:       col.ID,
				Title:    col.Title,
				Width:    col.Width,
				MinWidth: col.MinWidth,
				Align:    align,
				Sortable: col.Sortable,
				Fixed:    col.Fixed,
			})
		}

		if opts.Key != nil {
			st.List.Key = func(i int) any {
				if i < 0 || i >= len(order) {
					return i
				}
				return opts.Key(rows[order[i]])
			}
		}

		ui.Table(c, &st.List, uiCols, len(order), func(rowIdx, colIdx int) {
			if rowIdx < 0 || rowIdx >= len(order) {
				return
			}
			item := rows[order[rowIdx]]
			if opts.Selectable {
				if colIdx == 0 {
					key := fmt.Sprint(order[rowIdx])
					if opts.Key != nil {
						key = opts.Key(item)
					}
					checked := st.Selected[key]
					cb := satin.Checkbox(c, &checked, "")
					if cb.Changed() {
						if checked {
							st.Selected[key] = true
						} else {
							delete(st.Selected, key)
						}
					}
					return
				}
				colIdx--
			}
			if colIdx >= 0 && colIdx < len(cols) && cols[colIdx].Render != nil {
				cols[colIdx].Render(c, item, order[rowIdx])
			}
		}).Fill()
	})

	return wrap
}

// SimpleTable 轻量静态表格（适合 50 行以内的设置/账单/概览表，随内容撑开高度不产生双滚动条）。
func SimpleTable[T any](c *ui.Context, cols []Column[T], rows []T, opts Options[T]) ui.Element {
	tok := theme.Of(c)
	return ui.Column(c).
		FillWidth().
		Radius(tok.Radii.LG).
		Background(tok.Raised).
		Border(1, tok.CardLine).
		Clip().
		Children(func() {
			if opts.Loading {
				ui.Column(c).Padding(16).Gap(10).Children(func() {
					for i := 0; i < 4; i++ {
						satin.Skeleton(c, 0, 28, tok.Radii.SM)
					}
				})
				return
			}
			if opts.Error != "" {
				satin.Empty(c, satin.EmptyOptions{Icon: icons.CircleAlert, Title: "加载失败", Description: opts.Error, ActionLabel: "重试", OnAction: opts.OnRetry})
				return
			}
			if len(rows) == 0 {
				title := opts.EmptyTitle
				if title == "" {
					title = "暂无数据"
				}
				satin.Empty(c, satin.EmptyOptions{Icon: icons.Inbox, Title: title, Description: opts.EmptyDesc})
				return
			}

			// 表头（SingleLine 永不折行）
			ui.Row(c).
				FillWidth().
				AlignItems(ui.Center).
				Padding(9, 14).
				Gap(12).
				Background(tok.Sunken.Alpha(0.45)).
				BorderWidth(0, 0, 1, 0).
				BorderColor(tok.LineSubtle).
				Children(func() {
					for _, col := range cols {
						cell := ui.Box(c)
						if col.Width > 0 {
							cell = cell.Width(col.Width).Shrink(0)
						} else {
							cell = cell.Grow(1).Shrink(1)
						}
						if col.Numeric || col.Align == ui.End {
							cell = cell.AlignItems(ui.End)
						}
						cell.Children(func() {
							ui.Text(c, col.Title).FontSize(tok.Type.Caption).FontWeight(500).TextColor(tok.TextTertiary).SingleLine()
						})
					}
				})

			// 数据行
			for rIdx, item := range rows {
				idx := rIdx
				rowData := item
				rowEl := ui.Row(c).
					FillWidth().
					AlignItems(ui.Center).
					Padding(10, 14).
					Gap(12).
					Transition(motion.HoverColors())
				if rIdx < len(rows)-1 {
					rowEl = rowEl.BorderWidth(0, 0, 1, 0).BorderColor(tok.LineSubtle)
				}
				if rowEl.Hovered() {
					rowEl = rowEl.Background(tok.FillHover)
				}
				if opts.OnRowClick != nil {
					rowEl = rowEl.Cursor(ui.CursorPointer)
				}
				rowEl.Children(func() {
					for _, col := range cols {
						cell := ui.Box(c)
						if col.Width > 0 {
							cell = cell.Width(col.Width).Shrink(0)
						} else {
							cell = cell.Grow(1).Shrink(1)
						}
						if col.Numeric || col.Align == ui.End {
							cell = cell.AlignItems(ui.End)
						}
						cell.Children(func() {
							if col.Render != nil {
								col.Render(c, rowData, idx)
							}
						})
					}
				})
				if opts.OnRowClick != nil && rowEl.Clicked() {
					opts.OnRowClick(rowData, idx)
				}
			}
		})
}
