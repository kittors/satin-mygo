package table_test

import (
	"fmt"
	"testing"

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

	var gridState table.State
	cols := []table.Column[projectRow]{
		{
			ID:       "name",
			Title:    "项目名称",
			Sortable: true,
			Less:     func(a, b projectRow) bool { return a.Name < b.Name },
			Render: func(c *ui.Context, r projectRow, _ int) {
				satin.Body(c, r.Name).SingleLine()
			},
		},
		{
			ID:    "owner",
			Title: "负责人",
			Width: 130,
			Render: func(c *ui.Context, r projectRow, _ int) {
				ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
					avatars.View(c, avatars.Options{Seed: r.Owner, Size: 22})
					satin.Secondary(c, r.Owner).SingleLine()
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
			Render: func(c *ui.Context, r projectRow, _ int) {
				satin.Mono(c, fmt.Sprint(r.Shots)).SingleLine()
			},
		},
		{
			ID:    "status",
			Title: "状态",
			Width: 100,
			Render: func(c *ui.Context, r projectRow, _ int) {
				satin.Badge(c, r.Status, satin.BadgeOptions{Tone: r.Tone, Dot: true})
			},
		},
	}

	mode := "data" // data / empty / loading / error
	cleared := false
	retried := false

	tt := uitest.New(820, 460, func(c *ui.Context) {
		tok := theme.Apply(c)
		ui.Column(c).Fill().Background(tok.Canvas).Padding(20).Gap(12).Children(func() {
			satin.H3(c, "虚拟数据表格（100,000 行）")
			var curRows []projectRow
			opts := table.Options[projectRow]{
				Key:        func(r projectRow) string { return r.ID },
				Selectable: true,
				Height:     380,
				OnClear:    func() { cleared = true },
				OnRetry:    func() { retried = true },
			}
			switch mode {
			case "data":
				curRows = rows
			case "loading":
				opts.Loading = true
			case "error":
				opts.Error = "本地索引读取中断"
			}
			table.DataGrid(c, &gridState, cols, curRows, opts)
		})
	})

	cam := uitest.NewCam(t, tt, 2)
	cam.LightDark("datagrid-100k")

	// 测试 10 万行滚轮滑动顺畅
	tt.Scroll(400, 240, 0, -600)
	tt.Frame()
	if !tt.HasText("镜头数") {
		t.Errorf("滚动后表头「镜头数」应保持可见")
	}

	// 测试空状态 + 清除筛选回调
	mode = "empty"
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
	mode = "error"
	tt.Frame()
	_ = tt.Click("重试")
	tt.Frame()
	if !retried {
		t.Errorf("点击「重试」未触发 OnRetry")
	}
}
