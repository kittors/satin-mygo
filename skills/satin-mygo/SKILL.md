---
name: satin-mygo
description: 使用 Satin MyGo 原生 UI 规范库开发零 WebView、零 CGO、无 AI 味的 Go 桌面原生界面。
---

# Satin MyGo 界面开发规范

本技能约束所有基于 `github.com/egoist/mygo` + `github.com/kittors/satin-mygo` 的 Go 原生桌面应用开发。目标：哪怕用低档模型，也能一次写出像成熟苹果桌面产品的界面。

## 1. 铁律（违反即检查器报错）

1. **首行必套令牌**：每个窗口根视图第一行调用 `tok := theme.Apply(c)`（或传 `theme.Config`）；**严禁在业务代码里写死 `ui.Hex` / `ui.RGB` / `ui.RGBA`**，全部从 `tok` 读取颜色，天然兼容浅色与深色两套主题。
2. **严禁文字头像**：**严禁调用 `ui.Avatar(c, ...)` 或画带首字母的圆圈**！有图传 `avatars.Options{Photo: bmp}`，无图一律用 `avatars.View(c, avatars.Options{Seed: 姓名, Size: 32})`（自动按 FNV-1a 分配 C 方向 12 张圆润头肩像，≤24px 自动简化，深色压暗不反色）。
3. **颜色只表达状态**：主按钮默认中性墨色（`satin.ButtonPrimary`）；严禁大面积品牌紫/荧光绿、严禁渐变背景（`LinearGradient`）、严禁彩色光晕投影、严禁装饰性 emoji（改用 `icons.*` 146 个单色线性图标）。
4. **生命周期红线**：严禁把 `*ui.Context`、`ui.Element` 或 `*Parts` 存入结构体或后台协程；跨帧身份用 `c.Key(...)` 与 `ui.Handle`；后台耗时任务通过 `Window.Update` 写回状态。
5. **动效克制顺滑**：仅过渡颜色/透明度/变换，优先使用 `motion.HoverColors()` / `motion.Popover()` / `motion.Dialog()` / `motion.Drawer(...)`；切忌对 `ui.ElementTransition` 漏写 `Colors: true` 导致位置误过渡。

## 2. 交稿前必过「AI 味七问」

1. **自说自话**：用户此刻需要这句话吗？删掉“这是对话的开始”“从下面挑一个开始”“服务端算了 12ms”“所有组件即时跟着变”。
2. **假**：把演示数据换成真实产品数据还对吗？文字头像、灰色占位方块、千篇一律复读回复一律替换。
3. **照搬**：桌面原生用桌面方式思考——AI 对话顶栏不写“在线”，横排 `Segmented`/`Tabs` 选中前后字重固定 500 不跳动，无全大写英文装饰眉题（如 `WORKSPACE / PROJECTS`）。
4. **堆信号**：不卡片套卡片、不给停止按钮加红底或外圈转圈（统一中性墨色交叉缩放）。
5. **语义错位**：“已暂停”用 `satin.ToneNeutral` 灰点而非红色；仅成功/警告/危险用对应语义色。
6. **只在理想条件下成立**：同时在 `1280×800` 与 `960×600` 下检验浅色 + 深色两套外观；表格必须提供空/加载/出错状态层；表头、按钮、徽标加 `.SingleLine()` 防乱换行；网格列数用 `satin.SmartCols` 防 3+1 孤儿。
7. **生硬**：悬停、按下、弹窗、抽屉、折叠均使用 `satin` 内置或 `motion.*` 过渡。

## 3. 精准 API 速查（严禁猜测不存在的字段名或方法）

导入路径前缀统一为 `github.com/kittors/satin-mygo/<包>`；MyGo 原生包为 `github.com/egoist/mygo/ui`（注意文字颜色是 `.TextColor(c)`、对齐是 `.AlignItems(ui.Center)`、图像适配是 `.Fit(ui.Cover)`）。

