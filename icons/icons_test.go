package icons_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kittors/satin-mygo/icons"
	"github.com/kittors/satin-mygo/icons/registry"
	"github.com/kittors/satin-mygo/internal/uitest"
	"github.com/kittors/satin-mygo/theme"
)

func TestAllIconsParseAndRender(t *testing.T) {
	names := registry.Names()
	if len(names) != icons.Count || icons.Count < 140 {
		t.Fatalf("图标数量异常: registry=%d count=%d", len(names), icons.Count)
	}
	for _, n := range names {
		def, ok := registry.ByName(n)
		if !ok {
			t.Fatalf("registry.ByName(%q) 失败", n)
		}
		if sv := icons.SVG(def); sv == nil {
			t.Fatalf("icons.SVG(%q) 返回 nil", n)
		}
	}

	// 渲染代表性图标墙（浅深 2× 截图供肉眼审阅）
	sample := []icons.Def{
		icons.Plus, icons.Search, icons.X, icons.Check,
		icons.ChevronDown, icons.Settings, icons.Bell, icons.User,
		icons.Sparkles, icons.Play, icons.Pause, icons.Volume2,
		icons.Sun, icons.Moon, icons.Trash2, icons.Workflow,
	}
	tt := uitest.New(360, 120, func() {
		theme.Apply()
		ui.Box().Style(
			s.Width(s.Fill), s.Height(s.Fill), s.Padding(16),
			theme.Style(func(tok *theme.Tokens) s.Attr { return s.Background(tok.Canvas) }),
		).Children(func() {
			ui.Row().Style(
				s.Wrap(true), s.Gap(16), s.Padding(12), s.BorderWidth(1),
				theme.Style(func(tok *theme.Tokens) s.Attr {
					return s.Of(s.Radius(tok.Radii.LG), s.Background(tok.Raised), s.BorderColor(tok.CardLine))
				}),
			).Children(func() {
				for _, ic := range sample {
					icons.View(ic, 20).Style(theme.Style(func(tok *theme.Tokens) s.Attr {
						return s.TextColor(tok.TextPrimary)
					}))
				}
			})
		})
	})
	cam := uitest.NewCam(t, tt, 2)
	cam.LightDark("icons-sample")
	uitest.AssertClean(t, tt)
}
