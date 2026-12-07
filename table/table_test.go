package table_test

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kittors/satin-mygo/avatars"
	"github.com/kittors/satin-mygo/internal/uitest"
	"github.com/kittors/satin-mygo/satin"
	"github.com/kittors/satin-mygo/table"
	"github.com/kittors/satin-mygo/theme"
)

type projectRow struct {
	ID     string
	Name   string
	Owner  string
	Shots  int
	Status string
	Tone   satin.Tone
}

func TestDataGridVirtual100kAndStates(t *testing.T) {
	// 构造 100,000 行测试虚拟滚动性能与正确性
	rows := make([]projectRow, 100_000)
	owners := []string{"林知远", "陈默", "苏晚晴", "陆川"}
	statuses := []struct {
		text string
		tone satin.Tone
	}{
		{"进行中", satin.ToneAccent},
		{"已完成", satin.ToneSuccess},
		{"待审核", satin.ToneWarning},
		{"已暂停", satin.ToneNeutral},
	}
	for i := range rows {
		st := statuses[i%len(statuses)]
		rows[i] = projectRow{
			ID:     fmt.Sprintf("P-%06d", i+1),
			Name:   fmt.Sprintf("候车厅第 %d 场分镜", i+1),
			Owner:  owners[i%len(owners)],
			Shots:  12 + (i*7)%120,
			Status: st.text,
			Tone:   st.tone,
		}
	}

	gridState := table.NewState()
	cols := []table.Column[projectRow]{
		{
			ID:       "name",
			Title:    "项目名称",
			Sortable: true,
			Less:     func(a, b projectRow) bool { return a.Name < b.Name },
			Render: func(r projectRow, _ int) {
				satin.Body(r.Name).Style(s.SingleLine(true))
			},
		},
		{
			ID:    "owner",
			Title: "负责人",
			Width: 130,
			Render: func(r projectRow, _ int) {
				ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
					avatars.View(avatars.Options{Seed: r.Owner, Size: 22})
					satin.Secondary(r.Owner).Style(s.SingleLine(true))
				})
			},
		},
		{
			ID:       "shots",
			Title:    "镜头数",
			Width:    90,
			Numeric:  true,
			Sortable: true,
			Less:     func(a, b projectRow) bool { return a.Shots < b.Shots },
			Render: func(r projectRow, _ int) {
				satin.Mono(fmt.Sprint(r.Shots)).Style(s.SingleLine(true))
			},
		},
		{
			ID:    "status",
			Title: "状态",
			Width: 100,
			Render: func(r projectRow, _ int) {
				satin.Badge(r.Status, satin.BadgeOptions{Tone: r.Tone, Dot: true})
			},
		},
	}

	curRows := ui.NewSignalFunc(rows, nil)
	loading := ui.NewSignal(false)
	errMsg := ui.NewSignal("")
	cleared := false
	retried := false

	tt := uitest.New(820, 460, func() {
		theme.Apply()
		ui.Column().Style(
			s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Gap(12),
			theme.Style(func(tok *theme.Tokens) s.Attr { return s.Background(tok.Canvas) }),
		).Children(func() {
			satin.H3("虚拟数据表格（100,000 行）")
			table.DataGrid(gridState, cols, curRows, table.Options[projectRow]{
				Key:           func(r projectRow) string { return r.ID },
				Selectable:    true,
				Height:        380,
				LoadingSignal: loading,
				ErrorSignal:   errMsg,
				OnClear:       func() { cleared = true },
				OnRetry:       func() { retried = true },
			})
		})
	})

	cam := uitest.NewCam(t, tt, 2)
	cam.LightDark("datagrid-100k")

	// 测试 10 万行滚轮滑动顺畅
	tt.Scroll(ui.Point{X: 400, Y: 240}, 0, -600)
	tt.Frame()
	if !tt.HasText("镜头数") {
		t.Errorf("滚动后表头「镜头数」应保持可见")
	}

	// 测试空状态 + 清除筛选回调
	curRows.Set(nil)
	tt.Frame()
	if !tt.HasText("清除筛选") {
		t.Fatalf("空状态未显示「清除筛选」")
	}
	_ = tt.Click("清除筛选")
	tt.Frame()
	if !cleared {
		t.Errorf("点击「清除筛选」未触发 OnClear")
	}

	// 测试出错状态 + 重试回调
	errMsg.Set("本地索引读取中断")
	tt.Frame()
	_ = tt.Click("重试")
	tt.Frame()
	if !retried {
		t.Errorf("点击「重试」未触发 OnRetry")
	}
	uitest.AssertClean(t, tt)
}
