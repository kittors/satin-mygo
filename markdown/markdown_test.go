package markdown_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kittors/satin-mygo/internal/uitest"
	"github.com/kittors/satin-mygo/markdown"
	"github.com/kittors/satin-mygo/theme"
)

func TestSafeURLBlocksXSS(t *testing.T) {
	safe := []string{
		"https://example.com/docs",
		"http://127.0.0.1:5192/",
		"mailto:team@example.com",
		"#heading-1",
		"/local/path",
	}
	for _, u := range safe {
		if !markdown.SafeURL(u) {
			t.Errorf("SafeURL(%q) 应放行", u)
		}
	}
	unsafe := []string{
		"javascript:alert(1)",
		"JaVaScRiPt:alert(1)",
		"java\tscript:alert(1)",
		"java\nscript:alert(1)",
		"data:text/html,<script>alert(1)</script>",
		"vbscript:msgbox(1)",
	}
	for _, u := range unsafe {
		if markdown.SafeURL(u) {
			t.Errorf("SafeURL(%q) 应拦截危险协议", u)
		}
	}
}

func TestMarkdownStreamAndRender(t *testing.T) {
	src := "# 镜序脚本说明\n\n这段分镜包含 **雨夜站台** 与 `35mm` 镜头参数。\n\n```go\nfunc shot() string { return \"EP01-S03\" }\n```\n\n- 远景缓慢推进\n- 人物入画停留两秒\n"
	emptyTT := uitest.New(560, 320, func() {
		theme.Apply()
		ui.Box().Style(
			s.Width(s.Fill), s.Height(s.Fill),
			theme.Style(func(tok *theme.Tokens) s.Attr { return s.Background(tok.Raised) }),
		)
	})
	tt := uitest.New(560, 320, func() {
		theme.Apply()
		ui.Box().Style(
			s.Width(s.Fill), s.Height(s.Fill), s.Padding(20),
			theme.Style(func(tok *theme.Tokens) s.Attr { return s.Background(tok.Raised) }),
		).Children(func() {
			markdown.Stream(src, false)
		})
	})
	// 推进流式 reveal 动画至完全显现
	for i := 0; i < 30; i++ {
		tt.Advance(uitest.FrameStep)
		tt.Frame()
	}
	cam := uitest.NewCam(t, tt, 2)
	cam.LightDark("markdown-stream")
	tt.SetScale(1)
	tt.Frame()
	if diff := uitest.PixelDiffRatio(emptyTT.Image(), tt.Image()); diff < 0.01 {
		t.Errorf("Markdown 流式渲染后画面与空白画布无明显差异 (diff=%.4f)", diff)
	}
	uitest.AssertClean(t, tt)
}
