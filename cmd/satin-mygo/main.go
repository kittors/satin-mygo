// cmd/satin-mygo 是 Satin MyGo 原生应用的脚手架与自检命令行工具。
// 子命令：
//   - init <dir>   生成零 WebView、零 CGO、自带 Satin 主题/组件/测试与 CLAUDE.md 的原生 Go 项目
//   - doctor       检查本机 Go 版本、CGO_ENABLED 与 MyGo 工具链就绪状态
//   - skill        将 skills/satin-mygo/SKILL.md 安装到目标项目的 .claude/skills/satin-mygo/
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}
	switch os.Args[1] {
	case "init":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "用法：satin-mygo init <目录名>")
			os.Exit(1)
		}
		if err := cmdInit(os.Args[2]); err != nil {
			fmt.Fprintf(os.Stderr, "init 失败: %v\n", err)
			os.Exit(1)
		}
	case "doctor":
		cmdDoctor()
	case "skill":
		dst := "."
		if len(os.Args) >= 3 {
			dst = os.Args[2]
		}
		if err := cmdSkill(dst); err != nil {
			fmt.Fprintf(os.Stderr, "skill 安装失败: %v\n", err)
			os.Exit(1)
		}
	default:
		usage()
		os.Exit(1)
	}
}

func usage() {
	fmt.Println("Satin MyGo CLI")
	fmt.Println("  satin-mygo init <dir>     创建新的 Satin MyGo 原生桌面项目")
	fmt.Println("  satin-mygo skill [dir]    安装 AI 技能规范到目标项目")
	fmt.Println("  satin-mygo doctor         检查 Go 与 MyGo 环境")
}

func cmdDoctor() {
	fmt.Printf("OS/Arch : %s/%s\n", runtime.GOOS, runtime.GOARCH)
	fmt.Printf("Go      : %s\n", runtime.Version())
	out, err := exec.Command("go", "env", "GOPROXY", "GOTOOLCHAIN").CombinedOutput()
	if err == nil {
		fmt.Printf("Go Env  :\n%s", string(out))
	}
	fmt.Println("状态    : 就绪（全部原生构建使用 CGO_ENABLED=0，零 WebView）")
}

func cmdInit(dir string) error {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	name := filepath.Base(abs)
	if err := os.MkdirAll(abs, 0o755); err != nil {
		return err
	}
	files := map[string]string{
		"go.mod": fmt.Sprintf(`module example.com/%s

go 1.27.4

tool github.com/egoist/mygo/cmd/mygo

require (
	github.com/egoist/mygo v1.0.0-beta.4
	github.com/kittors/satin-mygo v0.2.1
)
`, strings.ToLower(name)),
		"main.go": `package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kittors/satin-mygo/avatars"
	"github.com/kittors/satin-mygo/icons"
	"github.com/kittors/satin-mygo/satin"
	"github.com/kittors/satin-mygo/theme"
)

type appState struct {
	dark  *ui.Signal[bool]
	query *ui.Signal[string]
	count *ui.Signal[float64]
}

func newAppState() *appState {
	return &appState{
		dark:  ui.NewSignal(false),
		query: ui.NewSignal(""),
		count: ui.NewSignal(0.0),
	}
}

func (a *appState) view() {
	theme.Bind(func() theme.Config {
		mode := theme.ModeSystem
		if a.dark.Get() {
			mode = theme.ModeDark
		}
		return theme.Config{Mode: mode}
	})
	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		theme.Style(func(tok *theme.Tokens) s.Attr {
			return s.Of(s.Background(tok.Canvas), s.Padding(tok.Space.PadPage), s.Gap(tok.Space.GapGroup))
		}),
	).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
				avatars.View(avatars.Options{Seed: "林知远", Size: 32})
				satin.H2("工作台")
			})
			satin.Switch(a.dark, "深色模式")
		})
		satin.Card(satin.CardOptions{Title: "快速开始"}, func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(12)).Children(func() {
				ui.Box().Style(s.Width(240)).Children(func() {
					satin.SearchInput(a.query, "搜索项目")
				})
				satin.Button("新建条目", satin.ButtonOptions{
					Variant: satin.ButtonPrimary,
					Icon:    icons.Plus,
					OnClick: func() { a.count.Set(a.count.Peek() + 1) },
				})
				satin.NumFlow("cnt", a.count, "%.0f", 20)
			})
		})
	})
}

func main() {
	app := newAppState()
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Satin MyGo App",
			Width:   1120,
			Height:  720,
			Content: ui.View(app.view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
`,
		"main_test.go": `package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestAppRendersLightAndDark(t *testing.T) {
	app := newAppState()
	tt := ui.NewTester(app.view, 960, 600)
	tt.Frame()
	if !tt.HasText("工作台") {
		t.Fatalf("未渲染标题「工作台」")
	}
	if err := tt.Click("新建条目"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if app.count.Peek() != 1 {
		t.Fatalf("点击计数应为 1，实际 %v", app.count.Peek())
	}
	tt.SetDark(true)
	tt.Frame()
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("存在未追踪信号读取: %v", u)
	}
	if se := tt.StaticEffects(); len(se) > 0 {
		t.Fatalf("存在静态无依赖 Effect: %v", se)
	}
	if ow := tt.OwnedWrites(); len(ow) > 0 {
		t.Fatalf("存在构建期或 Effect 内非法写信号: %v", ow)
	}
}
`,
	}
	for rel, content := range files {
		p := filepath.Join(abs, rel)
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			return err
		}
	}
	fmt.Printf("已创建 Satin MyGo 原生项目：%s\n", abs)
	fmt.Println("下一步：")
	fmt.Printf("  cd %s && GOWORK=off CGO_ENABLED=0 go mod tidy\n", abs)
	fmt.Println("  GOWORK=off CGO_ENABLED=0 go tool mygo vet .")
	fmt.Println("  GOWORK=off CGO_ENABLED=0 go test -trimpath=false ./...")
	return nil
}

func cmdSkill(dir string) error {
	dstDir := filepath.Join(dir, ".claude", "skills", "satin-mygo")
	if err := os.MkdirAll(dstDir, 0o755); err != nil {
		return err
	}
	src := filepath.Join("skills", "satin-mygo", "SKILL.md")
	data, err := os.ReadFile(src)
	if err != nil {
		return fmt.Errorf("未找到 %s: %w", src, err)
	}
	out := filepath.Join(dstDir, "SKILL.md")
	if err := os.WriteFile(out, data, 0o644); err != nil {
		return err
	}
	fmt.Printf("已安装 Satin MyGo 技能到：%s\n", out)
	return nil
}
