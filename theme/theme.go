// Package theme 提供 Satin 完整设计令牌体系（单源同步自 ../Satin/spec/tokens）。
//
// 支持浅色 / 深色 / 跟随系统、三种密度（紧凑 / 默认 / 宽松）、四种圆角档（胶囊默认 / 6 / 8 / 10）
// 与自定义品牌强调色；支持窗口级 Apply / Bind 与局部作用域 With（不污染全局单例）。
package theme

import (
	"math"
	"runtime"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Mode 主题明暗模式。
type Mode uint8

const (
	ModeSystem Mode = iota // 跟随系统外观
	ModeLight              // 浅色
	ModeDark               // 深色
)

// Density 信息密度档位。
type Density uint8

const (
	DensityDefault Density = iota
	DensityCompact
	DensityComfortable
)

// RadiusPreset 按钮圆角档位（零值即胶囊默认，与 Web 端 radius.pill 一致）。
type RadiusPreset uint8

const (
	RadiusPill RadiusPreset = iota // 胶囊（默认）
	Radius6                        // 6px
	Radius8                        // 8px
	Radius10                       // 10px
)

// TypeScale Satin 字阶规范（严格对齐 Web base.css：28 / 22 / 17 / 15 / 14 / 13 / 12 / 11）。
type TypeScale struct {
	Display float32 // 28
	H1      float32 // 22
	H2      float32 // 17
	H3      float32 // 15
	Body    float32 // 14
	Small   float32 // 13
	Caption float32 // 12
	Micro   float32 // 11
}

// DefaultTypeScale 为 Satin 标准字阶（与 Web base.css 逐像素一致）。
var DefaultTypeScale = TypeScale{
	Display: 28,
	H1:      22,
	H2:      17,
	H3:      15,
	Body:    14,
	Small:   13,
	Caption: 12,
	Micro:   11,
}

// Config 描述一套主题配置（零值即：跟随系统 + 默认密度 + 胶囊圆角 + 默认中性墨色）。
type Config struct {
	Mode    Mode
	Density Density
	Radius  RadiusPreset
	Accent  s.Color // 可选自定义品牌强调色；零值使用默认中性墨色
	Font    string  // 可选界面字体族；空值使用系统默认（macOS SF Pro + 苹方）
	Mono    string  // 可选等宽字体族
}

// Tokens 是当前生效的完整 Satin 令牌快照。
type Tokens struct {
	Palette
	Space   Spacing
	Radii   Radii
	Type    TypeScale
	Density Density
	Radius  RadiusPreset
	Font    string
	Mono    string
	UI      *ui.Theme // 同步映射的 MyGo 原生 ui.Theme
}

// Resolve 根据配置与系统深浅状态构建完整 Tokens（纯函数，无副作用，支持全组合对账）。
func Resolve(cfg Config, systemDark bool) *Tokens {
	dark := systemDark
	switch cfg.Mode {
	case ModeLight:
		dark = false
	case ModeDark:
		dark = true
	}

	p := lightPalette
	if dark {
		p = darkPalette
	}

	// 可选自定义强调色：自动派生悬停/按下与高对比度文字色
	if cfg.Accent.A > 0 {
		p.Accent = cfg.Accent
		p.BtnPrimary = cfg.Accent
		if dark {
			p.BtnPrimaryHover = mixSRGB(cfg.Accent, s.RGB(255, 255, 255), 0.30)
			p.BtnPrimaryActive = mixSRGB(cfg.Accent, s.RGB(0, 0, 0), 0.10)
		} else {
			p.BtnPrimaryHover = mixSRGB(cfg.Accent, s.RGB(255, 255, 255), 0.14)
			p.BtnPrimaryActive = mixSRGB(cfg.Accent, s.RGB(0, 0, 0), 0.14)
		}
		if ContrastRatio(s.RGB(255, 255, 255), cfg.Accent) >= ContrastRatio(s.RGB(29, 29, 31), cfg.Accent) {
			p.TextOnAccent = s.RGB(255, 255, 255)
		} else {
			p.TextOnAccent = s.RGB(29, 29, 31)
		}
		p.BtnOnPrimary = p.TextOnAccent
	}

	sp := spacingDefault
	switch cfg.Density {
	case DensityCompact:
		sp = spacingCompact
	case DensityComfortable:
		sp = spacingComfortable
	}

	btnR := ButtonRadiusPill
	switch cfg.Radius {
	case Radius6:
		btnR = ButtonRadius6
	case Radius8:
		btnR = ButtonRadius8
	case Radius10:
		btnR = ButtonRadius10
	}

	radii := Radii{
		XS:     RadiusXS,
		SM:     RadiusSM,
		MD:     RadiusMD,
		LG:     RadiusLG,
		XL:     RadiusXL,
		Full:   RadiusFull,
		Button: btnR,
	}

	mono := cfg.Mono
	if mono == "" {
		if runtime.GOOS == "darwin" {
			mono = "SF Mono"
		} else if runtime.GOOS == "windows" {
			mono = "Consolas"
		} else {
			mono = "monospace"
		}
	}

	unit := float32(4)
	if cfg.Density == DensityCompact {
		unit = 3
	} else if cfg.Density == DensityComfortable {
		unit = 5
	}

	uiTheme := &ui.Theme{
		Dark:            dark,
		Background:      p.Canvas,
		Surface:         p.Raised,
		SurfaceHover:    p.FillHoverSolid,
		SurfacePressed:  p.FillActiveSolid,
		Border:          p.LineControl,
		Text:            p.TextPrimary,
		TextMuted:       p.TextTertiary,
		Accent:          p.Accent,
		AccentHover:     p.BtnPrimaryHover,
		AccentPressed:   p.BtnPrimaryActive,
		AccentText:      p.TextOnAccent,
		Danger:          p.Danger,
		Warning:         p.Warning,
		Success:         p.Success,
		Selection:       p.Accent.Alpha(0.18),
		Focus:           p.LineFocus,
		FocusRingWidth:  2,
		FocusRingOffset: 1,
		Inverse:         p.TooltipBg,
		InverseText:     p.TooltipFg,
		Scrollbar:       p.ScrollbarThumb,
		ScrollbarWidth:  6,
		Radius:          radii.MD,
		Spacing:         unit,
		FontSize:        DefaultTypeScale.Body,
		Font:            cfg.Font,
	}

	return &Tokens{
		Palette: p,
		Space:   sp,
		Radii:   radii,
		Type:    DefaultTypeScale,
		Density: cfg.Density,
		Radius:  cfg.Radius,
		Font:    cfg.Font,
		Mono:    mono,
		UI:      uiTheme,
	}
}

// ============================================================================
// 上下文绑定：以 *ui.Theme 指针关联 *Tokens，绝不在结构体中保存 *ui.Context；
// 窗口级通过 SetThemes / SetTheme 响应系统与信号变更，局部作用域复用 ui.Themed。
// ============================================================================

type themeRegistry struct {
	mu    sync.RWMutex
	byUI  map[*ui.Theme]*Tokens
	order []*ui.Theme
}

var reg = themeRegistry{
	byUI: make(map[*ui.Theme]*Tokens),
}

// scopedStack 记录主线程构建期 theme.With 嵌套栈，让局部主题子树在窗口切深浅色时保持独立。
var scopedStack []*Tokens

func registerTokens(tok *Tokens) {
	reg.mu.Lock()
	defer reg.mu.Unlock()
	if _, exists := reg.byUI[tok.UI]; !exists {
		if len(reg.order) >= 64 {
			evict := reg.order[0]
			reg.order = reg.order[1:]
			delete(reg.byUI, evict)
		}
		reg.order = append(reg.order, tok.UI)
	}
	reg.byUI[tok.UI] = tok
}

func lookupTokens(ct *ui.Theme) *Tokens {
	if ct == nil {
		return Resolve(Config{}, false)
	}
	reg.mu.RLock()
	tok, ok := reg.byUI[ct]
	reg.mu.RUnlock()
	if ok && tok != nil {
		return tok
	}
	return Resolve(Config{}, ct.Dark)
}

func currentContext() (c *ui.Context) {
	defer func() {
		if recover() != nil {
			c = nil
		}
	}()
	return ui.Current()
}

// Apply 在视图入口或事件处理函数中应用 Satin 主题配置，并同步到 MyGo 原生 ui.Theme。
// 当 Mode == ModeSystem 时，同时向窗口注册浅/深两套主题（c.SetThemes），系统外观切换自动生效。
func Apply(cfg ...Config) *Tokens {
	var conf Config
	if len(cfg) > 0 {
		conf = cfg[0]
	}
	return applyTo(currentContext(), conf)
}

func applyTo(c *ui.Context, conf Config) *Tokens {
	sysDark := false
	var prev *ui.Theme
	if c != nil {
		prev = ui.Untrack(c.Theme)
		if prev != nil {
			sysDark = prev.Dark
		}
	}

	if conf.Mode == ModeSystem {
		lightTok := Resolve(conf, false)
		darkTok := Resolve(conf, true)
		registerTokens(lightTok)
		registerTokens(darkTok)
		if c != nil {
			c.SetThemes(lightTok.UI, darkTok.UI)
		}
		if sysDark {
			return darkTok
		}
		return lightTok
	}

	tok := Resolve(conf, false)
	registerTokens(tok)
	if c != nil {
		if prev != nil && prev.Dark != tok.Dark {
			c.DisableAnimations()
		}
		c.SetTheme(tok.UI)
	}
	return tok
}

// Bind 响应配置函数或信号的变化，实时更新当前窗口的 Satin 主题（适用于主题/密度/圆角实时切换）。
// 基于 ui.Watch 实现：首帧自动应用初始配置，后续仅在 Config 实际变化时更新主题，
// 回调天然在 untracked/非 owned 域运行，彻底避免 Effect 自我订阅循环与 OwnedWrites。
func Bind(cfg func() Config) {
	if cfg == nil {
		return
	}
	c := currentContext()
	ui.Watch(cfg, func(next, _ Config) {
		applyTo(c, next)
	})
}

func ofContext(c *ui.Context) *Tokens {
	if n := len(scopedStack); n > 0 {
		return scopedStack[n-1]
	}
	if c == nil {
		c = currentContext()
	}
	if c == nil {
		return Resolve(Config{}, false)
	}
	return lookupTokens(c.Theme())
}

// Of 读取当前作用域生效的 Satin Tokens；在绑定/Effect 中读取会自动订阅窗口主题变化。
func Of() *Tokens {
	return ofContext(nil)
}

// OfPainter 在 Draw 回调内零追踪读取当前绘制上下文生效的 Satin Tokens（自动识别局部 theme.With）。
func OfPainter(p *ui.Painter) *Tokens {
	if p == nil {
		return Resolve(Config{}, false)
	}
	return lookupTokens(p.Theme())
}

// Reader 在构建期捕获当前窗口或局部 theme.With 作用域，返回可在任意响应式闭包
// （如 ui.Text(func())、ui.Image(func())、s.Dynamic）内安全调用的主题读取器。
func Reader() func() *Tokens {
	if n := len(scopedStack); n > 0 {
		fixed := scopedStack[n-1]
		return func() *Tokens { return fixed }
	}
	c := currentContext()
	return func() *Tokens { return ofContext(c) }
}

// Style 返回跟随当前主题自动更新的 style.Attr；位于 theme.With 局部子树内时固定绑定该子树令牌。
// 构建期捕获所属窗口上下文，确保外部信号触发重算时仍精准读取目标窗口的实时主题。
func Style(fn func(tok *Tokens) s.Attr) s.Attr {
	if fn == nil {
		return s.Attr{}
	}
	if n := len(scopedStack); n > 0 {
		return fn(scopedStack[n-1])
	}
	read := Reader()
	return s.Dynamic(func() s.Attr {
		return fn(read())
	})
}

// Color 返回跟随当前主题自动更新的颜色读取函数，可直接传入 s.Background / s.TextColor / s.BorderColor。
func Color(fn func(tok *Tokens) s.Color) func() s.Color {
	read := Reader()
	return func() s.Color { return fn(read()) }
}

// With 在局部子树内临时覆盖 Satin 主题（如浅色页中嵌入深色预览卡），退出即随 ui.Themed 自动恢复。
func With(cfg Config, fn func()) ui.Element {
	c := currentContext()
	sysDark := false
	if c != nil {
		if prev := ui.Untrack(c.Theme); prev != nil {
			sysDark = prev.Dark
		}
	}
	tok := Resolve(cfg, sysDark)
	registerTokens(tok)
	return ui.Themed(tok.UI).Children(func() {
		scopedStack = append(scopedStack, tok)
		defer func() {
			scopedStack = scopedStack[:len(scopedStack)-1]
		}()
		fn()
	})
}

// SuccessText 返回用于文字/小字标签的成功色（与 Web #39 一致：浅色下深一档 #1b7a34 满足 WCAG ≥ 4.5:1，深色用原 tok.Success）。
func (t *Tokens) SuccessText() s.Color {
	if t.Dark {
		return t.Success
	}
	return s.Hex("#1b7a34")
}

// DangerText 返回用于浅红底/白底小字的危险文字色（与 Web #38 一致，满足 WCAG ≥ 4.5:1）。
func (t *Tokens) DangerText() s.Color {
	if t.Dark {
		return t.Danger
	}
	return s.Hex("#b42318")
}

// InnerRadius 按同心圆角原则计算内嵌元素圆角（内圆角 = 外圆角 - 间距，最小 4）。
func InnerRadius(outer, pad float32) float32 {
	if outer >= RadiusFull/2 {
		return RadiusFull
	}
	r := outer - pad
	if r < RadiusXS {
		return RadiusXS
	}
	return r
}

// BoxShadows 将多层 ShadowLayer 转换为 MyGo 1.0 的 []s.BoxShadow。
func BoxShadows(layers []ShadowLayer) []s.BoxShadow {
	if len(layers) == 0 {
		return nil
	}
	out := make([]s.BoxShadow, len(layers))
	for i, l := range layers {
		out[i] = s.BoxShadow{
			X:      l.X,
			Y:      l.Y,
			Blur:   l.Blur,
			Spread: l.Spread,
			Color:  l.Color,
			Inset:  l.Inset,
		}
	}
	return out
}

// ShadowAttr 将多层 ShadowLayer 转换为可直接组合进 .Style(...) 的 s.Attr。
func ShadowAttr(layers []ShadowLayer) s.Attr {
	if len(layers) == 0 {
		return s.Attr{}
	}
	return s.Shadow(BoxShadows(layers))
}

// ApplyShadows 将多层 ShadowLayer 同步应用到 MyGo Element。
func ApplyShadows(el ui.Element, layers []ShadowLayer) ui.Element {
	if len(layers) == 0 {
		return el
	}
	return el.Style(ShadowAttr(layers))
}

// ============================================================================
// 色彩与 WCAG 2.1 对比度工具（供主题自适应与 AI 味检查器共用）
// ============================================================================

func mixSRGB(a, b s.Color, t float64) s.Color {
	u := 1 - t
	r := uint8(math.Round(float64(a.R)*u + float64(b.R)*t))
	g := uint8(math.Round(float64(a.G)*u + float64(b.G)*t))
	bl := uint8(math.Round(float64(a.B)*u + float64(b.B)*t))
	al := float32((float64(a.A)*u + float64(b.A)*t) / 255.0)
	return s.RGBA(r, g, bl, al)
}

func linearizeChannel(v uint8) float64 {
	c := float64(v) / 255.0
	if c <= 0.03928 {
		return c / 12.92
	}
	return math.Pow((c+0.055)/1.055, 2.4)
}

// RelativeLuminance 返回 WCAG 2.1 相对亮度（0..1）。
func RelativeLuminance(c s.Color) float64 {
	return 0.2126*linearizeChannel(c.R) + 0.7152*linearizeChannel(c.G) + 0.0722*linearizeChannel(c.B)
}

// ContrastRatio 计算前景 fg 叠加在背景 bg 上的 WCAG 2.1 对比度（1..21）。
func ContrastRatio(fg, bg s.Color) float64 {
	if fg.A < 255 {
		fg = fg.Over(bg)
	}
	l1 := RelativeLuminance(fg)
	l2 := RelativeLuminance(bg)
	if l1 < l2 {
		l1, l2 = l2, l1
	}
	return (l1 + 0.05) / (l2 + 0.05)
}
