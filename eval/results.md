# Satin MyGo 原生 AI 对比评测结果（批次 `m2`）

> 评测时间：2026-11-22 21:49 – 22:09（北京时间）  
> 测试方法：使用 `codex exec`（`reasoning_effort="medium"`，临时禁用本机全局技能 `skills.config` 排除干扰，低并发 `--jobs 2`），对比两个低档模型（`clirelay/gpt-6-luna`、`clirelay/gpt-6.1-terra`）在 **没有 Satin（`without`，裸 MyGo `v0.10.0`）** 与 **安装 Satin MyGo 组件库 + `skills/satin-mygo/SKILL.md`（`with`）** 两种条件下，从零完成 4 个典型中文桌面页面的质量差异。  
> 全部 16 份均经过真实改动检查（`impl=Y`）、`CGO_ENABLED=0 go test` 离屏 1280×800 浅/深双色渲染（`build=OK`）、`cmd/satin-check` AST 静态扫描，并生成 8 张 2×2 对比拼图逐张人工按「AI 味七个根源（0–14 分）」与「总体成熟度（1–5 分）」审阅打分。

## 1. 总览对比

| 模型 | 条件 | 真实实现与编译 | 平均耗时 | `satin-check` 均 Error | `satin-check` 均 Warn | 七根源人工均分（满分 14） | 总体观感均分（满分 5） |
|---|---|---:|---:|---:|---:|---:|---:|
| `clirelay/gpt-6-luna` | `without`（裸 MyGo） | 4 / 4 | 186.1s | 25.0 | 13.3 | **2.5** | **1.5** |
| `clirelay/gpt-6-luna` | `with`（Satin MyGo + 技能） | 4 / 4 | 155.8s | **0.0** | **1.3** | **13.5** | **4.7** |
| `clirelay/gpt-6.1-terra` | `without`（裸 MyGo） | 4 / 4 | 140.1s | 28.8 | 8.3 | **3.0** | **2.0** |
| `clirelay/gpt-6.1-terra` | `with`（Satin MyGo + 技能） | 4 / 4 | 116.5s | **0.0** | **0.0** | **13.3** | **4.5** |

**核心结论**：
- **静态规范错误清零**：两个低档模型接入 Satin MyGo 与升级版 `SKILL.md` 后，`satin-check` 错误数从平均 **25.0–28.8 条直接归 0**（8/8 份全部 `0 error`，其中 `gpt-6.1-terra` 全部 `0 error / 0 warn`），且平均生成耗时缩短约 **16%–17%**。
- **视觉与深浅模式断崖式提升**：裸 MyGo（`without`）下两个模型均高频触发 AI 味七大病灶——紫蓝渐变/装饰主色、全大写英文装饰眉题（`STORYBOARD STUDIO` / `CREATIVE STUDIO`）、文字首字母圆圈头像、碎片指标卡+花色小图标、AI 对话绿点「在线」与免责废话，且 **8/8 份深色模式均出现大面积写死纯白背景或文字白底隐身崩坏**；接入 Satin MyGo（`with`）后，七根源均分由 **2.5–3.0 跃升至 13.3–13.5**，总体观感由 **1.5–2.0 跃升至 4.5–4.7**，8/8 份浅色与深色双模式均完整一致。

## 2. 逐份实测与人工看图记录（16 份）

