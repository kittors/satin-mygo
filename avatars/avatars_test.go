package avatars_test

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kittors/satin-mygo/avatars"
	"github.com/kittors/satin-mygo/internal/uitest"
	"github.com/kittors/satin-mygo/theme"
)

func TestPresetAvatarsMatchWebAndRender(t *testing.T) {
	ids := avatars.IDs()
	if len(ids) != avatars.Count || avatars.Count != 12 {
		t.Fatalf("预设头像数量应为 12，实际 %d", len(ids))
	}
	// 验证稳定性：相同 seed 始终映射相同 ID
	if a, b := avatars.PresetID("林知远"), avatars.PresetID("林知远"); a != b || !strings.HasPrefix(a, "a") {
		t.Fatalf("PresetID 不稳定: %q vs %q", a, b)
	}

	// 验证所有 12 张在大小尺寸与深浅调色板下都能无错解析
	light := theme.Resolve(theme.Config{Mode: theme.ModeLight}, false)
	dark := theme.Resolve(theme.Config{Mode: theme.ModeDark}, true)
	for _, id := range ids {
		if avatars.SVG(id, 48, light.Avatar) == nil {
			t.Fatalf("light big %s nil", id)
		}
		if avatars.SVG(id, 20, light.Avatar) == nil {
			t.Fatalf("light small %s nil", id)
		}
		if avatars.SVG(id, 48, dark.Avatar) == nil {
			t.Fatalf("dark big %s nil", id)
		}
		if avatars.SVG(id, 20, dark.Avatar) == nil {
			t.Fatalf("dark small %s nil", id)
		}
	}

	// 渲染 12 张预设头像总览 + 小尺寸简化版 + 叠放头像组（浅深 2× 截图）
	tt := uitest.New(560, 260, func() {
		theme.Apply()
		ui.Column().Style(
			s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Gap(16),
			theme.Style(func(tok *theme.Tokens) s.Attr { return s.Background(tok.Canvas) }),
		).Children(func() {
			// 第一排：12 张 36px 完整版（带几个状态点）
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				for i, id := range ids {
					st := avatars.StatusNone
					if i == 0 {
						st = avatars.StatusOnline
					} else if i == 3 {
						st = avatars.StatusBusy
					} else if i == 6 {
						st = avatars.StatusAway
					}
					avatars.View(avatars.Options{ID: id, Size: 36, Status: st})
				}
			})
			// 第二排：12 张 22px 简化版（<=24px）
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				for _, id := range ids {
					avatars.View(avatars.Options{ID: id, Size: 22})
				}
			})
			// 第三排：叠放头像组
			grp := make([]avatars.Options, 0, 8)
			for _, name := range []string{"林知远", "陈默", "苏晚晴", "陆川", "许愿", "江白", "顾宁", "沈清"} {
				grp = append(grp, avatars.Options{Seed: name})
			}
			avatars.Group(grp, 32, 5)
		})
	})
	cam := uitest.NewCam(t, tt, 2)
	cam.LightDark("avatars-12")
	uitest.AssertClean(t, tt)
}
