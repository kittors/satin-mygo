---
name: satin-mygo
description: 使用 Satin MyGo 原生 UI 规范库开发零 WebView、零 CGO、逐像素对齐 Satin 视觉与去 AI 味规范的 Go 桌面原生界面（MyGo 1.0 Retained Mode + Signals + style）。
---

# Satin MyGo 界面开发规范

本技能约束所有基于 `github.com/egoist/mygo`（v1.0+ Retained Mode + Signals + `style`）+ `github.com/kittors/satin-mygo` 的 Go 原生桌面应用开发。目标：哪怕用低档模型，也能一次写出像成熟苹果桌面产品的界面，且与 Satin Web 视觉规范逐像素统一。

## 1. 硬性铁律（`satin-check` 静态阻断）

1. **首行必套令牌**：每个窗口根视图第一行调用 `theme.Apply()`（静态/跟随系统）或 `theme.Bind(func() theme.Config { ... })`（响应式跟随信号切换浅深/密度/圆角）；**严禁在业务代码里写死 `s.Hex` / `s.RGB` / `s.RGBA`（或 `ui.Hex` / `ui.RGB` / `ui.RGBA`）**，全部通过 `theme.Style(func(tok *theme.Tokens) s.Attr { ... })` 或 `theme.Of()` 读取令牌，天然兼容浅色与深色两套主题。
2. **禁止裸调 MyGo 预制外观控件**：严禁裸用 `ui.Button`、`ui.PrimaryButton`、`ui.Checkbox`、`ui.Switch`、`ui.Radio`、`ui.TextInput`、`ui.Select`、`ui.Segmented`、`ui.Tabs`、`ui.Card`、`ui.Dialog`、`ui.AlertDialog`、`ui.Table` 绕过 Satin 组件！全部使用 `satin.*` 与 `table.*`。
3. **严禁文字头像**：**严禁调用 `ui.Avatar(...)` 或手画带首字母的圆圈**！有图传 `avatars.Options{Photo: bmp}`，无图一律用 `avatars.View(avatars.Options{Seed: 姓名, Size: 24~44})`（C 方向 12 张圆润头肩像，≤24px 自动简化，深色压暗不反色）。
4. **颜色只表达状态，严禁花哨彩块**：
   - 主按钮默认中性墨色（`satin.ButtonPrimary`），一屏最多一个；
   - 状态徽标（`satin.Badge("已完成", satin.BadgeOptions{Tone: satin.ToneSuccess, Dot: true})`）默认采用 **中性淡灰底 + 6px 语义彩点**，绝不画满屏刺眼大绿块/大黄块/大红块；
   - 严禁渐变背景（`ui.GradientFill` / `ui.BorderGradient`）、彩色投影、装饰性 emoji（全部改用 `icons.*` 单色线性图标）。
5. **统一视觉语言与字阶（逐像素对齐 Web 规范）**：
   - **字阶**：`Display=28`、`H1=22`（页主标题）、`H2=17`（分区标题）、`H3=15`（卡片标题）、`Body=14`、`Small=13`（控件/表单/表格/侧栏）、`Caption=12`、`Micro=11`；严禁写死超过 28 的粗笨大字号。
   - **圆角统一**：按钮（32px 高）、输入框（32px 高）、搜索框、下拉选择、日期/颜色选择、数字步进器（36px 高）、分段控件（32px 高）、分页页码（32×32）全部默认跟随 `tok.Radii.Button`（胶囊默认），天然浑然一体。
   - **独立文字操作无下划线**：顶栏导航（功能/模板）、卡片右上角「全部项目」、登录页「忘记密码」、页头返回链接全部用 `satin.TextButton`（无下划线，悬停出浅灰底）；`satin.Link` 仅用于句子行内。
