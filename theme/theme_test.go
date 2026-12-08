package theme_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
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
	if !sysDark.Dark || sysDark.Canvas != s.RGB(18, 18, 21) {
		t.Fatalf("系统深色跟随失败: dark=%v canvas=%v", sysDark.Dark, sysDark.Canvas)
	}
	// 验证自定义品牌色自动推导高对比度前景色且带有效 set 标志
	brandLight := theme.Resolve(theme.Config{Mode: theme.ModeLight, Accent: s.Hex("#0071E3")}, false)
	if cr := theme.ContrastRatio(brandLight.BtnOnPrimary, brandLight.BtnPrimary); cr < 4.5 {
		t.Fatalf("品牌色 #0071E3 自动前景色对比度 %.2f < 4.5", cr)
	}
	if !brandLight.BtnPrimaryHover.IsSet() || !brandLight.BtnPrimaryActive.IsSet() {
		t.Fatalf("mixSRGB 派生的悬停/按下色必须置位 IsSet()")
	}
}

func TestScopedThemeWithAndSystemSwitch(t *testing.T) {
	var outerDark, innerDark, afterDark bool
	var observedDark bool
	tt := ui.NewTester(func() {
		theme.Apply(theme.Config{Mode: theme.ModeSystem})
		outerDark = theme.Of().Dark
		theme.With(theme.Config{Mode: theme.ModeDark}, func() {
			innerDark = theme.Of().Dark
			ui.Text("局部深色").Style(theme.Style(func(tok *theme.Tokens) s.Attr {
				return s.TextColor(tok.TextPrimary)
			}))
		})
		afterDark = theme.Of().Dark
		ui.Box().Style(theme.Style(func(tok *theme.Tokens) s.Attr {
			observedDark = tok.Dark
			return s.Background(tok.Canvas)
		}))
	}, 400, 300)
	tt.Frame()
	if outerDark || !innerDark || afterDark {
		t.Fatalf("局部主题作用域异常: outer=%v inner=%v after=%v", outerDark, innerDark, afterDark)
	}
	if observedDark {
		t.Fatalf("初始浅色下 observedDark 应为 false")
	}
	tt.SetDark(true)
	if !observedDark {
		t.Fatalf("SetDark(true) 后 ModeSystem 动态样式应响应切换为深色")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("发现未追踪读取: %v", u)
	}
}

func TestBindReactiveThemeSwitchNoLoopOrLeak(t *testing.T) {
	dark := ui.NewSignal(false)
	density := ui.NewSignal(theme.DensityDefault)
	var gotDark bool
	var gotDensity theme.Density

	tt := ui.NewTester(func() {
		theme.Bind(func() theme.Config {
			mode := theme.ModeSystem
			if dark.Get() {
				mode = theme.ModeDark
			}
			return theme.Config{Mode: mode, Density: density.Get()}
		})
		ui.Box().Style(theme.Style(func(tok *theme.Tokens) s.Attr {
			gotDark = tok.Dark
			gotDensity = tok.Density
			return s.Background(tok.Canvas)
		}))
	}, 400, 300)

	tt.Frame()
	if gotDark || gotDensity != theme.DensityDefault {
		t.Fatalf("初始绑定状态异常: dark=%v density=%v", gotDark, gotDensity)
	}
	dark.Set(true)
	tt.Frame()
	if !gotDark {
		t.Fatalf("切换信号为深色后主题未更新")
	}
	density.Set(theme.DensityCompact)
	tt.Frame()
	if gotDensity != theme.DensityCompact {
		t.Fatalf("切换密度信号后主题未更新: %v", gotDensity)
	}
	dark.Set(false)
	tt.Frame()
	tt.SetDark(true)
	tt.Frame()
	if !gotDark {
		t.Fatalf("切回 ModeSystem 后应跟随系统深色")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("Bind 不应产生未追踪读取: %v", u)
	}
	if se := tt.StaticEffects(); len(se) > 0 {
		t.Fatalf("Bind 不应产生静态无依赖 Effect: %v", se)
	}
	if ow := tt.OwnedWrites(); len(ow) > 0 {
		t.Fatalf("Bind 不应产生非法写信号: %v", ow)
	}
}
