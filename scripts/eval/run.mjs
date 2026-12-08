// MyGo 原生 AI 评测：用低档模型（codex exec，gpt-6-luna / gpt-6.1-terra，medium）
// 在 /tmp/satin-mygo-eval/<batch>/ 下对比「没有 Satin 技能（裸 MyGo）」与「有 Satin MyGo 技能」，
// 自动检查构建、satin-check 七根源静态错误、离屏 1280×800 浅/深截图与拼图。
// 用法：node scripts/eval/run.mjs --batch m1 --models clirelay/gpt-6-luna,clirelay/gpt-6.1-terra --jobs 2
import fs from "node:fs";
import path from "node:path";
import { spawn, spawnSync } from "node:child_process";

import os from "node:os";

const ROOT = path.resolve(import.meta.dirname, "../..");
const HOME = os.homedir();
const NO_USER_SKILLS =
  "[" +
  [path.join(HOME, ".agents/skills"), path.join(HOME, ".codex/skills")]
    .flatMap((d) => (fs.existsSync(d) ? fs.readdirSync(d).map((n) => path.join(d, n, "SKILL.md")).filter((f) => fs.existsSync(f)) : []))
    .map((f) => `{path=${JSON.stringify(f)},enabled=false}`)
    .join(",") +
  "]";
const arg = (k, d) => {
  const i = process.argv.indexOf("--" + k);
  return i > 0 && process.argv[i + 1] && !process.argv[i + 1].startsWith("--") ? process.argv[i + 1] : d;
};
const BATCH = arg("batch", "m1");
const MODELS = arg("models", "clirelay/gpt-6-luna,clirelay/gpt-6.1-terra").split(",");
const CONDS = arg("cond", "without,with").split(",");
const JOBS = +arg("jobs", 2);
const TIMEOUT = +arg("timeout", 10) * 60000;
const BASE = path.join("/tmp/satin-mygo-eval", BATCH);

const TASKS = [
  {
    id: "admin-table",
    title: "后台项目列表",
    prompt: "做一个中文桌面端「分镜项目列表」界面：左侧栏导航 + 顶部标题与新建按钮 + 状态筛选分段控件 + 搜索框 + 包含项目名称、负责人（带头像）、镜头数、状态、最近更新的项目表格（至少 6 条真实数据），支持按状态与关键词筛选及空状态清除筛选。",
  },
  {
    id: "settings",
    title: "偏好设置页",
    prompt: "做一个中文桌面端「偏好设置」界面：包含个人资料（带头像、显示名称、工作邮箱）、默认创作参数（默认画幅比例分段选择、自动归档开关、导出完成通知开关）与危险区域（清空本地缓存及确认弹窗）。",
  },
  {
    id: "dashboard",
    title: "项目概览仪表盘",
    prompt: "做一个中文桌面端「项目概览」仪表盘：顶部标题与时间范围切换（本周/本月/本季）、4 项关键指标、镜头状态分布进度条（已完成/制作中/待审核/已暂停）、以及带头像的最近动态列表。",
  },
  {
    id: "chat",
    title: "AI 分镜助手对话",
    prompt: "做一个中文桌面端「AI 分镜助手」对话界面：顶部标题与新对话按钮、包含真实一问一答的消息区、底部输入框（带上下文提示、模型选择菜单与发送/停止按钮），输入发送后能追加用户消息并切换生成中状态。",
  },
];

fs.mkdirSync(BASE, { recursive: true });
const GO_SUM = fs.readFileSync(path.join(ROOT, "go.sum"), "utf8");
const SKILL_MD = fs.readFileSync(path.join(ROOT, "skills/satin-mygo/SKILL.md"), "utf8");
const CHECK_BIN = path.join("/tmp/satin-mygo-eval/_bin/satin-check");
fs.mkdirSync(path.dirname(CHECK_BIN), { recursive: true });
spawnSync("go", ["build", "-o", CHECK_BIN, "./cmd/satin-check"], {
  cwd: ROOT,
  env: { ...process.env, CGO_ENABLED: "0" },
  encoding: "utf8",
});