6. **窄栏与对话必须水平居中**：凡使用 `s.MaxWidth(640~1120)` 的单栏页面（设置、表单、确认订单、向导、AI 对话），外层容器必须设置 `ui.Column().Style(s.Width(s.Fill), s.Align(s.Center))`，绝不允许内容贴死在窗口左侧！
7. **页面结构成熟范式**：
   - **仪表盘**：顶部 3–4 项关键指标使用 `satin.StatGroup(items)` 合在一张大白卡内自然分列（纯文字绿涨/红跌/灰平，**不碎成多张小卡、不套花胶囊**）；下方采用 **2:1 非对称两栏**（左宽 `s.Grow(1)` 状态分布 + 4px 细进度条、右窄 `s.Width(320~340)` 最近动态）。
   - **后台列表页**：`satin.Sidebar`（220px，柔灰选中底）+ 主区页头（左 `H1` + 副标题，右次要 Outline + 主 Primary）+ 工具条（左 240px 胶囊 `SearchInput` 紧邻胶囊 `Segmented`）+ 常规列表用 `table.SimpleTable`（0 竖线、1px 行横线、自适应高、含空状态清除筛选）+ 右下角正圆 `satin.Pagination`；十万级数据用 `table.DataGrid`。
   - **分步向导**：编号圆圈步骤条 `satin.Steps(step, ...)` 放在表单卡片上方居中，全宽分段用 `satin.SegmentedFull`。
8. **MyGo 1.0 响应式与生命周期红线**：
   - 视图函数签名为 `func()`（零 `*ui.Context` 参数），视图只构建一次，可变 UI 状态一律存入 `*ui.Signal[T]` / `*ui.Memo[T]` / `*ui.Set[T]`；
   - 条件分支用 `ui.Show` / `ui.Dynamic`，列表渲染用 `ui.ForEach` / `table.VList`；
   - 在事件回调中读信号用 `.Peek()`，视图构建期间绝不写信号，也不在追踪作用域外 `.Get()`（测试可用 `uitest.AssertClean(t, tt)` 自动门禁）。

## 2. 审美标尺：什么是好看，什么是不好看

高级感 = **高纯度微阶差 + 极低视觉噪音 + 统一材质语言 + 内容即绝对主角**。做任何桌面界面先过以下对照表：

| 维度 | 什么是好看（高级、耐看、成熟产品） | 什么是不好看（廉价、混乱、AI 味） |
| :--- | :--- | :--- |
| **表面色阶** | 浅色纯白画布 `#ffffff` + 2~4% 珍珠白侧栏 `#f7f7f9` + 洁净雾白次级表面 `#f0f0f4`；深色温润丝绒石墨 4 阶（`#121215` → `#26262c`） | 浅色大面积拿 `#e8e8ed` 脏水泥灰铺内容卡片或厚重冷灰侧栏；深色用 `#000` 纯死黑配刺眼亮框 |
| **侧栏与计数** | 顶区精简为核心全景入口，黄金面积留给树形文件夹；选中项是微浮岛；计数用零底色零描边的三级灰等宽数字（`s.FontFeatures("tnum")`） | 顶区堆 6~8 个重复类型分类挤爆侧栏；每行末尾挂一颗圆角灰底数字胶囊墙 |
| **顶栏与工具** | 「视图名 + 计数 + 搜索」合成一枚清透上下文胶囊；右侧无框纯图标微工具，布局/尺寸/间距/文件夹形态/排序收归 `satin.Popover` 视图浮层 | 大标题、独立搜索框、排序下拉、布局分段和带框按钮碎散摊满一整行 |
| **文件夹质感** | 高明度低饱和 Oklab 粉彩渐变（陶瓷白/珊瑚粉/薰衣草紫/冰川蓝/鼠尾草绿）、零硬黑边、折耳无缝一体、夹层真实缩略图探头、左下丝印同色计数、支持大卡/紧凑/隐藏三态 | 发泥灰壳配硬黑描边和接缝横线、角落贴描边圆泡数字、空文件夹造假纸片 |
| **画廊卡片** | 图片/代码/文档/文件共享同一圆角（如 `12px`）、统一雪白/石墨纸面与低饱和语义色板，默认密度紧凑饱满 | 文本暗灰砖、文件粗框大绿块、圆角五花八门、列宽松垮像多套半成品拼凑 |
| **无边框克制** | 自解释图标入口用无框 ghost 按钮；靠留白与明度微差分区，删掉多余 1px 分隔线与图标小方盒 | 列表每行塞浅灰小方盒装饰图标；顶栏图标强加描边胶囊 |

