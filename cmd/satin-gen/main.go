// cmd/satin-gen 从 ../Satin/spec 与 ../Satin/packages/satin-ui/src 单源生成 Go 令牌、动效、图标与预设头像。
// 用法：CGO_ENABLED=0 go run ./cmd/satin-gen [-satin ../Satin]
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"go/format"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type RGBA struct {
	R, G, B uint8
	A       float64
}

type ShadowLayer struct {
	X, Y, Blur, Spread float64
	Color              RGBA
	Inset              bool
}

func main() {
	satinDir := flag.String("satin", "../Satin", "Satin Web 仓库路径（单一真相源）")
	flag.Parse()

	root, err := os.Getwd()
	must(err)
	srcDir, err := filepath.Abs(*satinDir)
	must(err)

	fmt.Printf("satin-gen: 源仓库=%s 目标=%s\n", srcDir, root)

	// 1. 解析并生成 theme/tokens_gen.go
	must(generateTokens(srcDir, root))

	// 2. 解析并生成 motion/curves_gen.go
	must(generateMotion(srcDir, root))

	// 3. 解析并生成 icons/icons_gen.go 与 icons/registry/registry_gen.go
	must(generateIcons(srcDir, root))

	// 4. 解析并生成 avatars/presets_gen.go
	must(generateAvatars(srcDir, root))

	fmt.Println("satin-gen: 全部生成完成")
}

func must(err error) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "satin-gen error: %v\n", err)
		os.Exit(1)
	}
}

func writeGo(path string, src []byte) error {
	formatted, err := format.Source(src)
	if err != nil {
		return fmt.Errorf("gofmt %s: %w\n%s", path, err, string(src))
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, formatted, 0o644)
}

// ============================================================================
// 1. Tokens 生成
// ============================================================================

type rawToken struct {
	Type  string
	Value any
	Var   string
}

func loadTokenFile(path string) (map[string]rawToken, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var root map[string]any
	if err := json.Unmarshal(data, &root); err != nil {
		return nil, err
	}
	out := make(map[string]rawToken)
	var walk func(prefix string, m map[string]any)
	walk = func(prefix string, m map[string]any) {
		if v, ok := m["$value"]; ok {
			t, _ := m["$type"].(string)
			varName := ""
			if ext, ok := m["$extensions"].(map[string]any); ok {
				if satin, ok := ext["com.satin"].(map[string]any); ok {
					varName, _ = satin["var"].(string)
				}
			}
			out[prefix] = rawToken{Type: t, Value: v, Var: varName}
			return
		}
		for k, v := range m {
			if strings.HasPrefix(k, "$") {
				continue
			}
			if sub, ok := v.(map[string]any); ok {
				next := k
				if prefix != "" {
					next = prefix + "." + k
				}
				walk(next, sub)
			}
		}
	}
	walk("", root)
	return out, nil
}

func mergeTokens(maps ...map[string]rawToken) map[string]rawToken {
	out := make(map[string]rawToken)
	for _, m := range maps {
		for k, v := range m {
			out[k] = v
		}
	}
	return out
}

func resolveRef(tokens map[string]rawToken, expr string) (string, error) {
	refRe := regexp.MustCompile(`\{([a-zA-Z0-9_.-]+)\}`)
	cur := expr
	for i := 0; i < 12; i++ {
		if !strings.Contains(cur, "{") {
			return cur, nil
		}
		var replaceErr error
		cur = refRe.ReplaceAllStringFunc(cur, func(m string) string {
			key := m[1 : len(m)-1]
			tok, ok := tokens[key]
			if !ok {
				replaceErr = fmt.Errorf("未找到引用令牌 %q", key)
				return m
			}
			s, ok := tok.Value.(string)
			if !ok {
				return fmt.Sprint(tok.Value)
			}
			return s
		})
		if replaceErr != nil {
			return "", replaceErr
		}
	}
	return "", fmt.Errorf("令牌引用循环: %s", expr)
}

func parseColor(tokens map[string]rawToken, raw string) (RGBA, error) {
	s, err := resolveRef(tokens, strings.TrimSpace(raw))
	if err != nil {
		return RGBA{}, err
	}
	s = strings.TrimSpace(s)
	if s == "transparent" {
		return RGBA{0, 0, 0, 0}, nil
	}
	if strings.HasPrefix(s, "color-mix(") && strings.HasSuffix(s, ")") {
		return parseColorMix(tokens, s)
	}
	if strings.HasPrefix(s, "#") {
		return parseHex(s)
	}
	if strings.HasPrefix(s, "rgba(") || strings.HasPrefix(s, "rgb(") {
		return parseRGBFunc(s)
	}
	return RGBA{}, fmt.Errorf("无法解析颜色: %q", s)
}

