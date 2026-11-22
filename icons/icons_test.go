package icons_test

import (
	"testing"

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
		if s := icons.SVG(def); s == nil {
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
	tt := uitest.New(360, 120, func(c *ui.Context) {
		tok := theme.Apply(c)
		ui.Box(c).Fill().Background(tok.Canvas).Padding(16).Children(func() {
			ui.Row(c).Wrap().Gap(16).Padding(12).Radius(tok.Radii.LG).Background(tok.Raised).Border(1, tok.CardLine).Children(func() {
				for _, ic := range sample {
					icons.View(c, ic, 20, tok.TextPrimary)
				}
			})
		})
	})
	cam := uitest.NewCam(t, tt, 2)
	cam.LightDark("icons-sample")
}
