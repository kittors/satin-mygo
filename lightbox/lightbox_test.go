package lightbox_test

import (
	"image"
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kittors/satin-mygo/internal/uitest"
	"github.com/kittors/satin-mygo/lightbox"
	"github.com/kittors/satin-mygo/satin"
	"github.com/kittors/satin-mygo/theme"
)

func makeSampleBitmap(c1, c2 color.RGBA) *ui.Bitmap {
	img := image.NewRGBA(image.Rect(0, 0, 240, 160))
	for y := 0; y < 160; y++ {
		for x := 0; x < 240; x++ {
			if (x/24+y/24)%2 == 0 {
				img.SetRGBA(x, y, c1)
			} else {
				img.SetRGBA(x, y, c2)
			}
		}
	}
	return ui.NewBitmap(img)
}

func TestLightboxOpenZoomSwitchAndClose(t *testing.T) {
	items := []lightbox.Item{
		{Src: makeSampleBitmap(color.RGBA{34, 42, 56, 255}, color.RGBA{56, 68, 86, 255}), Caption: "雨夜站台 · 远景"},
		{Src: makeSampleBitmap(color.RGBA{52, 64, 54, 255}, color.RGBA{76, 92, 78, 255}), Caption: "候车厅走廊 · 中景"},
	}
	st := lightbox.NewState()

	tt := uitest.New(760, 480, func() {
		theme.Apply()
		ui.Column().Style(
			s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Start), s.Padding(24), s.Gap(12),
			theme.Style(func(tok *theme.Tokens) s.Attr { return s.Background(tok.Canvas) }),
		).Children(func() {
			satin.H3("看图预览测试")
			satin.Button("查看大图", satin.ButtonOptions{
				Variant: satin.ButtonPrimary,
				OnClick: func() { st.OpenAt(0) },
			})
		})
		lightbox.View(st, items)
	})

	cam := uitest.NewCam(t, tt, 2)
	before := tt.Image()

	if err := tt.Click("查看大图"); err != nil {
		t.Fatalf("打开看图失败: %v", err)
	}
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	if !st.Open.Peek() || !tt.HasText("1 / 2") {
		t.Fatalf("看图器未正常打开: open=%v", st.Open.Peek())
	}
	cam.Shot("lightbox-open")

	// 放大与切到下一张
	_ = tt.Click("放大")
	tt.Advance(180 * time.Millisecond)
	tt.Frame()
	if st.Zoom.Peek() <= 1 {
		t.Errorf("放大后 Zoom 应 > 1，实际 %v", st.Zoom.Peek())
	}
	_ = tt.Click("下一张")
	tt.Frame()
	if st.Index.Peek() != 1 || !tt.HasText("2 / 2") {
		t.Errorf("切图失败: idx=%d", st.Index.Peek())
	}

	// 按 Esc 关闭后原页内容 0 位移复原
	tt.Key(0, ui.KeyEscape)
	tt.Advance(220 * time.Millisecond)
	tt.Frame()
	if st.Open.Peek() {
		t.Errorf("按 Esc 后看图器应关闭")
	}
	after := tt.Image()
	if diff := uitest.PixelDiffRatio(before, after); diff > 0.005 {
		t.Errorf("关闭看图后原画面残留/位移，像素差异=%.4f", diff)
	}
	uitest.AssertClean(t, tt)
}