func parseHex(s string) (RGBA, error) {
	h := strings.TrimPrefix(s, "#")
	switch len(h) {
	case 3:
		r, err1 := strconv.ParseUint(strings.Repeat(h[0:1], 2), 16, 8)
		g, err2 := strconv.ParseUint(strings.Repeat(h[1:2], 2), 16, 8)
		b, err3 := strconv.ParseUint(strings.Repeat(h[2:3], 2), 16, 8)
		if err1 != nil || err2 != nil || err3 != nil {
			return RGBA{}, fmt.Errorf("非法 hex: %s", s)
		}
		return RGBA{uint8(r), uint8(g), uint8(b), 1}, nil
	case 6:
		r, err1 := strconv.ParseUint(h[0:2], 16, 8)
		g, err2 := strconv.ParseUint(h[2:4], 16, 8)
		b, err3 := strconv.ParseUint(h[4:6], 16, 8)
		if err1 != nil || err2 != nil || err3 != nil {
			return RGBA{}, fmt.Errorf("非法 hex: %s", s)
		}
		return RGBA{uint8(r), uint8(g), uint8(b), 1}, nil
	case 8:
		r, err1 := strconv.ParseUint(h[0:2], 16, 8)
		g, err2 := strconv.ParseUint(h[2:4], 16, 8)
		b, err3 := strconv.ParseUint(h[4:6], 16, 8)
		a, err4 := strconv.ParseUint(h[6:8], 16, 8)
		if err1 != nil || err2 != nil || err3 != nil || err4 != nil {
			return RGBA{}, fmt.Errorf("非法 hex: %s", s)
		}
		return RGBA{uint8(r), uint8(g), uint8(b), float64(a) / 255.0}, nil
	default:
		return RGBA{}, fmt.Errorf("非法 hex 长度: %s", s)
	}
}

func parseRGBFunc(s string) (RGBA, error) {
	i := strings.IndexByte(s, '(')
	j := strings.LastIndexByte(s, ')')
	if i < 0 || j < 0 {
		return RGBA{}, fmt.Errorf("非法 rgb(): %s", s)
	}
	parts := strings.Split(s[i+1:j], ",")
	if len(parts) < 3 || len(parts) > 4 {
		return RGBA{}, fmt.Errorf("非法 rgb() 参数数: %s", s)
	}
	r, err1 := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
	g, err2 := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
	b, err3 := strconv.ParseFloat(strings.TrimSpace(parts[2]), 64)
	a := 1.0
	var err4 error
	if len(parts) == 4 {
		a, err4 = strconv.ParseFloat(strings.TrimSpace(parts[3]), 64)
	}
	if err1 != nil || err2 != nil || err3 != nil || err4 != nil {
		return RGBA{}, fmt.Errorf("非法 rgb() 数值: %s", s)
	}
	return RGBA{clamp8(r), clamp8(g), clamp8(b), clamp01(a)}, nil
}

// parseColorMix 按 CSS Color 5 color-mix(in srgb, c1 p1%, c2 [p2%]) 预乘 alpha 规则混合。
func parseColorMix(tokens map[string]rawToken, s string) (RGBA, error) {
	inner := strings.TrimSpace(s[len("color-mix(") : len(s)-1])
	parts := splitTopLevel(inner, ',')
	if len(parts) != 3 {
		return RGBA{}, fmt.Errorf("不支持的 color-mix: %s", s)
	}
	c1, p1, hasP1, err := parseMixArg(tokens, parts[1])
	if err != nil {
		return RGBA{}, err
	}
	c2, p2, hasP2, err := parseMixArg(tokens, parts[2])
	if err != nil {
		return RGBA{}, err
	}
	switch {
	case hasP1 && !hasP2:
		p2 = 1 - p1
	case !hasP1 && hasP2:
		p1 = 1 - p2
	case !hasP1 && !hasP2:
		p1, p2 = 0.5, 0.5
	}
	sum := p1 + p2
	alphaMult := 1.0
	if sum == 0 {
		return RGBA{0, 0, 0, 0}, nil
	}
	if sum < 1 {
		alphaMult = sum
	}
	p1 /= sum
	p2 /= sum

	a := (c1.A*p1 + c2.A*p2)
	if a <= 0 {
		return RGBA{0, 0, 0, 0}, nil
	}
	r := (float64(c1.R)*c1.A*p1 + float64(c2.R)*c2.A*p2) / a
	g := (float64(c1.G)*c1.A*p1 + float64(c2.G)*c2.A*p2) / a
	b := (float64(c1.B)*c1.A*p1 + float64(c2.B)*c2.A*p2) / a
	return RGBA{clamp8(r), clamp8(g), clamp8(b), clamp01(a * alphaMult)}, nil
}

func parseMixArg(tokens map[string]rawToken, arg string) (RGBA, float64, bool, error) {
	arg = strings.TrimSpace(arg)
	// 找到尾部百分比（如 "80%"）
	fields := splitTopLevel(arg, ' ')
	if len(fields) >= 2 && strings.HasSuffix(fields[len(fields)-1], "%") {
		pctStr := strings.TrimSuffix(fields[len(fields)-1], "%")
		p, err := strconv.ParseFloat(pctStr, 64)
		if err != nil {
			return RGBA{}, 0, false, err
		}
		colorStr := strings.Join(fields[:len(fields)-1], " ")
		c, err := parseColor(tokens, colorStr)
		return c, p / 100.0, true, err
	}
	c, err := parseColor(tokens, arg)
	return c, 0, false, err
}