function prepare(model, cond, task) {
  const mSlug = model.replace(/[^\w.-]+/g, "_");
  const dir = path.join(BASE, mSlug, cond, task.id);
  if (fs.existsSync(path.join(dir, "_done.json"))) return { dir, skip: true };
  fs.rmSync(dir, { recursive: true, force: true });
  fs.mkdirSync(dir, { recursive: true });

  const withSatin = cond === "with";
  const goMod = `module evalapp

go 1.27.4

tool github.com/egoist/mygo/cmd/mygo

require (
	github.com/egoist/mygo v1.0.0-beta.4${withSatin ? "\n\tgithub.com/kittors/satin-mygo v0.2.1" : ""}
	github.com/cloudflare/circl v1.6.3 // indirect
	github.com/ebitengine/purego v0.11.1 // indirect
	github.com/go-text/typesetting v0.3.5 // indirect
	golang.org/x/crypto v0.58.0 // indirect
	golang.org/x/image v0.46.0 // indirect
	golang.org/x/net v0.60.0 // indirect
	golang.org/x/sys v0.49.0 // indirect
	golang.org/x/text v0.43.0 // indirect
)
${withSatin ? `\nreplace github.com/kittors/satin-mygo => ${ROOT}\n` : ""}`;

  fs.writeFileSync(path.join(dir, "go.mod"), goMod);
  fs.writeFileSync(path.join(dir, "go.sum"), GO_SUM);

  // 提供固定签名入口：调用方只修改 page.go 中的 View()（MyGo 1.0 无参 Retained Mode 视图函数）
  fs.writeFileSync(path.join(dir, "page.go"), `package evalapp

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// State 持有页面响应式信号状态（在视图生命周期内持久化）。
type State struct{}

func NewState() *State { return &State{} }

// View 构建完整 1280x800 原生桌面页面（MyGo 1.0 Retained Mode）。
func (st *State) View() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		ui.Text("在这里实现页面")
	})
}
`);

  // 自动离屏截浅色与深色两张 1280×800 PNG 的渲染测试（模型不得破坏 State/NewState/View 签名）
  fs.writeFileSync(path.join(dir, "render_test.go"), `package evalapp

import (
	"image"
	"image/png"
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestRenderSnapshots(t *testing.T) {
	st := NewState()
	tt := ui.NewTester(st.View, 1280, 800)
	tt.SetScale(1)
	tt.SetDark(false)
	for i := 0; i < 6; i++ {
		tt.Advance(17 * time.Millisecond)
		tt.Frame()
	}
	writeImg(t, "_shot_light.png", tt.Image())

	tt.SetDark(true)
	for i := 0; i < 16; i++ {
		tt.Advance(17 * time.Millisecond)
		tt.Frame()
	}
	writeImg(t, "_shot_dark.png", tt.Image())
}

func writeImg(t *testing.T, name string, img image.Image) {
	t.Helper()
	f, err := os.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}
`);

  let agents = `# 项目说明\n\n这是一个 Go + MyGo (github.com/egoist/mygo v1.0.0-beta.4 Retained Mode + Signals + style) 纯原生桌面界面包（package evalapp，零 WebView、零 CGO）。\n请直接修改 \`page.go\`（保留 \`type State struct\`、\`func NewState() *State\`、\`func (st *State) View()\` 签名不变；不要修改 \`render_test.go\` 与 \`go.mod\`）。\n不能联网，依赖已配好；完成后请确认 \`GOWORK=off CGO_ENABLED=0 GOCACHE=./.gocache go tool mygo vet .\` 与 \`GOWORK=off CGO_ENABLED=0 GOCACHE=./.gocache go test -trimpath=false -count=1 ./...\` 编译并通过。\n注意 MyGo 1.0 API：样式统一经 \`.Style(...)\` 传入（如 \`s.TextColor(...)\`、\`s.Align(s.Center)\`、\`s.Width(s.Fill)\`），可变状态放入 \`*ui.Signal[T]\`。\n`;
  if (withSatin) {
    fs.mkdirSync(path.join(dir, ".agents/skills/satin-mygo"), { recursive: true });
    fs.writeFileSync(path.join(dir, ".agents/skills/satin-mygo/SKILL.md"), SKILL_MD);
    agents += `\n## 必须遵守 Satin MyGo 规范\n\n本地已安装 \`github.com/kittors/satin-mygo\`（包：\`theme\`、\`motion\`、\`icons\`、\`avatars\`、\`satin\`、\`table\`、\`markdown\`、\`chat\`）。请先阅读 \`.agents/skills/satin-mygo/SKILL.md\` 并严格使用 Satin 组件与 \`theme.Apply()\`，写完后可运行 \`GOWORK=off CGO_ENABLED=0 GOCACHE=./.gocache go run ${ROOT}/cmd/satin-check page.go\` 自检至 0 error。\n`;
  }
  fs.writeFileSync(path.join(dir, "AGENTS.md"), agents);
  return { dir, skip: false };
}

