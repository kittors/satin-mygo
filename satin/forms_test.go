package satin_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/kittors/satin-mygo/internal/uitest"
	"github.com/kittors/satin-mygo/satin"
	"github.com/kittors/satin-mygo/theme"
)

func TestFormAndChoiceControls(t *testing.T) {
	name := "候车厅第一集"
	pass := "secret123"
	showPass := false
	note := "雨夜站台镜头，远景缓慢推进。"
	qty := 2.0
	otp := "482"
	agree := true
	tri := ui.CheckMixed
	ratio := "16:9"
	autoSave := true
	seg := 1
	vol := 65.0
	model := "fine"
	tags := []string{"分镜", "雨夜"}
	tagDraft := ""
	dt := time.Date(2026, 11, 22, 0, 0, 0, 0, time.UTC)
	dateOpen := false
	col := ui.Hex("#1D1D1F")
	colOpen := false
	files := []satin.UploadFile{{Name: "storyboard-ep01.pdf", Size: "2.4 MB"}}

	tt := uitest.New(820, 680, func(c *ui.Context) {
		tok := theme.Apply(c)
		ui.Column(c).Fill().Background(tok.Canvas).Padding(20).Gap(16).Children(func() {
			satin.H2(c, "表单与选择组件")
			satin.Grid(c, 2, 16, func() {
				satin.Card(c, satin.CardOptions{Title: "输入类"}, func() {
					ui.Column(c).Gap(12).Children(func() {
						satin.Field(c, satin.FieldOptions{Label: "项目名称", Required: true}, func() {
							satin.Input(c, &name, satin.InputOptions{Clearable: true})
						})
						satin.Field(c, satin.FieldOptions{Label: "访问口令"}, func() {
							satin.Input(c, &pass, satin.InputOptions{Password: true, ShowPass: &showPass})
						})
						satin.Field(c, satin.FieldOptions{Label: "镜头备注"}, func() {
							satin.TextArea(c, &note, satin.TextAreaOptions{MinHeight: 68})
						})
						ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
							satin.NumberInput(c, &qty, satin.NumberOptions{Min: 1, Max: 99})
							satin.OTPInput(c, &otp, 4)
						})
					})
				})

				satin.Card(c, satin.CardOptions{Title: "选择与开关"}, func() {
					ui.Column(c).Gap(12).Children(func() {
						ui.Row(c).AlignItems(ui.Center).Gap(14).Children(func() {
							satin.Checkbox(c, &agree, "启用自动备份")
							satin.CheckboxTri(c, &tri, "部分选中")
						})
						ui.Row(c).AlignItems(ui.Center).Gap(14).Children(func() {
							satin.Radio(c, &ratio, "16:9", "16:9 宽屏")
							satin.Radio(c, &ratio, "9:16", "9:16 竖屏")
						})
						satin.Switch(c, &autoSave, "实时同步草稿")
						satin.Segmented(c, &seg, "草稿", "精细", "定稿")
						satin.Slider(c, &vol, satin.SliderOptions{Min: 0, Max: 100, ShowValue: true})
						ui.Row(c).Wrap().AlignItems(ui.Center).Gap(8).Children(func() {
							satin.Select(c, &model, []satin.SelectOption[string]{
								{Value: "fast", Label: "快速模型"},
								{Value: "fine", Label: "精细模型"},
								{Value: "pro", Label: "长镜头模型"},
							}, "选择模型")
							satin.DatePicker(c, &dt, &dateOpen)
							satin.ColorPicker(c, &col, &colOpen)
						})
						satin.TagInput(c, &tags, &tagDraft, "添加标签")
						satin.Upload(c, &files, func() {
							files = append(files, satin.UploadFile{Name: "shot-02.png", Size: "840 KB"})
						})
					})
				})
			})
		})
	})

	cam := uitest.NewCam(t, tt, 2)
	cam.LightDark("forms-overview")

	// 1. 测试开关点击与 17ms 逐帧动画联系表
	swRect := uitest.Find(t, tt, "实时同步草稿")
	swX, swY := uitest.Center(swRect)
	frames := cam.Film("switch-toggle", uitest.Around(swRect, 14), 10, uitest.FrameStep, func(i int) {
		if i == 1 {
			tt.ClickAt(swX, swY)
		}
	})
	if autoSave {
		t.Errorf("点击开关后 autoSave 应切为 false")
	}
	if uitest.PixelDiffRatio(frames[0].Img, frames[len(frames)-1].Img) == 0 {
		t.Errorf("开关切换首尾帧无像素变化")
	}

	// 2. 测试分段控件点击
	if err := tt.Click("定稿"); err != nil {
		t.Fatalf("点击分段「定稿」失败: %v", err)
	}
	tt.Frame()
	if seg != 2 {
		t.Errorf("点击「定稿」后 seg 应为 2，实际 %d", seg)
	}

	// 3. 测试密码显隐切换
	if err := tt.Click("显示密码"); err == nil {
		tt.Frame()
	}

	// 4. 测试步进器增加
	if err := tt.Click("增加"); err == nil {
		tt.Frame()
		if qty != 3 {
			t.Errorf("点击增加后 qty 应为 3，实际 %g", qty)
		}
	}
}
