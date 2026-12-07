package flow_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kittors/satin-mygo/flow"
	"github.com/kittors/satin-mygo/internal/uitest"
	"github.com/kittors/satin-mygo/satin"
	"github.com/kittors/satin-mygo/theme"
)

func TestFlowCanvasSelectAndZoom(t *testing.T) {
	nodes := []flow.Node{
		{ID: "script", Title: "剧本文本", Detail: "第 1 集 · 2,400 字", X: 40, Y: 120, Tone: satin.ToneNeutral},
		{ID: "shots", Title: "分镜拆解", Detail: "18 个镜头", X: 280, Y: 70, Tone: satin.ToneAccent},
		{ID: "audio", Title: "环境音轨", Detail: "雨夜站台 · 48kHz", X: 280, Y: 185, Tone: satin.ToneWarning},
		{ID: "render", Title: "成片预览", Detail: "24fps · 1080p", X: 520, Y: 120, Tone: satin.ToneSuccess},
	}
	edges := []flow.Edge{
		{From: "script", To: "shots"},
		{From: "script", To: "audio"},
		{From: "shots", To: "render"},
		{From: "audio", To: "render"},
	}
	st := flow.NewState("shots")

	tt := uitest.New(760, 420, func() {
		theme.Apply()
		ui.Box().Style(
			s.Width(s.Fill), s.Height(s.Fill), s.Padding(16),
			theme.Style(func(tok *theme.Tokens) s.Attr { return s.Background(tok.Canvas) }),
		).Children(func() {
			flow.View(st, nodes, edges, flow.Options{Height: 380, Minimap: true})
		})
	})

	cam := uitest.NewCam(t, tt, 2)
	cam.LightDark("flow-canvas")

	if err := tt.Click("成片预览"); err != nil {
		t.Fatalf("点击节点「成片预览」失败: %v", err)
	}
	tt.Frame()
	if st.SelectedID.Peek() != "render" {
		t.Errorf("SelectedID 应切换为 render，实际 %q", st.SelectedID.Peek())
	}

	if err := tt.Click("放大画布"); err != nil {
		t.Fatalf("点击放大画布失败: %v", err)
	}
	tt.Frame()
	if st.Zoom.Peek() <= 1 {
		t.Errorf("放大后 Zoom 应 > 1，实际 %v", st.Zoom.Peek())
	}
	uitest.AssertClean(t, tt)
}
