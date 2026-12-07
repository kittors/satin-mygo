// Package table 提供 Satin 原生表格（简单表 SimpleTable、十万/百万行虚拟数据表格 DataGrid 与虚拟列表 VList）。
//
// 严格对齐 Web data.css 规范：
//   - 0 表头竖线，表头 40px 同色底 + 1px 底横线，数据行 48px（紧凑 36px）+ 1px 行间细横线（末行无底线）；
//   - 表头单行不折行、数字列等宽右对齐、点击表头排序、全选三态框 + 行勾选；
//   - 空状态（带「清除筛选」）/ 加载中骨架 / 出错重试三套状态层；绝不显示调试耗时等 AI 味文案；
//   - DataGrid 底层基于 MyGo 1.0 ui.List O(1) 视口虚拟滚动，十万行瞬时渲染且保持 100% Satin 视觉。
package table

import (
	"fmt"
	"sort"

	s "github.com/egoist/mygo/style"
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
	Align    s.Alignment
	Numeric  bool // true 时自动右对齐并建议在 Cell 内用等宽数字
	Sortable bool
	Fixed    bool
	Less     func(a, b T) bool // 排序比较函数（升序）
	Render   func(row T, index int)
}

// State 持有表格的跨组件排序与多选信号状态（零值可用，调用 NewState 亦可提前创建）。
type State struct {
	Sort     *ui.Signal[ui.SortOrder]
	Selected *ui.Set[string]
}

// NewState 创建一个已初始化信号的表格状态。
func NewState() *State {
	return &State{
		Sort:     ui.NewSignal(ui.SortOrder{}),
		Selected: ui.NewSet[string](),
	}
}

func ensureState(st *State) *State {
	if st == nil {
		return NewState()
	}
	if st.Sort == nil {
		st.Sort = ui.NewSignal(ui.SortOrder{})
	}
	if st.Selected == nil {
		st.Selected = ui.NewSet[string]()
	}
	return st
}

// Options 数据表格配置。
type Options[T any] struct {
	Key           func(T) string // 行唯一主键（用于勾选与稳定渲染）
	Selectable    bool           // 是否在最左侧显示勾选列（含表头全选框）
	Compact       bool           // true 时行高 36px，否则默认 48px
	Loading       bool
	LoadingSignal *ui.Signal[bool] // 可选响应式加载态信号
	Error         string
	ErrorSignal   *ui.Signal[string] // 可选响应式错误文案信号
	EmptyTitle    string
	EmptyDesc     string
	OnClear       func() // 空状态时显示「清除筛选」按钮
	OnRetry       func() // 出错状态时显示「重试」按钮
	OnRowClick    func(row T, index int)
	Height        float32 // DataGrid 固定视口高度（虚拟滚动必需，默认 360）
}

type indexedRow[T any] struct {
	item    T
	origIdx int
	visIdx  int
	isLast  bool
	key     string
}

func readList[T any, V ui.ListValue[T]](v V) []T {
	switch x := any(v).(type) {
	case []T:
		return x
	case func() []T:
		if x == nil {
			return nil
		}
		return x()
	case *ui.Signal[[]T]:
		if x == nil {
			return nil
		}
		return x.Get()
	case *ui.Memo[[]T]:
		if x == nil {
			return nil
		}
		return x.Get()
	case *ui.Async[[]T]:
		if x == nil {
			return nil
		}
		return x.Get()
	default:
		return nil
	}
}

type tableViewState uint8

const (
	viewData tableViewState = iota
	viewLoading
	viewError
	viewEmpty
)

func computeViewState[T any, V ui.ListValue[T]](rows V, opts Options[T]) tableViewState {
	loading := opts.Loading
	if opts.LoadingSignal != nil {
		loading = opts.LoadingSignal.Get()
	}
	if loading {
		return viewLoading
	}
	errMsg := opts.Error
	if opts.ErrorSignal != nil {
		errMsg = opts.ErrorSignal.Get()
	}
	if errMsg != "" {
		return viewError
	}
	if len(readList[T](rows)) == 0 {
		return viewEmpty
	}
	return viewData
}