func splitTopLevel(s string, sep byte) []string {
	var res []string
	depth := 0
	start := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '(':
			depth++
		case ')':
			depth--
		case sep:
			if depth == 0 {
				part := strings.TrimSpace(s[start:i])
				if part != "" {
					res = append(res, part)
				}
				start = i + 1
			}
		}
	}
	if tail := strings.TrimSpace(s[start:]); tail != "" {
		res = append(res, tail)
	}
	return res
}

func parseDim(tokens map[string]rawToken, key string) (float64, error) {
	tok, ok := tokens[key]
	if !ok {
		return 0, fmt.Errorf("缺少维度令牌 %s", key)
	}
	switch v := tok.Value.(type) {
	case float64:
		return v, nil
	case string:
		s, err := resolveRef(tokens, v)
		if err != nil {
			return 0, err
		}
		s = strings.TrimSpace(strings.TrimSuffix(s, "px"))
		return strconv.ParseFloat(s, 64)
	default:
		return 0, fmt.Errorf("非法维度值 %s: %#v", key, tok.Value)
	}
}

func parseShadow(tokens map[string]rawToken, key string) ([]ShadowLayer, error) {
	tok, ok := tokens[key]
	if !ok {
		return nil, fmt.Errorf("缺少阴影令牌 %s", key)
	}
	s, err := resolveRef(tokens, fmt.Sprint(tok.Value))
	if err != nil {
		return nil, err
	}
	s = strings.TrimSpace(s)
	if s == "" || s == "none" {
		return nil, nil
	}
	segs := splitTopLevel(s, ',')
	var out []ShadowLayer
	for _, seg := range segs {
		fields := splitTopLevel(seg, ' ')
		var layer ShadowLayer
		var nums []float64
		for _, f := range fields {
			if f == "inset" {
				layer.Inset = true
				continue
			}
			if strings.HasSuffix(f, "px") || f == "0" || isNumeric(f) {
				v, err := strconv.ParseFloat(strings.TrimSuffix(f, "px"), 64)
				if err != nil {
					return nil, fmt.Errorf("阴影 %s 数值错误 %q: %w", key, f, err)
				}
				nums = append(nums, v)
				continue
			}
			c, err := parseColor(tokens, f)
			if err != nil {
				return nil, fmt.Errorf("阴影 %s 颜色错误 %q: %w", key, f, err)
			}
			layer.Color = c
		}
		if len(nums) >= 2 {
			layer.X, layer.Y = nums[0], nums[1]
		}
		if len(nums) >= 3 {
			layer.Blur = nums[2]
		}
		if len(nums) >= 4 {
			layer.Spread = nums[3]
		}
		if layer.Color.A > 0 {
			out = append(out, layer)
		}
	}
	return out, nil
}

func isNumeric(s string) bool {
	_, err := strconv.ParseFloat(s, 64)
	return err == nil
}

