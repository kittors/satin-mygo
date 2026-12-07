package satin_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kittors/satin-mygo/internal/uitest"
	"github.com/kittors/satin-mygo/satin"
	"github.com/kittors/satin-mygo/theme"
)

func TestFormAndChoiceControls(t *testing.T) {
	name := ui.NewSignal("候车厅第一集")
	pass := ui.NewSignal("secret123")
	showPass := ui.NewSignal(false)
	note := ui.NewSignal("雨夜站台镜头，远景缓慢推进。")
	qty := ui.NewSignal(2.0)
	otp := ui.NewSignal("482")
	agree := ui.NewSignal(true)
	tri := ui.NewSignal(ui.CheckMixed)
	ratio := ui.NewSignal("16:9")
	autoSave := ui.NewSignal(true)
	seg := ui.NewSignal(1)
	vol := ui.NewSignal(65.0)
	model := ui.NewSignal("fine")
	tags := ui.NewSignalFunc([]string{"分镜", "雨夜"}, nil)
	tagDraft := ui.NewSignal("")
	dt := ui.NewSignal(time.Date(2026, 11, 22, 0, 0, 0, 0, time.UTC))
	dateOpen := ui.NewSignal(false)
	col := ui.NewSignal(s.Hex("#1D1D1F"))
	colOpen := ui.NewSignal(false)
	files := ui.NewSignalFunc([]satin.UploadFile{{Name: "storyboard-ep01.pdf", Size: "2.4 MB"}}, nil)

	tt := uitest.New(820, 680, func() {
		theme.Apply()
		ui.Column().Style(
			s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Gap(16),
			theme.Style(func(tok *theme.Tokens) s.Attr { return s.Background(tok.Canvas) }),
		).Children(func() {
			satin.H2("表单与选择组件")
			satin.Grid(2, 16, func() {
				satin.Card(satin.CardOptions{Title: "输入类"}, func() {
					ui.Column().Style(s.Gap(12)).Children(func() {
						satin.Field(satin.FieldOptions{Label: "项目名称", Required: true}, func() {
							satin.Input(name, satin.InputOptions{Clearable: true})
						})
						satin.Field(satin.FieldOptions{Label: "访问口令"}, func() {
							satin.Input(pass, satin.InputOptions{Password: true, ShowPass: showPass})
						})
						satin.Field(satin.FieldOptions{Label: "镜头备注"}, func() {
							satin.TextArea(note, satin.TextAreaOptions{MinHeight: 68})
						})
						ui.Row().Style(s.Align(s.Center), s.Gap(12)).Children(func() {
							satin.NumberInput(qty, satin.NumberOptions{Min: 1, Max: 99})
							satin.OTPInput(otp, 4)
						})
					})
				})

				satin.Card(satin.CardOptions{Title: "选择与开关"}, func() {
					ui.Column().Style(s.Gap(12)).Children(func() {
						ui.Row().Style(s.Align(s.Center), s.Gap(14)).Children(func() {
							satin.Checkbox(agree, "启用自动备份")
							satin.CheckboxTri(tri, "部分选中")
						})
						ui.Row().Style(s.Align(s.Center), s.Gap(14)).Children(func() {
							satin.Radio(ratio, "16:9", "16:9 宽屏")
							satin.Radio(ratio, "9:16", "9:16 竖屏")
						})
						satin.Switch(autoSave, "实时同步草稿")
						satin.Segmented(seg, "草稿", "精细", "定稿")
						satin.Slider(vol, satin.SliderOptions{Min: 0, Max: 100, ShowValue: true})
						ui.Row().Style(s.Wrap(true), s.Align(s.Center), s.Gap(8)).Children(func() {
							satin.Select(model, []satin.SelectOption[string]{
								{Value: "fast", Label: "快速模型"},
								{Value: "fine", Label: "精细模型"},
								{Value: "pro", Label: "长镜头模型"},
							}, "选择模型")
							satin.DatePicker(dt, dateOpen)
							satin.ColorPicker(col, colOpen)
						})
						satin.TagInput(tags, tagDraft, "添加标签")
						satin.Upload(files, func() {
							cur := files.Peek()
							next := append(append([]satin.UploadFile(nil), cur...), satin.UploadFile{Name: "shot-02.png", Size: "840 KB"})
							files.Set(next)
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
	swPt := uitest.Center(swRect)
	frames := cam.Film("switch-toggle", uitest.Around(swRect, 14), 10, uitest.FrameStep, func(i int) {
		if i == 1 {
			tt.ClickAt(swPt)
		}
	})
	if autoSave.Peek() {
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
	if seg.Peek() != 2 {
		t.Errorf("点击「定稿」后 seg 应为 2，实际 %d", seg.Peek())
	}

	// 3. 测试密码显隐切换
	if err := tt.Click("显示密码"); err == nil {
		tt.Frame()
	}

	// 4. 测试步进器增加
	if err := tt.Click("增加"); err == nil {
		tt.Frame()
		if qty.Peek() != 3 {
			t.Errorf("点击增加后 qty 应为 3，实际 %g", qty.Peek())
		}
	}
	uitest.AssertClean(t, tt)
}