func currentError[T any](opts Options[T]) string {
	if opts.ErrorSignal != nil {
		return opts.ErrorSignal.Peek()
	}
	return opts.Error
}

// DataGrid 虚拟化高性能数据表格（基于 ui.List O(1) 视口虚拟滚动，支持十万/百万行、表头排序、全选与三套状态层，严格无竖线）。
func DataGrid[T any, V ui.ListValue[T]](st *State, cols []Column[T], rows V, opts Options[T]) ui.Element {
	st = ensureState(st)
	h := opts.Height
	if h <= 0 {
		h = 360
	}
	rowH := rowHeight(opts.Compact)

	ordered := ui.NewMemoFunc(func() []indexedRow[T] {
		return buildOrderedRows(st, cols, readList[T](rows), opts)
	}, nil)

	wrap := ui.Column().Style(
		s.Width(s.Fill), s.Height(h), s.BorderWidth(1), s.Overflow(s.Clip),
		theme.Style(func(tok *theme.Tokens) s.Attr {
			return s.Of(s.Radius(tok.Radii.LG), s.Background(tok.Raised), s.BorderColor(tok.LineSubtle))
		}),
	)

	wrap.Children(func() {
		ui.DynamicOn(func() tableViewState {
			return computeViewState[T](rows, opts)
		}, func(vs tableViewState) {
			if vs != viewData {
				renderTableState(vs, opts, true)
				return
			}
			renderHeader(st, cols, ordered, opts)
			ui.List(ordered, func(r indexedRow[T]) string {
				return r.key
			}, func(r indexedRow[T], _ ui.ListRow) {
				renderRow(st, cols, r, rowH, opts)
			}).RowHeight(rowH).Style(s.Grow(1), s.Width(s.Fill))
		})
	})

	return wrap
}

// SimpleTable 轻量自适应表格（适合 50 行以内的常规后台列表/设置/账单表：自适应内容高度不留空盒、0 竖线、1px 行横线、支持排序勾选与三套状态层）。
func SimpleTable[T any, V ui.ListValue[T]](cols []Column[T], rows V, opts Options[T], state ...*State) ui.Element {
	var st *State
	if len(state) > 0 && state[0] != nil {
		st = ensureState(state[0])
	}
	rowH := rowHeight(opts.Compact)

	ordered := ui.NewMemoFunc(func() []indexedRow[T] {
		return buildOrderedRows(st, cols, readList[T](rows), opts)
	}, nil)

	return ui.Column().Style(
		s.Width(s.Fill), s.BorderWidth(1), s.Overflow(s.Clip),
		theme.Style(func(tok *theme.Tokens) s.Attr {
			return s.Of(s.Radius(tok.Radii.LG), s.Background(tok.Raised), s.BorderColor(tok.LineSubtle))
		}),
	).Children(func() {
		ui.DynamicOn(func() tableViewState {
			return computeViewState[T](rows, opts)
		}, func(vs tableViewState) {
			if vs != viewData {
				renderTableState(vs, opts, false)
				return
			}
			renderHeader(st, cols, ordered, opts)
			ui.For(ordered, func(r indexedRow[T]) string {
				return r.key
			}, func(r indexedRow[T]) {
				renderRow(st, cols, r, rowH, opts)
			})
		})
	})
}

func rowHeight(compact bool) float32 {
	if compact {
		return 36
	}
	return 48
}

func renderTableState[T any](vs tableViewState, opts Options[T], fill bool) {
	wrapBox := func(fn func()) {
		attrs := []s.Attr{s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center)}
		if fill {
			attrs = append(attrs, s.Height(s.Fill), s.Grow(1))
		} else {
			attrs = append(attrs, s.Padding(24, 16))
		}
		ui.Box().Style(attrs...).Children(fn)
	}
	switch vs {
	case viewLoading:
		attrs := []s.Attr{s.Width(s.Fill), s.Padding(16), s.Gap(12)}
		if fill {
			attrs = append(attrs, s.Height(s.Fill), s.Grow(1))
		}
		ui.Column().Style(attrs...).Children(func() {
			satin.Skeleton(0, 20, theme.RadiusSM)
			for i := 0; i < 5; i++ {
				satin.Skeleton(0, 28, theme.RadiusSM)
			}
		})
	case viewError:
		wrapBox(func() {
			satin.Empty(satin.EmptyOptions{
				Icon:        icons.CircleAlert,
				Title:       "加载失败",
				Description: currentError(opts),
				ActionLabel: "重试",
				OnAction:    opts.OnRetry,
			})
		})
	case viewEmpty:
		title := opts.EmptyTitle
		if title == "" {
			title = "没有符合条件的数据"
		}
		act := ""
		if opts.OnClear != nil {
			act = "清除筛选"
		}
		wrapBox(func() {
			satin.Empty(satin.EmptyOptions{
				Icon:        icons.Inbox,
				Title:       title,
				Description: opts.EmptyDesc,
				ActionLabel: act,
				OnAction:    opts.OnClear,
			})
		})
	}
}