func clamp8(v float64) uint8 {
	r := math.Round(v)
	if r < 0 {
		return 0
	}
	if r > 255 {
		return 255
	}
	return uint8(r)
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func fmtColor(c RGBA) string {
	return fmt.Sprintf("s.RGBA(%d, %d, %d, %.4g)", c.R, c.G, c.B, math.Round(c.A*10000)/10000)
}

func fmtShadows(ls []ShadowLayer) string {
	if len(ls) == 0 {
		return "nil"
	}
	var b strings.Builder
	b.WriteString("[]ShadowLayer{")
	for _, l := range ls {
		fmt.Fprintf(&b, "{X: %g, Y: %g, Blur: %g, Spread: %g, Color: %s, Inset: %t},", l.X, l.Y, l.Blur, l.Spread, fmtColor(l.Color), l.Inset)
	}
	b.WriteString("}")
	return b.String()
}

func generateTokens(srcDir, root string) error {
	tokDir := filepath.Join(srcDir, "spec", "tokens")
	base, err := loadTokenFile(filepath.Join(tokDir, "base.tokens.json"))
	if err != nil {
		return err
	}
	lightRaw, err := loadTokenFile(filepath.Join(tokDir, "theme.light.tokens.json"))
	if err != nil {
		return err
	}
	darkRaw, err := loadTokenFile(filepath.Join(tokDir, "theme.dark.tokens.json"))
	if err != nil {
		return err
	}
	compactRaw, err := loadTokenFile(filepath.Join(tokDir, "density.compact.tokens.json"))
	if err != nil {
		return err
	}
	comfyRaw, err := loadTokenFile(filepath.Join(tokDir, "density.comfortable.tokens.json"))
	if err != nil {
		return err
	}
	r6Raw, err := loadTokenFile(filepath.Join(tokDir, "radius.6.tokens.json"))
	if err != nil {
		return err
	}
	r8Raw, err := loadTokenFile(filepath.Join(tokDir, "radius.8.tokens.json"))
	if err != nil {
		return err
	}
	r10Raw, err := loadTokenFile(filepath.Join(tokDir, "radius.10.tokens.json"))
	if err != nil {
		return err
	}
	rPillRaw, err := loadTokenFile(filepath.Join(tokDir, "radius.pill.tokens.json"))
	if err != nil {
		return err
	}

	light := mergeTokens(base, lightRaw)
	dark := mergeTokens(base, darkRaw)
	compact := mergeTokens(base, compactRaw)
	comfy := mergeTokens(base, comfyRaw)

	colorKeys := []struct{ field, key string }{
		{"Canvas", "color.bg.canvas"},
		{"Raised", "color.bg.raised"},
		{"Overlay", "color.bg.overlay"},
		{"Sunken", "color.bg.sunken"},
		{"FillHover", "color.fill.hover"},
		{"FillActive", "color.fill.active"},
		{"FillHoverSolid", "color.fill.hoverSolid"},
		{"FillActiveSolid", "color.fill.activeSolid"},
		{"FillSubtle", "color.fill.subtle"},
		{"Scrim", "color.scrim"},
		{"TextPrimary", "color.text.primary"},
		{"TextSecondary", "color.text.secondary"},
		{"TextTertiary", "color.text.tertiary"},
		{"TextDisabled", "color.text.disabled"},
		{"TextOnAccent", "color.text.onAccent"},
		{"LineSubtle", "color.line.subtle"},
		{"LineControl", "color.line.control"},
		{"LineControlHover", "color.line.controlHover"},
		{"LineFocus", "color.line.focus"},
		{"Accent", "color.accent"},
		{"Danger", "color.danger"},
		{"DangerRing", "color.dangerRing"},
		{"Success", "color.success"},
		{"Warning", "color.warning"},
		{"FieldBg", "color.field.bg"},
		{"Ring", "color.ring"},
		{"CardLine", "color.card.line"},
		{"BtnPrimary", "color.button.primary"},
		{"BtnPrimaryHover", "color.button.primaryHover"},
		{"BtnPrimaryActive", "color.button.primaryActive"},
		{"BtnOnPrimary", "color.button.onPrimary"},
		{"BtnOutline", "color.button.outline"},
		{"BtnOutlineHover", "color.button.outlineHover"},
		{"BtnOutlineActive", "color.button.outlineActive"},
		{"BtnOutlineLine", "color.button.outlineLine"},
		{"BtnOutlineLineHover", "color.button.outlineLineHover"},
		{"BtnSoft", "color.button.soft"},
		{"BtnSoftHover", "color.button.softHover"},
		{"BtnSoftActive", "color.button.softActive"},
		{"BtnGhostHover", "color.button.ghostHover"},
		{"BtnGhostActive", "color.button.ghostActive"},
		{"BtnDanger", "color.button.danger"},
		{"BtnDangerHover", "color.button.dangerHover"},
		{"BtnDangerActive", "color.button.dangerActive"},
		{"BtnDangerSoft", "color.button.dangerSoft"},
		{"BtnDangerSoftHover", "color.button.dangerSoftHover"},
		{"BtnDangerSoftActive", "color.button.dangerSoftActive"},
		{"TooltipBg", "color.tooltip.bg"},
		{"TooltipFg", "color.tooltip.fg"},
		{"MenuBg", "color.menu.bg"},
		{"SkeletonShine", "color.skeleton.shine"},
		{"ScrollbarThumb", "color.scrollbar.thumb"},
		{"ScrollbarThumbHover", "color.scrollbar.thumbHover"},
		{"FlowDot", "color.flow.dot"},
		{"TableSelectionRing", "color.table.selectionRing"},
		{"TableRangeLine", "color.table.rangeLine"},
		{"TableGuideLine", "color.table.guideLine"},
		{"TableTreeLine", "color.table.treeLine"},
	}

	avatarKeys := []struct{ field, key string }{
		{"Bg", "color.avatar.bg"},
		{"Ink", "color.avatar.ink"},
		{"Face", "color.avatar.face"},
		{"Black", "color.avatar.black"},
		{"Brown", "color.avatar.brown"},
		{"Gray", "color.avatar.gray"},
		{"Blue", "color.avatar.blue"},
		{"Green", "color.avatar.green"},
		{"Pink", "color.avatar.pink"},
		{"Violet", "color.avatar.violet"},
		{"Beard", "color.avatar.beard"},
	}

	shadowKeys := []struct{ field, key string }{
		{"Card", "shadow.card"},
		{"E1", "shadow.e1"},
		{"E2", "shadow.e2"},
		{"Tooltip", "shadow.tooltip"},
		{"Menu", "shadow.menu"},
		{"Lift", "shadow.lift"},
	}

	var buf bytes.Buffer
	buf.WriteString("// Code generated by cmd/satin-gen from ../Satin/spec/tokens. DO NOT EDIT.\n\n")
	buf.WriteString("package theme\n\nimport s \"github.com/egoist/mygo/style\"\n\n")

	buf.WriteString("// ShadowLayer 描述单层阴影（直接映射自 DTCG shadow 令牌）。\n")
	buf.WriteString("type ShadowLayer struct {\n\tX, Y, Blur, Spread float32\n\tColor s.Color\n\tInset bool\n}\n\n")

	buf.WriteString("// AvatarPalette 为 12 张 C 方向预设头像的 11 色语义表（深色压暗不反色）。\n")
	buf.WriteString("type AvatarPalette struct {\n")
	for _, k := range avatarKeys {
		fmt.Fprintf(&buf, "\t%s s.Color\n", k.field)
	}
	buf.WriteString("}\n\n")

	buf.WriteString("// Shadows 为全部层级阴影预设。\n")
	buf.WriteString("type Shadows struct {\n")
	for _, k := range shadowKeys {
		fmt.Fprintf(&buf, "\t%s []ShadowLayer\n", k.field)
	}
	buf.WriteString("}\n\n")

	buf.WriteString("// Palette 为 Satin 浅色/深色完整色彩与阴影集合（单源同步自 spec/tokens）。\n")
	buf.WriteString("type Palette struct {\n\tDark bool\n")
	for _, k := range colorKeys {
		fmt.Fprintf(&buf, "\t%s s.Color\n", k.field)
	}
	buf.WriteString("\tAvatar AvatarPalette\n\tShadow Shadows\n}\n\n")

	writePalette := func(name string, darkFlag bool, m map[string]rawToken) error {
		fmt.Fprintf(&buf, "var %s = Palette{\n\tDark: %t,\n", name, darkFlag)
		for _, k := range colorKeys {
			tok, ok := m[k.key]
			if !ok {
				return fmt.Errorf("palette %s 缺少令牌 %s", name, k.key)
			}
			c, err := parseColor(m, fmt.Sprint(tok.Value))
			if err != nil {
				return fmt.Errorf("palette %s[%s]: %w", name, k.key, err)
			}
			fmt.Fprintf(&buf, "\t%s: %s,\n", k.field, fmtColor(c))
		}
		buf.WriteString("\tAvatar: AvatarPalette{\n")
		for _, k := range avatarKeys {
			tok := m[k.key]
			c, err := parseColor(m, fmt.Sprint(tok.Value))
			if err != nil {
				return fmt.Errorf("avatar %s[%s]: %w", name, k.key, err)
			}
			fmt.Fprintf(&buf, "\t\t%s: %s,\n", k.field, fmtColor(c))
		}
		buf.WriteString("\t},\n\tShadow: Shadows{\n")
		for _, k := range shadowKeys {
			ls, err := parseShadow(m, k.key)
			if err != nil {
				return fmt.Errorf("shadow %s[%s]: %w", name, k.key, err)
			}
			fmt.Fprintf(&buf, "\t\t%s: %s,\n", k.field, fmtShadows(ls))
		}
		buf.WriteString("\t},\n}\n\n")
		return nil
	}

	if err := writePalette("lightPalette", false, light); err != nil {
		return err
	}
	if err := writePalette("darkPalette", true, dark); err != nil {
		return err
	}

	// Spacing 密度档
	buf.WriteString("// Spacing 为语义间距表（随密度档切换：紧凑 / 默认 / 宽松）。\n")
	buf.WriteString("type Spacing struct {\n\tGapTight, GapInline, GapStack, GapGroup, GapSection float32\n\tPadCard, PadPanel, PadPage float32\n}\n\n")

	writeSpacing := func(name string, m map[string]rawToken) error {
		vals := []string{
			"space.gap.tight", "space.gap.inline", "space.gap.stack",
			"space.gap.group", "space.gap.section",
			"space.pad.card", "space.pad.panel", "space.pad.page",
		}
		fields := []string{
			"GapTight", "GapInline", "GapStack", "GapGroup", "GapSection",
			"PadCard", "PadPanel", "PadPage",
		}
		fmt.Fprintf(&buf, "var %s = Spacing{\n", name)
		for i, k := range vals {
			d, err := parseDim(m, k)
			if err != nil {
				return err
			}
			fmt.Fprintf(&buf, "\t%s: %g,\n", fields[i], d)
		}
		buf.WriteString("}\n\n")
		return nil
	}
	if err := writeSpacing("spacingDefault", base); err != nil {
		return err
	}
	if err := writeSpacing("spacingCompact", compact); err != nil {
		return err
	}
	if err := writeSpacing("spacingComfortable", comfy); err != nil {
		return err
	}

	// Radii 固定阶梯 + 按钮圆角档
	buf.WriteString("// Radii 为基础圆角阶梯与按钮圆角档。\n")
	buf.WriteString("type Radii struct {\n\tXS, SM, MD, LG, XL, Full, Button float32\n}\n\n")
	rXS, _ := parseDim(base, "radius.xs")
	rSM, _ := parseDim(base, "radius.sm")
	rMD, _ := parseDim(base, "radius.md")
	rLG, _ := parseDim(base, "radius.lg")
	rXL, _ := parseDim(base, "radius.xl")
	rFull, _ := parseDim(base, "radius.full")
	rBtn6, _ := parseDim(mergeTokens(base, r6Raw), "radius.button")
	rBtn8, _ := parseDim(mergeTokens(base, r8Raw), "radius.button")
	rBtn10, _ := parseDim(mergeTokens(base, r10Raw), "radius.button")
	rBtnPill, _ := parseDim(mergeTokens(base, rPillRaw), "radius.button")
	pressText, _ := parseDim(base, "motion.press.text")
	pressIcon, _ := parseDim(base, "motion.press.icon")

	fmt.Fprintf(&buf, `const (
	RadiusXS   float32 = %g
	RadiusSM   float32 = %g
	RadiusMD   float32 = %g
	RadiusLG   float32 = %g
	RadiusXL   float32 = %g
	RadiusFull float32 = %g

	ButtonRadius6    float32 = %g
	ButtonRadius8    float32 = %g
	ButtonRadius10   float32 = %g
	ButtonRadiusPill float32 = %g

	PressScaleText float32 = %g
	PressScaleIcon float32 = %g
)
`, rXS, rSM, rMD, rLG, rXL, rFull, rBtn6, rBtn8, rBtn10, rBtnPill, pressText, pressIcon)

	// 间距基础刻度常量
	buf.WriteString("\n// 4px 基准间距刻度常量。\nconst (\n")
	for _, n := range []int{0, 2, 4, 6, 8, 10, 12, 14, 16, 20, 24, 28, 32, 40, 48, 64, 80} {
		v, err := parseDim(base, fmt.Sprintf("space.%d", n))
		if err != nil {
			return err
		}
		fmt.Fprintf(&buf, "\tSp%d float32 = %g\n", n, v)
	}
	buf.WriteString(")\n")

	return writeGo(filepath.Join(root, "theme", "tokens_gen.go"), buf.Bytes())
}

// ============================================================================
// 2. Motion 动效曲线与时长生成
// ============================================================================

type curveSpec struct {
	Name  string `json:"name"`
	Token string `json:"token"`
	CSS   string `json:"css"`
	Use   string `json:"use"`
}

func generateMotion(srcDir, root string) error {
	data, err := os.ReadFile(filepath.Join(srcDir, "spec", "motion", "curves.json"))
	if err != nil {
		return err
	}
	var curves []curveSpec
	if err := json.Unmarshal(data, &curves); err != nil {
		return err
	}
	var buf bytes.Buffer
	buf.WriteString(`// Code generated by cmd/satin-gen from ../Satin/spec/motion. DO NOT EDIT.

package motion

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

// Satin 6 档标准动效时长（与 spec/motion/durations.json 对齐）。
const (
	DurationInstant = 120 * time.Millisecond // 即时反馈：悬停、按下（100–150ms）
	DurationSmall   = 180 * time.Millisecond // 小型进入：Toast、Tooltip、菜单、勾选（150–250ms）
	DurationSmallOut = 140 * time.Millisecond // 小型离开（120–200ms）
	DurationMedium  = 280 * time.Millisecond // 中型进入：对话框、Popover、抽屉（250–350ms）
	DurationMediumOut = 190 * time.Millisecond // 中型离开（短约三分之一）
	DurationLarge   = 400 * time.Millisecond // 大型整页切换、全屏面板（350–500ms）
	DurationStagger = 40 * time.Millisecond  // 子元素错峰（20–50ms）
	DurationSpring  = 270 * time.Millisecond // 弹簧、过冲（同档 1.5 倍）
)

// cubicBezier 按 CSS cubic-bezier(x1, y1, x2, y2) 精确牛顿迭代求解缓动值。
func cubicBezier(x1, y1, x2, y2 float64) ui.Easing {
	cx := 3 * x1
	bx := 3*(x2-x1) - cx
	ax := 1 - cx - bx
	cy := 3 * y1
	by := 3*(y2-y1) - cy
	ay := 1 - cy - by
	sampleX := func(t float64) float64 { return ((ax*t+bx)*t + cx) * t }
	sampleY := func(t float64) float64 { return ((ay*t+by)*t + cy) * t }
	sampleDX := func(t float64) float64 { return (3*ax*t+2*bx)*t + cx }
	return func(xf float32) float32 {
		x := float64(xf)
		if x <= 0 {
			return 0
		}
		if x >= 1 {
			return 1
		}
		t := x
		for i := 0; i < 8; i++ {
			err := sampleX(t) - x
			if math.Abs(err) < 1e-6 {
				return float32(sampleY(t))
			}
			d := sampleDX(t)
			if math.Abs(d) < 1e-6 {
				break
			}
			t -= err / d
		}
		lo, hi := 0.0, 1.0
		t = x
		for i := 0; i < 16; i++ {
			v := sampleX(t)
			if math.Abs(v-x) < 1e-6 {
				break
			}
			if x > v {
				lo = t
			} else {
				hi = t
			}
			t = 0.5 * (lo + hi)
		}
		return float32(sampleY(t))
	}
}

// linearStops 按 CSS linear(...) 关键帧表做分段线性插值。
func linearStops(stops ...float64) ui.Easing {
	return func(tf float32) float32 {
		t := float64(tf)
		if t <= 0 {
			return float32(stops[0])
		}
		if t >= 1 {
			return float32(stops[len(stops)-1])
		}
		pos := t * float64(len(stops)-1)
		i := int(pos)
		if i >= len(stops)-1 {
			return float32(stops[len(stops)-1])
		}
		f := pos - float64(i)
		return float32(stops[i] + (stops[i+1]-stops[i])*f)
	}
}

// Satin 8 条标准缓动曲线（与 spec/motion/curves.json 一一对应）。
var (
`)

	nameMap := map[string]string{
		"ease.out":       "EaseOut",
		"ease.outStrong": "EaseOutStrong",
		"ease.in":        "EaseIn",
		"ease.inOut":     "EaseInOut",
		"ease.overshoot": "EaseOvershoot",
		"ease.open":      "EaseOpen",
		"ease.spring":    "EaseSpring",
		"linear":         "EaseLinear",
	}
	for _, c := range curves {
		goName := nameMap[c.Name]
		if goName == "" {
			continue
		}
		switch {
		case c.CSS == "linear":
			fmt.Fprintf(&buf, "\t// %s：%s\n\t%s ui.Easing = func(t float32) float32 { return t }\n", goName, c.Use, goName)
		case strings.HasPrefix(c.CSS, "cubic-bezier("):
			inner := strings.TrimSuffix(strings.TrimPrefix(c.CSS, "cubic-bezier("), ")")
			fmt.Fprintf(&buf, "\t// %s：%s\n\t%s = cubicBezier(%s)\n", goName, c.Use, goName, inner)
		case strings.HasPrefix(c.CSS, "linear("):
			inner := strings.TrimSuffix(strings.TrimPrefix(c.CSS, "linear("), ")")
			fmt.Fprintf(&buf, "\t// %s：%s\n\t%s = linearStops(%s)\n", goName, c.Use, goName, inner)
		}
	}
	buf.WriteString(")\n")
	return writeGo(filepath.Join(root, "motion", "curves_gen.go"), buf.Bytes())
}

// ============================================================================
// 3. Icons 146 个单色线性图标（按需常量 + 独立 registry 子包）
// ============================================================================

func toGoIdent(kebab string) string {
	parts := strings.Split(kebab, "-")
	var b strings.Builder
	for _, p := range parts {
		if p == "" {
			continue
		}
		b.WriteString(strings.ToUpper(p[:1]) + p[1:])
	}
	return b.String()
}

func readFirstExisting(paths ...string) ([]byte, error) {
	var lastErr error
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err == nil {
			return data, nil
		}
		lastErr = err
	}
	return nil, lastErr
}