```go
// 1. 主题（视图首行必调）
tok := theme.Apply(c) // tok.Canvas / tok.Raised / tok.Overlay / tok.Sunken / tok.CardLine / tok.LineSubtle / tok.TextPrimary / tok.TextSecondary / tok.TextTertiary / tok.Accent / tok.SuccessText() / tok.DangerText() / tok.Space.PadPage / tok.Space.GapGroup / tok.Radii.LG

// 2. 头像与图标（严禁 ui.Avatar）
avatars.View(c, avatars.Options{Seed: "林知远", Size: 28})
icons.View(c, icons.Plus, 16, tok.TextPrimary) // 常用：Plus Search X Check Settings Folder Clapperboard LayoutDashboard MessageSquare Download Trash2 Lock Mail Sparkles

// 3. 排版与布局
satin.H1(c, "标题"); satin.H2(c, "标题"); satin.H3(c, "小标题")
satin.Body(c, "正文"); satin.Secondary(c, "说明"); satin.Caption(c, "辅助"); satin.Micro(c, "微字"); satin.Mono(c, "48")
satin.Divider(c)
satin.Grid(c, 4, 12, func() { ... })
satin.Card(c, satin.CardOptions{Title: "卡片标题", Subtitle: "", Padding: 16}, func() { ... })
satin.ScrollArea(c, func() { ... }).Fill()

// 4. 按钮、状态与进度
satin.Button(c, "新建项目", satin.ButtonOptions{Variant: satin.ButtonPrimary, Icon: icons.Plus, OnClick: func() {}})
// Variant: satin.ButtonPrimary / ButtonOutline / ButtonSoft / ButtonGhost / ButtonDanger / ButtonDangerSoft
satin.IconButton(c, icons.Settings, "设置", satin.IconButtonOptions{Size: satin.SizeSM, OnClick: func() {}})
satin.Badge(c, "已完成", satin.BadgeOptions{Tone: satin.ToneSuccess, Dot: true})
// Tone: satin.ToneNeutral / ToneAccent / ToneSuccess / ToneWarning / ToneDanger
satin.Dot(c, satin.ToneSuccess)
satin.Progress(c, 0.68, satin.ProgressOptions{Tone: satin.ToneSuccess, Height: 6, ShowValue: true})
satin.NumFlow(c, "kpi-1", 128, "%.0f", 22)

// 5. 表单、选择与导航
satin.Field(c, satin.FieldOptions{Label: "名称", Required: true, Error: ""}, func() { satin.Input(c, &s.name, satin.InputOptions{Placeholder: "输入名称", Clearable: true}) })
satin.SearchInput(c, &s.query, "搜索")
satin.Switch(c, &s.on, "自动归档")
satin.Checkbox(c, &s.agree, "同意")
satin.Segmented(c, &s.tab, "全部", "进行中", "已完成")
satin.Sidebar(c, 210, &s.nav, []satin.SidebarSectionDef{{Title: "工作空间", Items: []satin.SidebarItemDef{{ID: "p", Label: "项目", Icon: icons.Clapperboard}}}}, headerFn, footerFn)
satin.Confirm(c, &s.confirmOpen, satin.ConfirmOptions{Title: "确认清空", Message: "说明", ConfirmLabel: "清空", Danger: true, OnConfirm: func() {}})

// 6. 数据表格（import "github.com/kittors/satin-mygo/table"）
// 字段：table.Column[T]{ID, Title, Width, Numeric, Sortable, Less, Render: func(c *ui.Context, r T, i int)}
table.DataGrid(c, &s.grid, cols, rows, table.Options[Row]{Key: func(r Row) string { return r.ID }, Selectable: true, Height: 420, OnClear: func() {}})

// 7. AI 对话（import "github.com/kittors/satin-mygo/chat"）
// 字段：chat.State{ModelID: "fine"}, chat.Message{ID, Role: chat.RoleUser/RoleAssistant, Content, Thinking, Streaming}
chat.View(c, &s.chatSt, s.msgs, chat.Options{Title: "分镜助手", ContextLabel: "候车厅", Models: []chat.ModelOption{{ID: "fine", Label: "精细模型", Short: "精细"}}, OnNewChat: func() {}, OnSend: func(text string, atts []chat.Attachment) {}, OnStop: func() {}})
```

## 4. 必跑自检命令

```sh
CGO_ENABLED=0 go run github.com/kittors/satin-mygo/cmd/satin-check .
CGO_ENABLED=0 go tool mygo vet ./...
SATIN_SNAPSHOT=/tmp/snap CGO_ENABLED=0 go test -p 1 ./...
```
