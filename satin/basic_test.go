package satin_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/kittors/satin-mygo/avatars"
	"github.com/kittors/satin-mygo/icons"
	"github.com/kittors/satin-mygo/internal/uitest"
	"github.com/kittors/satin-mygo/satin"
	"github.com/kittors/satin-mygo/theme"
)

func TestSmartColsAvoidsOrphans(t *testing.T) {
	if got := satin.SmartCols(4, 3); got != 2 {
		t.Fatalf("4 项上限 3 列应排 2 列防 3+1 孤儿，实际 %d", got)
	}
	if got := satin.SmartCols(6, 3); got != 3 {
		t.Fatalf("6 项上限 3 列应排 3 列，实际 %d", got)
	}
	if got := satin.SmartCols(5, 4); got != 3 {
		t.Fatalf("5 项上限 4 列应排 3 列防 4+1 孤儿，实际 %d", got)
	}
}

func TestBasicComponentsAndButtonPressFilm(t *testing.T) {
	clicks := 0
	chipSelected := true
	bannerDismissed := false
	num := 1280.0

	tt := uitest.New(760, 520, func(c *ui.Context) {
		tok := theme.Apply(c)
		ui.Column(c).Fill().Background(tok.Canvas).Padding(tok.Space.PadPanel).Gap(tok.Space.GapGroup).Children(func() {
			// 页头与排版
			ui.Row(c).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
				ui.Column(c).Gap(4).Children(func() {
					satin.H2(c, "基础与展示组件")
					satin.Secondary(c, "单源令牌、苹果克制层级与语义色")
				})
				ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
					satin.Kbd(c, "⌘K")
					satin.Code(c, "satin-mygo")
					satin.Link(c, "查看规范", func() {})
				})
			})

			// 按钮层级 + 图标按钮
			satin.Card(c, satin.CardOptions{Title: "按钮与动作"}, func() {
				ui.Row(c).Wrap().AlignItems(ui.Center).Gap(8).Children(func() {
					satin.Button(c, "主要操作", satin.ButtonOptions{Variant: satin.ButtonPrimary, Icon: icons.Plus, OnClick: func() { clicks++; num += 42 }})
					satin.Button(c, "次要描边", satin.ButtonOptions{Variant: satin.ButtonOutline})
					satin.Button(c, "柔和按钮", satin.ButtonOptions{Variant: satin.ButtonSoft})
					satin.Button(c, "幽灵按钮", satin.ButtonOptions{Variant: satin.ButtonGhost})
					satin.Button(c, "危险确认", satin.ButtonOptions{Variant: satin.ButtonDanger})
					satin.Button(c, "删除草稿", satin.ButtonOptions{Variant: satin.ButtonDangerSoft})
					satin.IconButton(c, icons.Settings, "设置")
					satin.IconButton(c, icons.Search, "搜索", satin.IconButtonOptions{Outlined: true})
				})
			})

			// 徽标、标签、芯片、头像与进度
			satin.Card(c, satin.CardOptions{Title: "状态、头像与反馈"}, func() {
				ui.Column(c).Gap(12).Children(func() {
					ui.Row(c).Wrap().AlignItems(ui.Center).Gap(8).Children(func() {
						satin.Badge(c, "进行中", satin.BadgeOptions{Tone: satin.ToneAccent, Dot: true})
						satin.Badge(c, "已完成", satin.BadgeOptions{Tone: satin.ToneSuccess, Dot: true})
						satin.Badge(c, "待审核", satin.BadgeOptions{Tone: satin.ToneWarning, Dot: true})
						satin.Badge(c, "异常", satin.BadgeOptions{Tone: satin.ToneDanger, Dot: true})
						satin.Badge(c, "已暂停", satin.BadgeOptions{Tone: satin.ToneNeutral, Dot: true})
						satin.Tag(c, "分镜", satin.TagOptions{Removable: true})
						satin.Chip(c, "高优", &chipSelected, icons.Check)
						avatars.View(c, avatars.Options{Seed: "林知远", Size: 28, Status: avatars.StatusOnline})
						satin.NumFlow(c, "kpi", num, "%.0f", 20)
					})
					satin.Progress(c, 0.68, satin.ProgressOptions{Tone: satin.ToneSuccess, ShowValue: true})
					satin.Banner(c, satin.BannerOptions{
						Tone:      satin.ToneWarning,
						Title:     "本地草稿尚未归档",
						Message:   "关闭窗口前可随时导出为归档包。",
						Action:    "立即归档",
						Dismissed: &bannerDismissed,
					})
				})
			})
		})
	})

	cam := uitest.NewCam(t, tt, 2)
	cam.LightDark("basic-overview")

	// 逐帧验证主按钮按下缩放（0.97）与点击回调
	r := uitest.Find(t, tt, "主要操作")
	cx, cy := uitest.Center(r)
	frames := cam.Film("primary-press", uitest.Around(r, 12), 10, uitest.FrameStep, func(i int) {
		switch i {
		case 1:
			tt.Move(cx, cy)
		case 3:
			tt.Press(cx, cy)
		case 6:
			tt.Release(cx, cy)
		}
	})
	if len(frames) != 10 {
		t.Fatalf("应生成 10 帧，实际 %d", len(frames))
	}
	if clicks != 1 {
		t.Fatalf("主按钮点击次数应为 1，实际 %d", clicks)
	}
	if uitest.PixelDiffRatio(frames[0].Img, frames[5].Img) == 0 {
		t.Errorf("主按钮按下态第 5 帧相对静息第 0 帧无像素变化，按下缩放/颜色未生效")
	}
}