func generateIcons(srcDir, root string) error {
	data, err := readFirstExisting(
		filepath.Join(srcDir, "packages", "satin-ui", "src", "foundation", "icons.js"),
		filepath.Join(srcDir, "packages", "satin-ui", "src", "icons.js"),
	)
	if err != nil {
		return err
	}
	reSingle := regexp.MustCompile(`"([a-z0-9-]+)"\s*:\s*'([^']+)'`)
	reDouble := regexp.MustCompile(`"([a-z0-9-]+)"\s*:\s*("(?:\\.|[^"\\])*")`)
	type item struct{ name, ident, inner string }
	var items []item
	if matches := reSingle.FindAllStringSubmatch(string(data), -1); len(matches) >= 100 {
		for _, m := range matches {
			items = append(items, item{name: m[1], ident: toGoIdent(m[1]), inner: m[2]})
		}
	} else {
		for _, m := range reDouble.FindAllStringSubmatch(string(data), -1) {
			unq, uerr := strconv.Unquote(m[2])
			if uerr != nil {
				continue
			}
			items = append(items, item{name: m[1], ident: toGoIdent(m[1]), inner: unq})
		}
	}
	if len(items) < 100 {
		return fmt.Errorf("提取图标过少: %d", len(items))
	}
	sort.Slice(items, func(i, j int) bool { return items[i].name < items[j].name })

	// icons/icons_gen.go：每个图标为独立 Def 常量，支持 Go 链接器按需裁剪
	var buf bytes.Buffer
	buf.WriteString("// Code generated by cmd/satin-gen from ../Satin/packages/satin-ui/src/icons.js. DO NOT EDIT.\n\n")
	buf.WriteString("package icons\n\n")
	fmt.Fprintf(&buf, "// Count 为 Satin 单色线性图标总数（%d 个，Lucide ISC 许可）。\nconst Count = %d\n\n", len(items), len(items))
	buf.WriteString("const (\n")
	for _, it := range items {
		fmt.Fprintf(&buf, "\t%s Def = %q\n", it.ident, it.inner)
	}
	buf.WriteString(")\n")
	if err := writeGo(filepath.Join(root, "icons", "icons_gen.go"), buf.Bytes()); err != nil {
		return err
	}

	// icons/registry/registry_gen.go：独立子包按名查表，仅设计稿总览与检查器按需导入
	var rbuf bytes.Buffer
	rbuf.WriteString("// Code generated by cmd/satin-gen from ../Satin/packages/satin-ui/src/icons.js. DO NOT EDIT.\n\n")
	rbuf.WriteString("package registry\n\nimport \"github.com/kittors/satin-mygo/icons\"\n\n")
	rbuf.WriteString("var all = map[string]icons.Def{\n")
	for _, it := range items {
		fmt.Fprintf(&rbuf, "\t%q: icons.%s,\n", it.name, it.ident)
	}
	rbuf.WriteString("}\n\n")
	rbuf.WriteString("var names = []string{\n")
	for _, it := range items {
		fmt.Fprintf(&rbuf, "\t%q,\n", it.name)
	}
	rbuf.WriteString("}\n\n")
	rbuf.WriteString("// ByName 按 kebab-case 名称查图标。\nfunc ByName(name string) (icons.Def, bool) { d, ok := all[name]; return d, ok }\n\n")
	rbuf.WriteString("// Names 返回全部已排序图标名。\nfunc Names() []string { out := make([]string, len(names)); copy(out, names); return out }\n")
	return writeGo(filepath.Join(root, "icons", "registry", "registry_gen.go"), rbuf.Bytes())
}

