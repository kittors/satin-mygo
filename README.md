# Satin MyGo

Satin 设计规范库的 **Go 原生桌面渲染实现**（基于 [MyGo](https://github.com/egoist/mygo) `v1.0.0-beta.4` Retained Mode + Signals + `style`，**零 WebView、零 CGO**，原生 Metal / Direct3D 11 / OpenGL GPU 渲染）。

## 特性

- **与 Web 端单一真相源**：令牌（30 组主题/密度/圆角）、8 条动效曲线、146 个单色线性图标、12 张 C 方向预设头像均由 `cmd/satin-gen` 从 `../Satin/spec` 单源生成。
- **完整组件分层**：
  - 核心层：`theme`、`motion`、`icons`（按需零冗余）、`avatars`（禁文字头像）、`satin`（布局/排版/基础/表单/选择/导航/反馈/浮层/CmdK）
  - 重组件子包：`table`（简单表 + 10 万行虚拟数据表格 + 虚拟列表）、`markdown`（静态 + 流式防 XSS）、`chat`（全高 AI 对话）、`lightbox`（无闪白看图）、`media`（音视频与图片）、`flow`（原生流程图画布）
- **配套工具链**：`cmd/satin-gallery` 原生总览、`cmd/satin-check` AI 味七根源 Go AST 检查器、`cmd/satin-mygo` 脚手架 CLI、`skills/satin-mygo/SKILL.md` 给 AI 的技能规范。

## 安装

```sh
go get github.com/kittors/satin-mygo@latest
```

## 快速开始

```sh
GOWORK=off CGO_ENABLED=0 go run ./cmd/satin-gallery               # 打开原生组件与 8 份配方总览
GOWORK=off CGO_ENABLED=0 go tool mygo vet .                       # MyGo 1.0 响应式与生命周期静态校验
GOWORK=off CGO_ENABLED=0 go test -trimpath=false -count=1 ./...   # 运行全量离屏单测与交互校验
GOWORK=off CGO_ENABLED=0 go run ./cmd/satin-check ./recipes       # AI 味七根源与 Satin 规范 AST 检查
```

## 开源许可

MIT License，详见 [LICENSE](LICENSE)。