func buildOrderedRows[T any](st *State, cols []Column[T], rows []T, opts Options[T]) []indexedRow[T] {
	n := len(rows)
	order := make([]int, n)
	for i := range order {
		order[i] = i
	}
	if st != nil && st.Sort != nil {
		curSort := st.Sort.Get()
		if curSort.Column != "" {
			for _, col := range cols {
				if colID(col) == curSort.Column && col.Less != nil {
					desc := curSort.Descending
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
	}
	out := make([]indexedRow[T], n)
	for visIdx, origIdx := range order {
		item := rows[origIdx]
		out[visIdx] = indexedRow[T]{
			item:    item,
			origIdx: origIdx,
			visIdx:  visIdx,
			isLast:  visIdx == n-1,
			key:     rowKey(item, origIdx, opts),
		}
	}
	return out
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

func renderHeader[T any](st *State, cols []Column[T], ordered *ui.Memo[[]indexedRow[T]], opts Options[T]) {
	ui.Row().Style(
		s.Width(s.Fill), s.Height(40), s.Align(s.Center),
		s.Padding(0, 12), s.Gap(12), s.BorderWidth(0, 0, 1, 0),
		theme.Style(func(tok *theme.Tokens) s.Attr {
			return s.Of(s.Background(tok.Raised), s.BorderColor(tok.LineSubtle))
		}),
	).Children(func() {
		if opts.Selectable && st != nil {
			tri := ui.NewSignal(ui.CheckOff)
			ui.Watch(func() ui.CheckState {
				list := ordered.Get()
				if len(list) == 0 {
					return ui.CheckOff
				}
				selCount := 0
				for _, r := range list {
					if st.Selected.Has(r.key) {
						selCount++
					}
				}
				if selCount == 0 {
					return ui.CheckOff
				}
				if selCount == len(list) {
					return ui.CheckOn
				}
				return ui.CheckMixed
			}, func(next, _ ui.CheckState) {
				tri.Set(next)
			})

			ui.Box().Style(s.Width(28), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true)).Children(func() {
				satin.CheckboxTri(tri, "").OnChange(func() {
					list := ordered.Peek()
					if tri.Peek() == ui.CheckOn {
						for _, r := range list {
							st.Selected.Add(r.key)
						}
					} else {
						for _, r := range list {
							st.Selected.Delete(r.key)
						}
					}
				})
			})
		}

		for _, col := range cols {
			cDef := col
			cid := colID(cDef)
			cell := colBox(cDef)
			cell.Children(func() {
				if cDef.Sortable && st != nil {
					isActive := func() bool { return st.Sort.Get().Column == cid }
					btn := ui.ButtonBase().Style(
						s.Height(24), s.Padding(0, 6), s.Align(s.Center), s.Gap(4), s.Cursor(s.CursorPointer),
						motion.HoverColors(),
						theme.Style(func(tok *theme.Tokens) s.Attr {
							if isActive() {
								return s.Of(s.Radius(tok.Radii.SM), s.TextColor(tok.TextPrimary))
							}
							return s.Of(
								s.Radius(tok.Radii.SM),
								s.TextColor(tok.TextTertiary),
								s.Hover(s.Background(tok.BtnGhostHover), s.TextColor(tok.TextSecondary)),
							)
						}),
					).OnClick(func() {
						cur := st.Sort.Peek()
						if cur.Column != cid {
							st.Sort.Set(ui.SortOrder{Column: cid, Descending: false})
						} else if !cur.Descending {
							st.Sort.Set(ui.SortOrder{Column: cid, Descending: true})
						} else {
							st.Sort.Set(ui.SortOrder{})
						}
					})
					sortIcon := func() {
						ui.Show(isActive, func() {
							ui.Icon(func() *ui.SVG {
								if st.Sort.Get().Descending {
									return icons.SVG(icons.ArrowDown)
								}
								return icons.SVG(icons.ArrowUp)
							}).Style(s.Width(12), s.Height(12), s.NoShrink(true))
						})
					}
					titleText := func() {
						ui.Text(cDef.Title).Style(
							s.FontWeight(500), s.SingleLine(true),
							theme.Style(func(tok *theme.Tokens) s.Attr { return s.FontSize(tok.Type.Caption) }),
						)
					}
					btn.Children(func() {
						if cDef.Numeric || cDef.Align == s.End {
							sortIcon()
							titleText()
						} else {
							titleText()
							sortIcon()
						}
					})
				} else if cDef.Title != "" {
					ui.Text(cDef.Title).Style(
						s.FontWeight(500), s.SingleLine(true),
						theme.Style(func(tok *theme.Tokens) s.Attr {
							return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextTertiary))
						}),
					)
				}
			})
		}
	})
}

func renderRow[T any](st *State, cols []Column[T], r indexedRow[T], h float32, opts Options[T]) {
	attrs := []s.Attr{
		s.Width(s.Fill), s.Height(h), s.Align(s.Center), s.Padding(0, 12), s.Gap(12),
		motion.HoverColors(),
		theme.Style(func(tok *theme.Tokens) s.Attr {
			sel := st != nil && st.Selected.Has(r.key)
			rowAttrs := make([]s.Attr, 0, 5)
			if !r.isLast {
				rowAttrs = append(rowAttrs, s.BorderWidth(0, 0, 1, 0), s.BorderColor(tok.LineSubtle))
			}
			if sel {
				rowAttrs = append(rowAttrs, s.Background(tok.FillActiveSolid))
			} else {
				rowAttrs = append(rowAttrs, s.Background(tok.Raised), s.Hover(s.Background(tok.FillHoverSolid)))
			}
			return s.Of(rowAttrs...)
		}),
	}
	if opts.OnRowClick != nil {
		attrs = append(attrs, s.Cursor(s.CursorPointer))
	}

	rowEl := ui.Row().Style(attrs...)
	if opts.OnRowClick != nil {
		rowEl.OnClick(func() { opts.OnRowClick(r.item, r.origIdx) })
	}

	rowEl.Children(func() {
		if opts.Selectable && st != nil {
			checked := ui.NewSignal(ui.Untrack(func() bool { return st.Selected.Has(r.key) }))
			ui.Watch(func() bool { return st.Selected.Has(r.key) }, func(has, _ bool) {
				checked.Set(has)
			})
			ui.Box().Style(s.Width(28), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true)).Children(func() {
				satin.Checkbox(checked, "").OnChange(func() {
					if checked.Peek() {
						st.Selected.Add(r.key)
					} else {
						st.Selected.Delete(r.key)
					}
				})
			})
		}
		for _, col := range cols {
			cDef := col
			cell := colBox(cDef)
			cell.Children(func() {
				if cDef.Render != nil {
					cDef.Render(r.item, r.origIdx)
				}
			})
		}
	})
}

func colBox[T any](col Column[T]) ui.Element {
	attrs := []s.Attr{s.Align(s.Center)}
	if col.Width > 0 {
		attrs = append(attrs, s.Width(col.Width), s.NoShrink(true))
	} else {
		attrs = append(attrs, s.Grow(1), s.Shrink(1))
		if col.MinWidth > 0 {
			attrs = append(attrs, s.MinWidth(col.MinWidth))
		}
	}
	if col.Numeric || col.Align == s.End {
		attrs = append(attrs, s.Justify(s.End))
	} else if col.Align == s.Center {
		attrs = append(attrs, s.Justify(s.Center))
	}
	return ui.Row().Style(attrs...)
}