## 3. 交稿前必过「AI 味七问」

1. **自说自话**：删掉“这是对话的开始”“从下面挑一个开始”“服务端算了 12ms”“所有组件即时跟着变”。
2. **假**：真实中文业务数据，绝无文字头像、绝无灰色占位方块、绝无模板占位字。
3. **照搬**：AI 对话顶栏不写“在线”和调试条数；横排 `Segmented`/`Tabs` 字重恒定 500 不跳动；无全大写英文装饰眉题（如 `WORKSPACE / PROJECTS`）；表格绝无表头竖线 `|`。
4. **堆信号**：不卡片套卡片、指标不碎成小卡加花胶囊、停止按钮不用红底或外圈转圈（中性墨色 32px 正圆交叉缩放）。
5. **语义错位**：“已暂停/生成中”用 `satin.ToneNeutral` 灰点而非红色；仅成功/警告/危险用对应语义色。
6. **只在理想条件下成立**：同时在 `1280×800` 与 `960×600` 下检验浅色 + 深色两套外观；表格提供空/加载/出错状态层；表头、按钮、徽标加 `s.SingleLine(true)` 防折行；网格用 `satin.SmartCols` 防 3+1 孤儿。
7. **生硬**：悬停、按下、弹窗、抽屉、折叠均使用 `satin` 内置或 `motion.*` 1.0 样式属性预设（如 `motion.HoverColors()`、`motion.Dialog()`）。

## 4. 精准 API 速查（MyGo 1.0，严禁猜测不存在的字段名或方法）

导入路径前缀统一为 `github.com/kittors/satin-mygo/<包>`；MyGo 原生包为 `github.com/egoist/mygo/ui` 与 `s "github.com/egoist/mygo/style"`（样式统一经 `.Style(...)` 传入，如 `s.Width(s.Fill)`、`s.Height(s.Fill)`、`s.TextColor(...)`、`s.Align(s.Center)`、`s.SingleLine(true)`）。

