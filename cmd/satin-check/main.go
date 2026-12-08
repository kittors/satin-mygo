// cmd/satin-check 是面向 MyGo 原生界面的「AI 味七个根源」与 Satin 规范 Go AST 静态检查器。
// 用法：CGO_ENABLED=0 go run ./cmd/satin-check [-json] [目录或文件...]
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// Finding 单条违规记录（映射至 AI 味七个根源之一）。
type Finding struct {
	Rule     string `json:"rule"`
	Root     string `json:"root"`     // self-talk / fake / misfit / noise / semantics / ideal / abrupt
	Severity string `json:"severity"` // error / warn
	File     string `json:"file"`
	Line     int    `json:"line"`
	Message  string `json:"message"`
}

var (
	// 自说自话：禁止出现的 AI 废话与调试信息
	selfTalkPhrases = []string{
		"这是对话的开始",
		"从下面挑一个开始",
		"先写点什么再发送",
		"服务端算了",
		"所有组件即时跟着变",
		"往上翻会继续加载",
		"可以一直往下写",
	}
	// 模板未改动占位符（防止评测或脚手架空跑假通过）
	placeholderPhrases = []string{
		"在这里实现页面",
	}
	// 英文全大写装饰眉题（如 "WORKSPACE / PROJECTS"、"YOUR AI COMPANION"）
	eyebrowRe = regexp.MustCompile(`^[A-Z][A-Z0-9\s·/|,_-]{5,}$`)
	// 魔法棒/装饰 emoji
	aiEmojiRe = regexp.MustCompile(`[✨🚀🔥🎉💡🤖⭐🌟]`)
	// 裸调 MyGo 预制外观控件（绕过 Satin 令牌/圆角/对比度/动效规范）
	rawUIControls = map[string]string{
		"Button":        "satin.Button",
		"PrimaryButton": "satin.Button(..., ButtonPrimary)",
		"AlertDialog":   "satin.Confirm",
		"Dialog":        "satin.Dialog",
		"Checkbox":      "satin.Checkbox",
		"Switch":        "satin.Switch",
		"Radio":         "satin.Radio",
		"TextInput":     "satin.Input",
		"TextArea":      "satin.TextArea",
		"Select":        "satin.Select",
		"Segmented":     "satin.Segmented",
		"Tabs":          "satin.Tabs",
		"Slider":        "satin.Slider",
		"Card":          "satin.Card",
		"Table":         "table.SimpleTable / table.DataGrid",
	}
)

func main() {
	asJSON := flag.Bool("json", false, "以 JSON 输出结果")
	flag.Parse()

	targets := flag.Args()
	if len(targets) == 0 {
		targets = []string{"."}
	}

	var all []Finding
	for _, root := range targets {
		info, err := os.Stat(root)
		if err != nil {
			fmt.Fprintf(os.Stderr, "satin-check: %v\n", err)
			os.Exit(2)
		}
		var findings []Finding
		if !info.IsDir() {
			findings, err = CheckFile(root)
		} else {
			findings, err = CheckDir(root)
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "satin-check: %v\n", err)
			os.Exit(2)
		}
		all = append(all, findings...)
	}

	errCount, warnCount := 0, 0
	for _, f := range all {
		if f.Severity == "error" {
			errCount++
		} else {
			warnCount++
		}
	}

	if *asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(map[string]any{
			"errors":   errCount,
			"warnings": warnCount,
			"findings": all,
		})
	} else {
		for _, f := range all {
			fmt.Printf("[%s][%s/%s] %s:%d %s\n", strings.ToUpper(f.Severity), f.Root, f.Rule, f.File, f.Line, f.Message)
		}
		fmt.Printf("satin-check: %d error, %d warn\n", errCount, warnCount)
	}
	if errCount > 0 {
		os.Exit(1)
	}
}

// CheckDir 扫描目录内所有业务 Go 源码（自动跳过 *_gen.go、*_test.go、theme/ 令牌定义与隐藏目录）。
func CheckDir(root string) ([]Finding, error) {
	var out []Finding
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			name := d.Name()
			if name != "." && strings.HasPrefix(name, ".") {
				return filepath.SkipDir
			}
			if name == "vendor" || name == "third_party" || name == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") || strings.HasSuffix(p, "_gen.go") {
			return nil
		}
		norm := filepath.ToSlash(p)
		if strings.Contains(norm, "/theme/") || strings.HasPrefix(norm, "theme/") ||
			strings.Contains(norm, "/cmd/satin-check/") || strings.Contains(norm, "/cmd/satin-gen/") {
			return nil
		}
		fsFindings, err := CheckFile(p)
		if err != nil {
			return err
		}
		out = append(out, fsFindings...)
		return nil
	})
	return out, err
}

