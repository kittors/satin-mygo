package satin_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/kittors/satin-mygo/icons"
	"github.com/kittors/satin-mygo/internal/uitest"
	"github.com/kittors/satin-mygo/satin"
	"github.com/kittors/satin-mygo/theme"
)

func TestNavigationAndOverlays(t *testing.T) {
	activeNav := "projects"
	tab := 0
	page := 2
	collapsed := true
	dialogOpen := false
	drawerOpen := false
	menuOpen := false
	cmdOpen := false
	cmdQuery := ""
	executed := ""

	sections := []satin.SidebarSectionDef{
		{
			Title: "工作空间",
			Items: []satin.SidebarItemDef{
				{ID: "overview", Label: "概览", Icon: icons.LayoutDashboard},
				{ID: "projects", Label: "分镜项目", Icon: icons.Clapperboard, Badge: "12"},
				{ID: "assets", Label: "素材库", Icon: icons.Folder},
			},
		},
		{
			Title: "系统",
			Items: []satin.SidebarItemDef{
				{ID: "settings", Label: "设置", Icon: icons.Settings},
			},
		},
	}

	tt := uitest.New(960, 620, func(c *ui.Context) {
		tok := theme.Apply(c)
		ui.Row(c).Fill().Background(tok.Canvas).Children(func() {
			satin.Sidebar(c, 210, &activeNav, sections, func() {
				satin.H3(c, "镜序")
			}, func() {
				satin.Caption(c, "本地工作区")
			})

			ui.Column(c).Grow(1).FillHeight().Padding(20).Gap(16).Children(func() {
				satin.Breadcrumb(c, []string{"工作空间", "分镜项目", "候车厅"}, func(i int) {})
				satin.Toolbar(c, func() {
					satin.Tabs(c, &tab, "全部", "进行中", "已完成")
				}, func() {
					satin.MenuButton(c, "更多操作", &menuOpen, []satin.MenuItemDef{
						{Label: "导出分镜表", Icon: icons.Download, Shortcut: "⌘E", OnClick: func() { executed = "export" }},
						{Separator: true},
						{Label: "删除项目", Icon: icons.Trash2, Danger: true, OnClick: func() { executed = "delete" }},
					})
					satin.Button(c, "打开抽屉", satin.ButtonOptions{Variant: satin.ButtonOutline, OnClick: func() { drawerOpen = true }})
					satin.Button(c, "命令面板", satin.ButtonOptions{Variant: satin.ButtonSoft, Icon: icons.Command, OnClick: func() { cmdOpen = true }})
					satin.Button(c, "新建弹窗", satin.ButtonOptions{Variant: satin.ButtonPrimary, Icon: icons.Plus, OnClick: func() { dialogOpen = true }})
				})

				satin.Collapse(c, "高级导出参数", &collapsed, func() {
					satin.Secondary(c, "默认按 24fps 导出分镜编号与景别清单。")
				})

				ui.Row(c).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
					satin.ToastCard(c, satin.ToneSuccess, "已保存 18 个镜头", "撤销", func() {})
					satin.Pagination(c, &page, 9)
				})

				satin.NotifyCard(c, satin.ToneNeutral, "渲染队列完成", "第 3 集分镜预览已生成完毕。", "刚刚", func() {})
			})
		})

		satin.Dialog(c, &dialogOpen, satin.DialogOptions{
			Title:    "新建分镜项目",
			Subtitle: "填写项目名称后即可开始编排镜头",
			Footer: func() {
				satin.Button(c, "取消", satin.ButtonOptions{Variant: satin.ButtonOutline, OnClick: func() { dialogOpen = false }})
				satin.Button(c, "创建", satin.ButtonOptions{Variant: satin.ButtonPrimary, OnClick: func() { executed = "create"; dialogOpen = false }})
			},
		}, func() {
			satin.Secondary(c, "项目将保存在当前本地工作空间。")
		})

		satin.Drawer(c, &drawerOpen, satin.DrawerOptions{Title: "镜头属性"}, func() {
			satin.Secondary(c, "焦段 35mm，运动方式缓推。")
		})

		satin.CmdK(c, &cmdOpen, &cmdQuery, []satin.CmdItem{
			{ID: "new", Group: "项目", Title: "新建分镜项目", Icon: icons.Plus, Shortcut: "⌘N", Action: func() { executed = "cmd-new" }},
			{ID: "exp", Group: "导出", Title: "导出 PDF 分镜表", Icon: icons.Download, Action: func() { executed = "cmd-export" }},
		})
	})

	cam := uitest.NewCam(t, tt, 2)
	cam.LightDark("nav-overview")

	// 1. 测试侧栏切换
	if err := tt.Click("素材库"); err != nil {
		t.Fatalf("点击侧栏失败: %v", err)
	}
	tt.Frame()
	if activeNav != "assets" {
		t.Errorf("侧栏应切到 assets，实际 %q", activeNav)
	}

	// 2. 测试弹窗打开逐帧联系表 + Esc 关闭
	dialogFrames := cam.Film("dialog-open", ui.Rect{X: 200, Y: 100, W: 560, H: 400}, 10, uitest.FrameStep, func(i int) {
		if i == 1 {
			_ = tt.Click("新建弹窗")
		}
	})
	if !dialogOpen {
		t.Fatalf("点击「新建弹窗」后 dialogOpen 应为 true")
	}
	cam.Shot("dialog-opened")
	if uitest.PixelDiffRatio(dialogFrames[0].Img, dialogFrames[len(dialogFrames)-1].Img) == 0 {
		t.Errorf("弹窗打开前后画面无变化")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(240 * 1e6)
	tt.Frame()
	if dialogOpen {
		t.Errorf("按 Esc 后弹窗应关闭")
	}

	// 3. 测试命令面板过滤并执行
	if err := tt.Click("命令面板"); err != nil {
		t.Fatalf("点击命令面板失败: %v", err)
	}
	tt.Frame()
	if !cmdOpen {
		t.Fatalf("cmdOpen 应为 true")
	}
	tt.Type("PDF")
	tt.Frame()
	cam.Shot("cmdk-filtered")
	if err := tt.Click("导出 PDF 分镜表"); err != nil {
		t.Fatalf("点击命令条目失败: %v", err)
	}
	tt.Frame()
	if executed != "cmd-export" || cmdOpen {
		t.Errorf("命令面板执行异常: executed=%q cmdOpen=%v", executed, cmdOpen)
	}
}
