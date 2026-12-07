package theme_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/kittors/satin-mygo/theme"
)

func TestResolve30Combinations(t *testing.T) {
	modes := []theme.Mode{theme.ModeLight, theme.ModeDark}
	densities := []theme.Density{theme.DensityCompact, theme.DensityDefault, theme.DensityComfortable}
	radii := []theme.RadiusPreset{theme.RadiusPill, theme.Radius6, theme.Radius8, theme.Radius10}

	count := 0
	for _, m := range modes {
		for _, d := range densities {
			for _, r := range radii {
				tok := theme.Resolve(theme.Config{Mode: m, Density: d, Radius: r}, false)
				if tok.UI == nil {
					t.Fatalf("UI theme nil for (%v,%v,%v)", m, d, r)
				}
				if tok.Dark != (m == theme.ModeDark) {
					t.Fatalf("dark mismatch for %v", m)
				}
				// 核心文字对比度必须达标（WCAG AA >= 4.5）
				if cr := theme.ContrastRatio(tok.TextPrimary, tok.Raised); cr < 4.5 {
					t.Errorf("mode=%v TextPrimary on Raised 对比度 %.2f < 4.5", m, cr)
				}
				if cr := theme.ContrastRatio(tok.TextSecondary, tok.Raised); cr < 4.5 {
					t.Errorf("mode=%v TextSecondary on Raised 对比度 %.2f < 4.5", m, cr)
				}
				if cr := theme.ContrastRatio(tok.TextTertiary, tok.Raised); cr < 4.5 {
					t.Errorf("mode=%v TextTertiary on Raised 对比度 %.2f < 4.5", m, cr)
				}
				if cr := theme.ContrastRatio(tok.BtnOnPrimary, tok.BtnPrimary); cr < 4.5 {
					t.Errorf("mode=%v BtnOnPrimary on BtnPrimary 对比度 %.2f < 4.5", m, cr)
				}
				if cr := theme.ContrastRatio(tok.TooltipFg, tok.TooltipBg); cr < 4.5 {
					t.Errorf("mode=%v TooltipFg on TooltipBg 对比度 %.2f < 4.5", m, cr)
				}
				if cr := theme.ContrastRatio(tok.SuccessText(), tok.Raised); cr < 4.5 {
					t.Errorf("mode=%v SuccessText on Raised 对比度 %.2f < 4.5", m, cr)
				}
				if cr := theme.ContrastRatio(tok.DangerText(), tok.Raised); cr < 4.5 {
					t.Errorf("mode=%v DangerText on Raised 对比度 %.2f < 4.5", m, cr)
				}
				count++
			}
		}
	}
	if count != 24 {
		t.Fatalf("unexpected count %d", count)
	}

	// 验证默认圆角为胶囊 999px
	def := theme.Resolve(theme.Config{}, false)
	if def.Radii.Button != theme.ButtonRadiusPill {
		t.Fatalf("默认按钮圆角应为胶囊 %g，实际 %g", theme.ButtonRadiusPill, def.Radii.Button)
	}
	// 验证系统深浅跟随（丝绒石墨 #121215）
	sysDark := theme.Resolve(theme.Config{Mode: theme.ModeSystem}, true)
	if !sysDark.Dark || sysDark.Canvas != (ui.Color{R: 18, G: 18, B: 21, A: 255}) {
		t.Fatalf("系统深色跟随失败: dark=%v canvas=%v", sysDark.Dark, sysDark.Canvas)
	}
	// 验证自定义品牌色自动推导高对比度前景色
	brandLight := theme.Resolve(theme.Config{Mode: theme.ModeLight, Accent: ui.Hex("#0071E3")}, false)
	if cr := theme.ContrastRatio(brandLight.BtnOnPrimary, brandLight.BtnPrimary); cr < 4.5 {
		t.Fatalf("品牌色 #0071E3 自动前景色对比度 %.2f < 4.5", cr)
	}
}

func TestScopedThemeWith(t *testing.T) {
	var outerDark, innerDark, afterDark bool
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, theme.Config{Mode: theme.ModeLight})
		outerDark = theme.Of(c).Dark
		theme.With(c, theme.Config{Mode: theme.ModeDark}, func() {
			innerDark = theme.Of(c).Dark
			ui.Text(c, "局部深色")
		})
		afterDark = theme.Of(c).Dark
	}, 400, 300)
	tt.Frame()
	if outerDark || !innerDark || afterDark {
		t.Fatalf("局部主题作用域异常: outer=%v inner=%v after=%v", outerDark, innerDark, afterDark)
	}
}
