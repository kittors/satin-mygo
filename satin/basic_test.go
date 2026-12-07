package satin_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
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
	chipSelected := ui.NewSignal(true)
	bannerDismissed := ui.NewSignal(false)
	num := ui.NewSignal(1280.0)

	tt := uitest.New(760, 520, func() {
		theme.Apply()
		ui.Column().Style(
			s.Width(s.Fill), s.Height(s.Fill),
			theme.Style(func(tok *theme.Tokens) s.Attr {
				return s.Of(s.Background(tok.Canvas), s.Padding(tok.Space.PadPanel), s.Gap(tok.Space.GapGroup))
			}),
		).Children(func() {
			// 页头与排版
			ui.Row().Style(s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
				ui.Column().Style(s.Gap(4)).Children(func() {
					satin.H2("基础与展示组件")
					satin.Secondary("单源令牌、苹果克制层级与语义色")
				})
				ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
					satin.Kbd("⌘K")
					satin.Code("satin-mygo")
					satin.Link("查看规范", func() {})
				})
			})

			// 按钮层级 + 图标按钮
			satin.Card(satin.CardOptions{Title: "按钮与动作"}, func() {
				ui.Row().Style(s.Wrap(true), s.Align(s.Center), s.Gap(8)).Children(func() {
					satin.Button("主要操作", satin.ButtonOptions{
						Variant: satin.ButtonPrimary,
						Icon:    icons.Plus,
						OnClick: func() {
							clicks++
							num.Set(num.Peek() + 42)
						},
					})
					satin.Button("次要描边", satin.ButtonOptions{Variant: satin.ButtonOutline})
					satin.Button("柔和按钮", satin.ButtonOptions{Variant: satin.ButtonSoft})
					satin.Button("幽灵按钮", satin.ButtonOptions{Variant: satin.ButtonGhost})
					satin.Button("危险确认", satin.ButtonOptions{Variant: satin.ButtonDanger})
					satin.Button("删除草稿", satin.ButtonOptions{Variant: satin.ButtonDangerSoft})
					satin.IconButton(icons.Settings, "设置")
					satin.IconButton(icons.Search, "搜索", satin.IconButtonOptions{Outlined: true})
				})
			})

			// 徽标、标签、芯片、头像与进度
			satin.Card(satin.CardOptions{Title: "状态、头像与反馈"}, func() {
				ui.Column().Style(s.Gap(12)).Children(func() {
					ui.Row().Style(s.Wrap(true), s.Align(s.Center), s.Gap(8)).Children(func() {
						satin.Badge("进行中", satin.BadgeOptions{Tone: satin.ToneAccent, Dot: true})
						satin.Badge("已完成", satin.BadgeOptions{Tone: satin.ToneSuccess, Dot: true})
						satin.Badge("待审核", satin.BadgeOptions{Tone: satin.ToneWarning, Dot: true})
						satin.Badge("异常", satin.BadgeOptions{Tone: satin.ToneDanger, Dot: true})
						satin.Badge("已暂停", satin.BadgeOptions{Tone: satin.ToneNeutral, Dot: true})
						satin.Tag("分镜", satin.TagOptions{Removable: true})
						satin.Chip("高优", chipSelected, icons.Check)
						avatars.View(avatars.Options{Seed: "林知远", Size: 28, Status: avatars.StatusOnline})
						satin.NumFlow("kpi", num, "%.0f", 20)
					})
					satin.Progress(0.68, satin.ProgressOptions{Tone: satin.ToneSuccess, ShowValue: true})
					satin.Banner(satin.BannerOptions{
						Tone:      satin.ToneWarning,
						Title:     "本地草稿尚未归档",
						Message:   "关闭窗口前可随时导出为归档包。",
						Action:    "立即归档",
						Dismissed: bannerDismissed,
					})
				})
			})
		})
	})

	cam := uitest.NewCam(t, tt, 2)
	cam.LightDark("basic-overview")

	// 逐帧验证主按钮按下缩放（0.97）与点击回调
	r := uitest.Find(t, tt, "主要操作")
	pt := uitest.Center(r)
	frames := cam.Film("primary-press", uitest.Around(r, 12), 10, uitest.FrameStep, func(i int) {
		switch i {
		case 1:
			tt.MoveTo(pt)
		case 3:
			tt.Press(pt, 0)
		case 6:
			tt.Release(pt)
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
	uitest.AssertClean(t, tt)
}