```go
// 1. 主题（视图首行必调）
theme.Apply()                         // 默认跟随系统浅/深主题
theme.Bind(func() theme.Config { … }) // 动态跟随信号切换浅深/密度/圆角
// 动态样式绑定（自动随浅深/密度/圆角刷新）：
ui.Box().Style(theme.Style(func(tok *theme.Tokens) s.Attr {
    return s.Of(s.Background(tok.Canvas), s.Radius(tok.Radii.LG))
}))

// 2. 头像与图标（严禁 ui.Avatar）
avatars.View(avatars.Options{Seed: "林知远", Size: 28})
icons.View(icons.Plus, 16) // 不传 color 自动继承父级 s.TextColor；也可显式传色值

// 3. 排版、布局与指标（文本支持 string 或 *ui.Signal[string] / func() string）
satin.Display("大标28"); satin.H1("页标22"); satin.H2("区标17"); satin.H3("卡标15")
satin.Body("正文14"); satin.Secondary("次文13"); satin.Caption("辅字12"); satin.Micro("微字11"); satin.Mono("48")
satin.TextButton("全部项目", satin.TextButtonOptions{Quiet: false, OnClick: func() {}}) // 独立纯文字操作，无下划线
satin.Link("查看详情", func() {}) // 仅句子行内链接
satin.Divider()
satin.Grid(2, 16, func() { ... })
satin.Card(satin.CardOptions{Title: "卡片标题", Subtitle: "", Padding: 20, Action: func() {}}, func() { ... })
satin.StatGroup([]satin.StatItem{{Label: "生成的镜头", Value: "1,284", Delta: "比上周 +12%", Tone: satin.ToneSuccess}})
satin.ScrollArea(func() { ... }).Style(s.Width(s.Fill), s.Height(s.Fill))

// 4. 按钮、状态与进度
satin.Button("新建项目", satin.ButtonOptions{Variant: satin.ButtonPrimary, Icon: icons.Plus, OnClick: func() {}})
// Variant: ButtonPrimary / ButtonOutline / ButtonSoft / ButtonGhost / ButtonDanger / ButtonDangerSoft
satin.IconButton(icons.Settings, "设置", satin.IconButtonOptions{Size: satin.SizeSM, Round: false, OnClick: func() {}})
satin.Badge("已完成", satin.BadgeOptions{Tone: satin.ToneSuccess, Dot: true}) // 中性淡灰底 + 6px 语义彩点
satin.Progress(0.68, satin.ProgressOptions{Tone: satin.ToneSuccess, Height: 4}) // 支持 float64 或 *ui.Signal[float64]
satin.NumFlow("kpi-1", countSig, "%.0f", 22)

// 5. 表单、选择与导航（均绑定 *ui.Signal[T]）
satin.Field(satin.FieldOptions{Label: "名称", Required: true, Hint: "", ErrorSignal: errSig}, func() {
    satin.Input(nameSig, satin.InputOptions{Placeholder: "输入名称", Clearable: true})
})
satin.SearchInput(querySig, "搜索项目或负责人")
satin.NumberInput(qtySig, satin.NumberOptions{Min: 1, Max: 20, Unit: "件"})
satin.Switch(onSig, "自动归档")
satin.Checkbox(agreeSig, "保持登录")
satin.Radio(paySig, "wechat", "微信支付")
satin.Segmented(tabSig, "全部", "进行中", "已完成")          // 紧贴内容胶囊分段
satin.SegmentedFull(kindSig, "小说改编", "原创剧本", "空白项目") // 撑满父宽等分胶囊分段
satin.Steps(stepSig, "基本信息", "导入原文", "生成设置")
satin.Pagination(pageSig, 7)
satin.Sidebar(220, navSig, []satin.SidebarSectionDef{{Items: []satin.SidebarItemDef{{ID: "p", Label: "全部项目", Icon: icons.LayoutGrid, Badge: "6"}}}}, headerFn, footerFn)
satin.Confirm(confirmOpenSig, satin.ConfirmOptions{Title: "确认清空", Message: "说明", ConfirmLabel: "清空", Danger: true, OnConfirm: func() {}})

// 6. 表格（import "github.com/kittors/satin-mygo/table"）
// 常规分页/列表用 table.SimpleTable（自适应高、0 竖线、1px 行横线）；十万级虚拟滚动用 table.DataGrid
grid := table.NewState()
table.SimpleTable(cols, rowsMemo, table.Options[Row]{Key: func(r Row) string { return r.ID }, Selectable: false, OnClear: func() {}}, grid)
table.DataGrid(grid, cols, rowsMemo, table.Options[Row]{Key: func(r Row) string { return r.ID }, Selectable: true, Height: 420, OnClear: func() {}})

// 7. AI 对话（import "github.com/kittors/satin-mygo/chat"）
chatSt := chat.NewState()
chat.View(chatSt, msgsSig, chat.Options{Title: "分镜助手", ContextLabel: "候车厅", Models: []chat.ModelOption{{ID: "fine", Label: "精细模型", Short: "精细"}}, OnSessions: func() {}, OnNewChat: func() {}, OnSend: func(text string, atts []chat.Attachment) {}, OnStop: func() {}})
```

## 5. 必跑自检命令

```sh
GOWORK=off CGO_ENABLED=0 go run github.com/kittors/satin-mygo/cmd/satin-check .
GOWORK=off CGO_ENABLED=0 go tool mygo vet .
GOWORK=off SATIN_SNAPSHOT=/tmp/snap CGO_ENABLED=0 go test -count=1 ./...
```
