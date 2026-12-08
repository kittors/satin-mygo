# Satin MyGo 架构与设计决策

> 记录本仓库（基于 MyGo `v1.0.0-beta.4` Retained Mode + Signals + `style` 原生 GPU 绘制、零 WebView、零 CGO）的架构决策与与 Web 端差异边界。

1. **单一真相源（`cmd/satin-gen`）**：全部 30 组 DTCG 令牌、8 条动效曲线、6 档时长、146 个单色线性图标与 12 张 C 方向圆润预设头像全部从 `../Satin/spec/` 与 `../Satin/packages/satin-ui/src/` 自动生成，不手写第二份数值。
2. **真·按需裁剪图标（解决 Web 端问题 12）**：`icons/` 中 146 个图标全部以独立 `const Def` 导出，Go 链接器自动裁剪未引用图标；需要按字符串名动态查表时单独导入 `icons/registry`。
3. **无外观 Base + Satin 令牌**：核心交互组件全部构建在 MyGo `ui.*Base`（`ButtonBase`、`CheckboxBase`、`SwitchBase`、`RadioBase`、`SegmentedBase`、`SliderBase`、`SelectBase`、`TabsBase`、`TextInputBase`、`TextAreaBase`、`DialogBase`、`PopoverBase`、`MenuBase`、`TooltipBase`、`CollapsibleBase`）之上，既保留完整原生键盘、焦点环、中文 IME、无障碍角色与滚轮行为，又 100% 还原 Satin 视觉与微动效。
4. **局部主题与无全局单例**：`theme.Apply(cfg...)` 与 `theme.Bind(func() Config)` 通过 `ui.Current()` 绑定至当前窗口（`ModeSystem` 同时注册 `c.SetThemes(light, dark)` 自动跟随系统外观），`theme.With(cfg, fn)` 基于 `ui.Themed` 支持局部子树主题覆盖，不依赖全局可变单例。
5. **重组件独立子包**：`table`、`markdown`、`chat`、`lightbox`、`media`、`flow` 各自独立成包，遵守 MyGo“按需付费（Apps pay only for what they use）”原则，极简应用二进制不背负重组件体积。
6. **去 AI 味七个根源内建于 API 与 AST 检查器**：
   - `avatars.Options` 不接受文字头像参数，无照片时强制走 C 方向 12 张预设头像（FNV-1a 哈希与 Web 端逐字一致）；
   - 横排 `Segmented` 与 `Tabs` 选中前后字重固定 500，绝不跳动；
   - `chat` 顶栏默认无「在线」和调试条数，发送 ↔ 停止按钮采用中性墨色交叉淡入缩放；
   - `media.AudioPlayer` 音量滑块向左展开（对齐 Web #29），不推走静音按钮；
   - `cmd/satin-check` 静态拦截硬编码颜色、文字头像、渐变、装饰 emoji、英文装饰眉题与自说自话废话。
7. **桌面端边界**：MyGo 原生专注桌面（macOS / Windows / Linux），验收覆盖 `1280×800` 与最小窗口 `960×600` 的浅深双色及 `17ms` 逐帧联系表；移动端原生由下一阶段 NSGo（UIKit / Android Views）承接。
8. **严守 `mygo vet` 生命周期规则**：`theme` 不在任何结构体字段中保存 `*ui.Context`，使用有界指针表（64 槽）将 `*ui.Theme` 映射到 `*theme.Tokens`，并在局部作用域用构建期栈 `scopedStack` 隔离 `theme.With`；显式切换深浅模式时当帧调用 `c.DisableAnimations()`，消除按钮背景与文字的 120ms 同色滞留闪烁。
9. **小字语义色 WCAG AA 对比度修正（对齐 Web #39）**：完整保留 DTCG 原始色值 `tok.Success`（`#248a3d`）和 `tok.Danger`（`#e5484d`）用于色块与高亮，同时在 `theme.Tokens` 提供 `SuccessText()`（浅色 `#1b7a34`）与 `DangerText()`（浅色 `#b42318`），确保徽标、状态小字和错误提示在白底达到 ≥ 4.5:1 对比度。
10. **矢量路径与全暗幕布**：`flow` 贝塞尔连线改用 `ui.Path` + `CubeTo` + `pt.StrokePath` 矢量抗锯齿绘制，避免逐点画圆锯齿；`lightbox` 幕布使用 `0.94` 深黑透明度，防止底层正文文字透出。
