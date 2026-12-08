# Satin MyGo（原生桌面 UI 规范库）

基于 [MyGo](https://github.com/egoist/mygo)（`ui` 原生自绘，**零 WebView、零 CGO**）的 Satin 桌面端 UI 规范与组件库。
设计规范与令牌单一真相源位于 `../Satin/spec/`。

## 常用命令

```sh
# 1. 从 ../Satin/spec 同步生成令牌、动效曲线、146 图标与 12 张预设头像
CGO_ENABLED=0 go run ./cmd/satin-gen

# 2. 编译、静态检查与全量测试
GOWORK=off CGO_ENABLED=0 go build ./... && GOWORK=off CGO_ENABLED=0 go vet ./...
GOWORK=off CGO_ENABLED=0 go tool mygo vet .
GOWORK=off CGO_ENABLED=0 go test -trimpath=false -count=1 ./...

# 3. 保存离屏 1×/2× 截图与 17ms 逐帧联系表
GOWORK=off SATIN_SNAPSHOT=/tmp/satin-mygo-snap CGO_ENABLED=0 go test -trimpath=false -count=1 ./...

# 4. 运行原生组件总览
CGO_ENABLED=0 go run ./cmd/satin-gallery

# 5. 三平台交叉编译检查
GOOS=darwin  CGO_ENABLED=0 go build ./...
GOOS=linux   CGO_ENABLED=0 go build ./...
GOOS=windows CGO_ENABLED=0 go build ./...
```

## 硬性约定

1. **零 CGO、零 WebView**：全部 `CGO_ENABLED=0`，原生 GPU/光栅绘制。
2. **令牌单源**：严禁手写裸颜色、裸圆角或裸间距，一律通过 `theme.Style(...)` / `theme.Of()` 读取由 `cmd/satin-gen` 同步自 `../Satin/spec/tokens/` 的令牌。
3. **MyGo 1.0 响应式生命周期**：视图函数无 `*ui.Context` 参数且仅构建一次；可变状态一律存入 `*ui.Signal[T]` / `*ui.Memo[T]` / `*ui.Set[T]`，严禁在视图构建期写信号或脱离追踪作用域调用 `.Get()`（由 `uitest.AssertClean` 门禁检查）。
4. **去 AI 味七个根源**：严禁文字头像（无图一律用 `avatars` C 方向 12 张预设头像）、不堆渐变与彩色投影、颜色只表达状态、深浅双色满足 WCAG ≥ 4.5:1。
5. **逐帧验收**：离屏 `uitest` 17ms 步进联系表 + 真窗口 Metal `MYGO_FRAME_STATS=all`（p95 ≤ 17ms、最长 ≤ 34ms、0 帧 > 50ms）。