// CheckFile 解析单个 Go 源文件并执行全部 AI 味七个根源与 Satin 规范规则。
func CheckFile(path string) ([]Finding, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return CheckSource(path, src)
}

// CheckSource 对给定 Go 源码字节流执行 AST 静态检查。
func CheckSource(filename string, src []byte) ([]Finding, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filename, src, 0)
	if err != nil {
		return nil, err
	}

	var out []Finding
	add := func(pos token.Pos, rule, root, sev, msg string) {
		p := fset.Position(pos)
		out = append(out, Finding{
			Rule:     rule,
			Root:     root,
			Severity: sev,
			File:     filename,
			Line:     p.Line,
			Message:  msg,
		})
	}

	uiPkgs := map[string]bool{"ui": true}
	stylePkgs := map[string]bool{"style": true}
	themePkgs := map[string]bool{"theme": true}
	satinPkgs := map[string]bool{"satin": true, "chat": true, "table": true, "recipes": true, "avatars": true}
	for _, imp := range file.Imports {
		p, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			continue
		}
		alias := ""
		if imp.Name != nil && imp.Name.Name != "_" && imp.Name.Name != "." {
			alias = imp.Name.Name
		}
		switch {
		case p == "github.com/egoist/mygo/ui":
			if alias != "" {
				uiPkgs[alias] = true
			}
		case p == "github.com/egoist/mygo/style":
			if alias != "" {
				stylePkgs[alias] = true
			}
		case strings.HasSuffix(p, "/theme"):
			if alias != "" {
				themePkgs[alias] = true
			}
		case strings.HasSuffix(p, "/satin"), strings.HasSuffix(p, "/chat"), strings.HasSuffix(p, "/table"),
			strings.HasSuffix(p, "/recipes"), strings.HasSuffix(p, "/avatars"):
			if alias != "" {
				satinPkgs[alias] = true
			}
		}
	}

	uiViewCalls := map[string]bool{
		"Column": true, "Row": true, "Box": true, "Stack": true, "Scroll": true,
		"Text": true, "View": true, "Canvas": true, "Avatar": true,
		"Button": true, "PrimaryButton": true, "TextInput": true, "TextArea": true,
	}
	transitionPropFields := map[string]bool{
		"Colors": true, "Pose": true, "Opacity": true, "Size": true, "Position": true,
		"Background": true, "TextColor": true, "BorderColor": true, "Shadow": true, "Radius": true,
	}

	hasViewFn := false
	hasThemeUse := false
	hasSatinUse := false
	hasMaxWidth := false
	hasCenterAlign := false
	var firstViewPos token.Pos
	var firstMaxWidthPos token.Pos

	ast.Inspect(file, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.FuncDecl:
			if x.Type != nil && x.Type.Params != nil {
				for _, fld := range x.Type.Params.List {
					if star, ok := fld.Type.(*ast.StarExpr); ok {
						if sel, ok := star.X.(*ast.SelectorExpr); ok && sel.Sel.Name == "Context" {
							if pkgIdent, ok := sel.X.(*ast.Ident); ok && uiPkgs[pkgIdent.Name] {
								add(fld.Pos(), "no-legacy-mygo-0x", "ideal", "error", "检测到已淘汰的 MyGo 0.x 视图签名 *ui.Context，请升级为 MyGo 1.0 无参视图函数 func() 并通过 ui.Current() / Signal 驱动状态")
							}
						}
					}
				}
			}

		case *ast.CallExpr:
			if sel, ok := x.Fun.(*ast.SelectorExpr); ok {
				pkgIdent, _ := sel.X.(*ast.Ident)
				pkg := ""
				if pkgIdent != nil {
					pkg = pkgIdent.Name
				}
				name := sel.Sel.Name
				isUI := uiPkgs[pkg]
				isStyle := stylePkgs[pkg]
				isTheme := themePkgs[pkg]
				isSatin := satinPkgs[pkg]

				if isUI && uiViewCalls[name] {
					hasViewFn = true
					if firstViewPos == token.NoPos {
						firstViewPos = x.Pos()
					}
				}
				if isTheme && (name == "Apply" || name == "Bind" || name == "Of" || name == "Reader" || name == "With" || name == "Style" || name == "Color" || name == "OfPainter") {
					hasThemeUse = true
				}
				if isSatin {
					hasSatinUse = true
				}
				if name == "MaxWidth" {
					hasMaxWidth = true
					if firstMaxWidthPos == token.NoPos {
						firstMaxWidthPos = x.Pos()
					}
				}
				if name == "AlignItems" {
					add(x.Pos(), "no-legacy-mygo-0x", "ideal", "error", "检测到已淘汰的 MyGo 0.x 方法 AlignItems(...)，请改用 MyGo 1.0 样式属性 s.Align(s.Center)")
				}
				if name == "Center" || (name == "Align" && len(x.Args) == 1) {
					hasCenterAlign = true
				}
				// 0. 防呆：MyGo RGBA 第 4 参数 alpha 为 0..1 浮点，误传 >1 整数会被截断成 100% 不透明
				if isStyle && name == "RGBA" && len(x.Args) == 4 {
					if lit, ok := x.Args[3].(*ast.BasicLit); ok && (lit.Kind == token.INT || lit.Kind == token.FLOAT) {
						if v, err := strconv.ParseFloat(lit.Value, 64); err == nil && v > 1.0 {
							add(lit.Pos(), "rgba-alpha-range", "ideal", "error", fmt.Sprintf("%s.RGBA 第 4 参数 alpha=%g 必须在 0..1 范围内（非 0..255）", pkg, v))
						}
					}
				}
				// 0.5 拦截 MyGo 0.x 已移除的 ui.Hex / ui.RGB / ui.RGBA 颜色构造函数
				if isUI && (name == "Hex" || name == "RGB" || name == "RGBA") {
					add(x.Pos(), "no-legacy-mygo-0x", "ideal", "error", fmt.Sprintf("检测到已淘汰的 MyGo 0.x 颜色函数 %s.%s(...)，请改用 theme.Of() / theme.Style(...) 令牌", pkg, name))
				}

				// 1. 根源「假」：严禁调用 ui.Avatar 生成文字头像
				if isUI && name == "Avatar" {
					add(x.Pos(), "no-text-avatar", "fake", "error", "严禁使用 ui.Avatar 文字头像，请改用 avatars.View(avatars.Options{Seed: ...})")
				}
				// 2. 根源「只在理想条件下成立」：业务代码禁止写死颜色（必须走 theme.Of() / theme.Style(...) 令牌）
				if isStyle && (name == "Hex" || name == "RGB" || name == "RGBA") {
					add(x.Pos(), "no-hardcoded-color", "ideal", "error", fmt.Sprintf("不要在界面里写死 %s.%s(...)，请改用 theme.Of() / theme.Style(...) 令牌以同时兼容浅/深两套主题", pkg, name))
				}
				// 3. 根源「堆信号」：禁止滥用渐变与彩色投影
				if name == "GradientFill" || name == "BorderGradient" ||
					name == "LinearGradient" || name == "ConicGradient" || name == "RadialGradient" ||
					name == "FillGradient" || name == "FillConicGradient" || name == "FillRadialGradient" {
					add(x.Pos(), "no-gradient", "noise", "error", "禁止堆叠渐变背景或描边，保持苹果克制纯色层级")
				}
				// 4. 根源「照搬」：拦截裸用 MyGo 默认外观控件绕过 Satin 规范组件
				if isUI {
					if repl, bad := rawUIControls[name]; bad {
						sev := "warn"
						if name == "PrimaryButton" || name == "AlertDialog" || name == "Table" || name == "Button" {
							sev = "error"
						}
						add(x.Pos(), "use-satin-component", "misfit", sev, fmt.Sprintf("禁止裸用 ui.%s 绕过 Satin 规范，请改用 %s（确保胶囊圆角、字阶、对比度与动效一致）", name, repl))
					}
				}
				// 5. 根源「只在理想条件下成立」：间距优先使用 4 的倍数或语义令牌
				if name == "Gap" || name == "Padding" {
					for _, arg := range x.Args {
						if lit, ok := arg.(*ast.BasicLit); ok && lit.Kind == token.INT {
							if v, err := strconv.Atoi(lit.Value); err == nil && v > 6 && v%4 != 0 && v != 10 && v != 14 {
								add(arg.Pos(), "spacing-grid", "ideal", "warn", fmt.Sprintf("间距 %d 不是 4 的倍数，请改用 theme.Sp* 或 tok.Space.*", v))
							}
						}
					}
				}
				// 6. 根源「照搬」：禁止随意写死超大字号绕过 Satin 字阶（28/22/17/15/14/13/12/11）
				if name == "FontSize" && len(x.Args) == 1 {
					if lit, ok := x.Args[0].(*ast.BasicLit); ok && (lit.Kind == token.INT || lit.Kind == token.FLOAT) {
						if v, err := strconv.ParseFloat(lit.Value, 64); err == nil && v > 28 {
							add(lit.Pos(), "type-scale", "misfit", "warn", fmt.Sprintf("字号 %g 超出 Satin 最大字阶 Display=28，请改用 satin.Display/H1/H2/H3 或 tok.Type.*", v))
						}
					}
				}
				// 7. 根源「生硬」：ui.Animate(&ui.Transition{...}) 未显式声明过渡属性开关时默认全开，容易误过渡位置与尺寸
				if (isUI && name == "Animate" && len(x.Args) == 1) || (name == "Transition" && len(x.Args) == 1) {
					arg := x.Args[0]
					if unary, ok := arg.(*ast.UnaryExpr); ok && unary.Op == token.AND {
						arg = unary.X
					}
					if cl, ok := arg.(*ast.CompositeLit); ok {
						hasExplicitProp := false
						for _, elt := range cl.Elts {
							if kv, ok := elt.(*ast.KeyValueExpr); ok {
								if id, ok := kv.Key.(*ast.Ident); ok && transitionPropFields[id.Name] {
									hasExplicitProp = true
								}
							}
						}
						if !hasExplicitProp {
							add(x.Pos(), "transition-explicit-colors", "abrupt", "warn", "ui.Transition 建议显式声明 Colors/Pose/Opacity 等过渡属性开关或改用 motion.* 预设，防止误过渡位置与尺寸")
						}
					}
				}
			}

		case *ast.BasicLit:
			if x.Kind == token.STRING {
				s, err := strconv.Unquote(x.Value)
				if err != nil {
					return true
				}
				trimmed := strings.TrimSpace(s)
				// 8. 根源「假」：拦截未修改的模板占位文案
				for _, ph := range placeholderPhrases {
					if strings.Contains(trimmed, ph) {
						add(x.Pos(), "no-placeholder-template", "fake", "error", fmt.Sprintf("仍包含未实现的模板占位文案 %q", ph))
					}
				}
				// 9. 根源「自说自话」：禁止 AI 废话与调试文案
				for _, bad := range selfTalkPhrases {
					if strings.Contains(trimmed, bad) {
						add(x.Pos(), "copy-self-talk", "self-talk", "error", fmt.Sprintf("发现自说自话/调试废话文案 %q，请删除", bad))
					}
				}
				// 10. 根源「照搬」：禁止 AI 模板式全大写英文装饰眉题
				if len(trimmed) >= 8 && eyebrowRe.MatchString(trimmed) && strings.Contains(trimmed, " ") {
					add(x.Pos(), "no-eyebrow-en", "misfit", "warn", fmt.Sprintf("疑似英文装饰眉题 %q，中文桌面产品请移除装饰性英文小标题", trimmed))
				}
				// 11. 根源「堆信号」：禁止装饰性 emoji
				if aiEmojiRe.MatchString(trimmed) {
					add(x.Pos(), "no-decorative-emoji", "noise", "error", fmt.Sprintf("界面文本包含装饰 emoji %q，请改用 icons.* 单色线性图标", trimmed))
				}
			}
		}
		return true
	})

	// 12. 根源「只在理想条件下成立」：包含 UI 视图函数的业务文件必须接入 Satin 主题令牌（防止漏接浅/深主题）
	if hasViewFn && !hasThemeUse && !hasSatinUse {
		add(firstViewPos, "require-theme-apply", "ideal", "error", "UI 视图未调用 theme.Apply() / theme.Bind(...) / theme.Of() / theme.Style(...) 且未使用 Satin 组件，无法统一字阶、圆角与浅/深主题")
	}
	// 13. 根源「只在理想条件下成立」：窄栏 MaxWidth 需配合外层 s.Align(s.Center) 防止宽屏贴左
	if hasViewFn && hasMaxWidth && !hasCenterAlign {
		add(firstMaxWidthPos, "narrow-layout-center", "ideal", "warn", "使用了 MaxWidth(...) 限制内容宽度，请确保外层列设置 s.Align(s.Center)，避免宽屏下内容贴死左侧")
	}

	return out, nil
}