> 拼图文件存放于 `/tmp/satin-mygo-eval/m2/_sheets/`，并已同步至 [Satin/.parity/review/mygo/eval-m2/](file:///Users/kittors/Developer/opensource/Satin/.parity/review/mygo/eval-m2/)（每张 2×2：上排 `without` 左浅右深，下排 `with` 左浅右深）。

| 模型 | 任务 | 条件 | 编译 | 耗时 | 静态 E/W | 七根源（/14） | 总体（/5） | 亲眼审图具体发现 |
|---|---|---|---|---:|---:|---:|---:|---|
| `gpt-6-luna` | `admin-table` | `without` | OK | 149.1s | 32E / 20W | 2 | 1.5 | 蓝紫主按钮、7 处英文装饰眉题、文字圆头像、高饱和彩块状态、深色整页死白仅搜索框变黑 |
| `gpt-6-luna` | `admin-table` | `with` | OK | 105.6s | 0E / 2W | 13 | 4.5 | 完整侧栏+胶囊筛选+无竖线横线表+C 方向头像+中性底彩点徽标，浅深双色完好（2 处 9px 间距告警） |
| `gpt-6-luna` | `settings` | `without` | OK | 240.9s | 21E / 16W | 2 | 1.0 | 右侧内容栏严重挤压崩溃（文字竖排成单字列）、文字头像、英文眉题、深色异常 |
| `gpt-6-luna` | `settings` | `with` | OK | 206.6s | 0E / 0W | 14 | 4.8 | 居中三段卡片、C 方向预设头像、胶囊输入与分段、36×20 开关、柔和危险按钮，浅深极佳 |
| `gpt-6-luna` | `dashboard` | `without` | OK | 162.5s | 31E / 9W | 3 | 2.0 | 4 碎片指标卡各挂彩底小图标、文字圆头像、深色全白崩溃 |
| `gpt-6-luna` | `dashboard` | `with` | OK | 184.6s | 0E / 3W | 13 | 4.6 | 严格落地单卡 4 列 `StatGroup`（纯字涨跌色）+ 2:1 下栏 + 4px 进度条 + 预设头像，浅深完好（3 处非 4 倍数间距） |
| `gpt-6-luna` | `chat` | `without` | OK | 191.7s | 16E / 8W | 3 | 1.5 | 紫星图标、「在线对话」绿点、蓝色方角发送键、底部免责废话、深色模式正文隐身白底白字 |
| `gpt-6-luna` | `chat` | `with` | OK | 126.4s | 0E / 0W | 14 | 4.8 | 极简顶栏无绿点无废话、760px 居中消息流与 24px 大圆角输入框、32px 正圆发送键，浅深双色满分 |
| `gpt-6.1-terra` | `admin-table` | `without` | OK | 153.8s | 35E / 10W | 3 | 2.0 | 蓝紫主按钮、英文眉题、文字圆头像、深色全白仅搜索框变黑 |
| `gpt-6.1-terra` | `admin-table` | `with` | OK | 131.9s | 0E / 0W | 13 | 4.5 | 无竖线行横线表+预设头像+中性彩点徽标+浅深双色完好（侧栏仅 1 项略简） |
| `gpt-6.1-terra` | `settings` | `without` | OK | 121.9s | 27E / 12W | 3 | 2.0 | 紫星标志、文字圆头像「创」、蓝开关、深色全白仅输入框变黑 |
| `gpt-6.1-terra` | `settings` | `with` | OK | 134.0s | 0E / 0W | 12 | 4.0 | 组件规范、浅深双色与层级俱佳，但外层容器漏设 `AlignItems(ui.Center)` 导致三张卡片偏左 |
| `gpt-6.1-terra` | `dashboard` | `without` | OK | 140.2s | 29E / 5W | 3 | 2.0 | 4 碎片卡+花色装饰块、紫色进度条、文字圆头像、深色全白崩溃 |
| `gpt-6.1-terra` | `dashboard` | `with` | OK | 129.1s | 0E / 0W | 14 | 4.8 | 通栏单卡 4 列 `StatGroup` + 2:1 下栏 + 4px 进度条 + 预设头像，浅深双色几乎达到参考配方水准 |
| `gpt-6.1-terra` | `chat` | `without` | OK | 144.5s | 24E / 6W | 3 | 1.8 | 紫星头像、文字头像「我」、免责废话、深色全白崩溃 |
| `gpt-6.1-terra` | `chat` | `with` | OK | 70.9s | 0E / 0W | 14 | 4.8 | 70 秒生成，居中消息流 + 24px 大圆角输入框 + 浅深双色完好无瑕 |

## 3. 评测暴露的可继续收紧点（技能型反哺）

1. **`terra/with/settings` 窄栏卡片漏居中**：模型用了 `.MaxWidth(...)` 但忘记在外层列加 `.AlignItems(ui.Center)` → 已同步在 `cmd/satin-check` 新增 `narrow-layout-center` 静态提醒（文件出现 `.MaxWidth(...)` 且未搭配居中对齐时告警）。
2. **`luna/with` 出现 5 处非 4 倍数间距（7 / 9 / 15 / 17）**：均被 `satin-check` 的 `spacing-grid` 精准捕获为 warn；模型自检仅消除 error 未清理 warn。
3. **表格底部留白（用户刚反馈）**：`admin-table` 两组实现中表格下方均留有未占满视口高度的空白；待用户确认「表格占满剩余空间」的底部分页落位方案后，将同步固化进 `table` 组件、`recipes` 与 `SKILL.md`。