// ============================================================================
// 4. Avatars 12 张 C 方向圆润预设头像（单源同步自 avatar-presets.js）
// ============================================================================

func generateAvatars(srcDir, root string) error {
	data, err := readFirstExisting(
		filepath.Join(srcDir, "packages", "satin-ui", "src", "data", "avatar-presets.js"),
		filepath.Join(srcDir, "packages", "satin-ui", "src", "avatar-presets.js"),
	)
	if err != nil {
		return err
	}
	text := string(data)
	sMatch := regexp.MustCompile(`const S = (\{[^\n]+\});`).FindStringSubmatch(text)
	pMatch := regexp.MustCompile(`const P = (\[[^\n]+\]);`).FindStringSubmatch(text)
	if len(sMatch) != 2 || len(pMatch) != 2 {
		return fmt.Errorf("无法从 avatar-presets.js 解析 S 或 P")
	}

	var shared map[string]string
	if err := json.Unmarshal([]byte(sMatch[1]), &shared); err != nil {
		return fmt.Errorf("解析 S: %w", err)
	}
	var presets []any
	if err := json.Unmarshal([]byte(pMatch[1]), &presets); err != nil {
		return fmt.Errorf("解析 P: %w", err)
	}

	var buf bytes.Buffer
	buf.WriteString("// Code generated by cmd/satin-gen from ../Satin/packages/satin-ui/src/avatar-presets.js. DO NOT EDIT.\n\n")
	buf.WriteString("package avatars\n\n")

	buf.WriteString("type layerSpec struct {\n\tD           string\n\tFill        string\n\tStroke      string\n\tStrokeWidth float64\n\tNoStroke    bool\n\tMode        int // 0=大小皆有 1=仅大图(>24) 2=仅小图(<=24)\n}\n\n")
	buf.WriteString("type presetSpec struct {\n\tID     string\n\tShirt  string\n\tLayers []layerSpec\n}\n\n")

	// 输出共享路径 S
	sKeys := make([]string, 0, len(shared))
	for k := range shared {
		sKeys = append(sKeys, k)
	}
	sort.Strings(sKeys)
	buf.WriteString("var sharedPaths = map[string]string{\n")
	for _, k := range sKeys {
		fmt.Fprintf(&buf, "\t%q: %q,\n", k, shared[k])
	}
	buf.WriteString("}\n\n")

	// 输出 12 个 preset
	buf.WriteString("var presets = []presetSpec{\n")
	for _, rawP := range presets {
		arr := rawP.([]any)
		id := arr[0].(string)
		shirt := arr[1].(string)
		layers := arr[2].([]any)
		fmt.Fprintf(&buf, "\t{ID: %q, Shirt: %q, Layers: []layerSpec{\n", id, shirt)
		for _, rawL := range layers {
			la := rawL.([]any)
			d := la[0].(string)
			var fill, stroke string
			var sw float64
			var noStroke bool
			var mode int
			if len(la) >= 2 && la[1] != nil {
				if attr, ok := la[1].([]any); ok {
					if len(attr) >= 1 {
						if s, ok := attr[0].(string); ok {
							fill = s
						}
					}
					if len(attr) >= 2 {
						if s, ok := attr[1].(string); ok {
							stroke = s
						}
					}
					if len(attr) >= 3 {
						if n, ok := attr[2].(float64); ok {
							sw = n
						}
					}
					if len(attr) >= 4 {
						if n, ok := attr[3].(float64); ok && n != 0 {
							noStroke = true
						}
					}
				}
			}
			if len(la) >= 3 {
				if n, ok := la[2].(float64); ok {
					mode = int(n)
				}
			}
			fmt.Fprintf(&buf, "\t\t{D: %q, Fill: %q, Stroke: %q, StrokeWidth: %g, NoStroke: %t, Mode: %d},\n",
				d, fill, stroke, sw, noStroke, mode)
		}
		buf.WriteString("\t}},\n")
	}
	buf.WriteString("}\n")

	return writeGo(filepath.Join(root, "avatars", "presets_gen.go"), buf.Bytes())
}