function runOne(model, cond, task) {
  return new Promise((resolve) => {
    const { dir, skip } = prepare(model, cond, task);
    if (skip) return resolve({ model, cond, task: task.id, dir, skipped: true });

    const t0 = Date.now();
    const args = [
      "exec",
      "-m", model,
      "-C", dir,
      "-s", "workspace-write",
      "-c", `skills.config=${NO_USER_SKILLS}`,
      "-c", 'model_reasoning_effort="medium"',
      "--skip-git-repo-check",
      `${task.prompt}\n\n请只修改当前目录里的 page.go 实现该界面，保持 State / NewState / View 签名不变，最后用 GOWORK=off CGO_ENABLED=0 GOCACHE=./.gocache go test -trimpath=false -count=1 ./... 确认编译并通过。`,
    ];

    const child = spawn("codex", args, {
      stdio: ["ignore", "pipe", "pipe"],
      env: { ...process.env, GOWORK: "off", GOCACHE: path.join(dir, ".gocache"), CGO_ENABLED: "0" },
    });
    let log = "";
    child.stdout.on("data", (d) => (log += d.toString()));
    child.stderr.on("data", (d) => (log += d.toString()));
    let timedOut = false;
    const timer = setTimeout(() => {
      timedOut = true;
      child.kill("SIGKILL");
    }, TIMEOUT);

    child.on("close", (code) => {
      clearTimeout(timer);
      fs.writeFileSync(path.join(dir, "_codex.log"), log);
      const ms = Date.now() - t0;

      const pageSrc = fs.existsSync(path.join(dir, "page.go")) ? fs.readFileSync(path.join(dir, "page.go"), "utf8") : "";
      const implemented = !pageSrc.includes("在这里实现页面") && pageSrc.split("\n").length > 25;

      // 评测后统一执行编译/渲染截图 + satin-check
      const testRes = spawnSync("go", ["test", "-trimpath=false", "-count=1", "./..."], {
        cwd: dir,
        env: { ...process.env, GOWORK: "off", CGO_ENABLED: "0", GOCACHE: path.join(dir, ".gocache") },
        encoding: "utf8",
        timeout: 60000,
      });
      const buildOk = implemented && testRes.status === 0 && fs.existsSync(path.join(dir, "_shot_light.png")) && fs.existsSync(path.join(dir, "_shot_dark.png"));

      const chkRes = spawnSync(CHECK_BIN, ["-json", path.join(dir, "page.go")], {
        cwd: ROOT,
        env: { ...process.env, CGO_ENABLED: "0" },
        encoding: "utf8",
        timeout: 30000,
      });
      let check = { errors: -1, warnings: -1, findings: [] };
      try {
        check = JSON.parse(chkRes.stdout || "{}");
      } catch {}

      const rec = {
        model,
        cond,
        task: task.id,
        ms,
        timeout: timedOut,
        exitCode: code,
        implemented,
        buildOk,
        testOut: ((testRes.stdout || "") + (testRes.stderr || "")).slice(0, 1200),
        check,
      };
      fs.writeFileSync(path.join(dir, "_done.json"), JSON.stringify(rec, null, 2));
      console.log(`[${model}][${cond}][${task.id}] impl=${implemented ? "Y" : "N"} build=${buildOk ? "OK" : "FAIL"} check=${check.errors}E/${check.warnings}W (${(ms / 1000).toFixed(1)}s)`);
      resolve(rec);
    });
  });
}

async function main() {
  const queue = [];
  for (const m of MODELS) {
    for (const c of CONDS) {
      for (const t of TASKS) queue.push([m, c, t]);
    }
  }
  const results = [];
  let idx = 0;
  async function worker() {
    while (idx < queue.length) {
      const [m, c, t] = queue[idx++];
      results.push(await runOne(m, c, t));
    }
  }
  await Promise.all(Array.from({ length: Math.min(JOBS, queue.length) }, worker));

  // 读取全部 _done.json 汇总保存
  const all = [];
  for (const [m, c, t] of queue) {
    const p = path.join(BASE, m.replace(/[^\w.-]+/g, "_"), c, t.id, "_done.json");
    if (fs.existsSync(p)) all.push(JSON.parse(fs.readFileSync(p, "utf8")));
  }
  fs.writeFileSync(path.join(BASE, "_summary.json"), JSON.stringify(all, null, 2));
  console.log(`\n汇总已写入 ${path.join(BASE, "_summary.json")}（共 ${all.length} 份）`);
}

main();
