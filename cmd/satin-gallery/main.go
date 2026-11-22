// cmd/satin-gallery 是 Satin MyGo 原生桌面组件总览与 8 份配方体验应用。
// 用法：CGO_ENABLED=0 go run ./cmd/satin-gallery
package main

import (
	"fmt"
	"log"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/kittors/satin-mygo/avatars"
	"github.com/kittors/satin-mygo/flow"
	"github.com/kittors/satin-mygo/icons"
	"github.com/kittors/satin-mygo/icons/registry"
	"github.com/kittors/satin-mygo/media"
	"github.com/kittors/satin-mygo/recipes"
	"github.com/kittors/satin-mygo/satin"
	"github.com/kittors/satin-mygo/theme"
)

type galleryApp struct {
	nav      string
	modeIdx  int // 0=浅色 1=深色
	densIdx  int // 0=紧凑 1=默认 2=宽松
	radIdx   int // 0=胶囊 1=6 2=8 3=10
	cmdOpen  bool
	cmdQuery string

	// 组件演示态
	inputVal string
	passVal  string
	showPass bool
	agree    bool
	swOn     bool
	seg      int
	slider   float64
	selModel string
	qty      float64
	dialog   bool
	drawer   bool
	dt       time.Time
	dtOpen   bool
	player   media.PlayerState
	flowSt   flow.State
	nodes    []flow.Node
	edges    []flow.Edge

	// 8 份配方态
	admin    *recipes.AdminState
	settings *recipes.SettingsState
	auth     *recipes.AuthState
	dash     *recipes.DashboardState
	chat     *recipes.ChatRecipeState
	order    *recipes.OrderState
	wizard   *recipes.WizardState
}

func newApp() *galleryApp {
	return &galleryApp{
		nav:      "components",
		inputVal: "候车厅 · 第一集",
		passVal:  "satin2026",
		agree:    true,
		swOn:     true,
		slider:   64,
		selModel: "fine",
		qty:      2,
		dt:       time.Date(2026, 11, 22, 0, 0, 0, 0, time.UTC),
		player:   media.PlayerState{Volume: 0.8, CurrentSec: 36, TotalSec: 185, ShowVolume: true},
		flowSt:   flow.State{SelectedID: "shots"},
		nodes: []flow.Node{
			{ID: "script", Title: "剧本", Detail: "2,400 字", X: 30, Y: 110, Tone: satin.ToneNeutral},
			{ID: "shots", Title: "分镜拆解", Detail: "18 镜头", X: 250, Y: 60, Tone: satin.ToneAccent},
			{ID: "audio", Title: "音轨", Detail: "48kHz", X: 250, Y: 170, Tone: satin.ToneWarning},
			{ID: "render", Title: "成片预览", Detail: "24fps", X: 470, Y: 110, Tone: satin.ToneSuccess},
		},
		edges: []flow.Edge{
			{From: "script", To: "shots"},
			{From: "script", To: "audio"},
			{From: "shots", To: "render"},
			{From: "audio", To: "render"},
		},
		admin:    recipes.NewAdminState(),
		settings: recipes.NewSettingsState(),
		auth:     &recipes.AuthState{Email: "lin@jingxu.studio"},
		dash:     &recipes.DashboardState{},
		chat:     recipes.NewChatRecipeState(),
		order:    recipes.NewOrderState(),
		wizard:   recipes.NewWizardState(),
	}
}

func (a *galleryApp) themeConfig() theme.Config {
	mode := theme.ModeLight
	if a.modeIdx == 1 {
		mode = theme.ModeDark
	}
	dens := theme.DensityDefault
	if a.densIdx == 0 {
		dens = theme.DensityCompact
	} else if a.densIdx == 2 {
		dens = theme.DensityComfortable
	}
	rad := theme.RadiusPill
	switch a.radIdx {
	case 1:
		rad = theme.Radius6
	case 2:
		rad = theme.Radius8
	case 3:
		rad = theme.Radius10
	}
	return theme.Config{Mode: mode, Density: dens, Radius: rad}
}

func (a *galleryApp) view(c *ui.Context) {
	tok := theme.Apply(c, a.themeConfig())
	if c.Shortcut(ui.Cmd, ui.KeyK) {
		a.cmdOpen = !a.cmdOpen
	}

	sections := []satin.SidebarSectionDef{
		{
			Title: "设计稿总览",
			Items: []satin.SidebarItemDef{
				{ID: "components", Label: "核心组件", Icon: icons.Component},
				{ID: "avatars-icons", Label: "头像与图标", Icon: icons.SwatchBook, Badge: fmt.Sprint(icons.Count)},
				{ID: "flow-media", Label: "流程图与媒体", Icon: icons.Workflow},
			},
		},
		{
			Title: "8 份桌面配方",
			Items: []satin.SidebarItemDef{
				{ID: "r-admin", Label: "后台列表", Icon: icons.Rows3},
				{ID: "r-settings", Label: "偏好设置", Icon: icons.Settings},
				{ID: "r-auth", Label: "登录页", Icon: icons.Lock},
				{ID: "r-dash", Label: "仪表盘", Icon: icons.LayoutDashboard},
				{ID: "r-chat", Label: "AI 对话", Icon: icons.MessageSquare},
				{ID: "r-landing", Label: "产品落地页", Icon: icons.Compass},
				{ID: "r-order", Label: "确认订单", Icon: icons.Receipt},
				{ID: "r-wizard", Label: "分步向导", Icon: icons.Layers},
			},
		},
	}

	ui.Row(c).Fill().Background(tok.Canvas).Children(func() {
		satin.Sidebar(c, 220, &a.nav, sections, func() {
			ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
				icons.View(c, icons.Box, 18, tok.TextPrimary)
				satin.H3(c, "Satin MyGo")
			})
		}, func() {
			satin.Button(c, "命令面板", satin.ButtonOptions{
				Variant: satin.ButtonSoft,
				Size:    satin.SizeSM,
				Icon:    icons.Command,
				Full:    true,
				OnClick: func() { a.cmdOpen = true },
			})
		})

		ui.Column(c).Grow(1).FillHeight().Children(func() {
			// 顶部实时令牌切换条
			ui.Row(c).
				FillWidth().
				Height(48).
				Padding(0, 16).
				AlignItems(ui.Center).
				Justify(ui.SpaceBetween).
				Background(tok.Raised).
				BorderWidth(0, 0, 1, 0).
				BorderColor(tok.LineSubtle).
				Children(func() {
					ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
						satin.Segmented(c, &a.modeIdx, "浅色", "深色")
						satin.Segmented(c, &a.densIdx, "紧凑", "默认", "宽松")
						satin.Segmented(c, &a.radIdx, "胶囊", "6px", "8px", "10px")
					})
					satin.Caption(c, "零 WebView · 零 CGO · 单源令牌")
				})

			// 主视图区
			ui.Box(c).Grow(1).FillWidth().Clip().Children(func() {
				switch a.nav {
				case "components":
					a.renderComponents(c)
				case "avatars-icons":
					a.renderAvatarsIcons(c)
				case "flow-media":
					a.renderFlowMedia(c)
				case "r-admin":
					recipes.AdminTableView(c, a.admin)
				case "r-settings":
					recipes.SettingsView(c, a.settings)
				case "r-auth":
					recipes.AuthView(c, a.auth)
				case "r-dash":
					recipes.DashboardView(c, a.dash)
				case "r-chat":
					recipes.ChatRecipeView(c, a.chat)
				case "r-landing":
					recipes.LandingView(c, func() { a.nav = "r-wizard" })
				case "r-order":
					recipes.OrderView(c, a.order)
				case "r-wizard":
					recipes.WizardView(c, a.wizard)
				}
			})
		})
	})

	satin.Dialog(c, &a.dialog, satin.DialogOptions{
		Title: "原生对话框预览",
		Footer: func() {
			satin.Button(c, "关闭", satin.ButtonOptions{Variant: satin.ButtonPrimary, OnClick: func() { a.dialog = false }})
		},
	}, func() {
		satin.Secondary(c, "支持 Esc 与点击遮罩关闭，阴影与圆角同步自 Satin DTCG 令牌。")
	})

	satin.Drawer(c, &a.drawer, satin.DrawerOptions{Title: "侧滑抽屉预览"}, func() {
		satin.Secondary(c, "平滑右侧滑入，不打断主页面状态。")
	})

	satin.CmdK(c, &a.cmdOpen, &a.cmdQuery, []satin.CmdItem{
		{ID: "c1", Group: "视图", Title: "切换到核心组件", Icon: icons.Component, Action: func() { a.nav = "components" }},
		{ID: "c2", Group: "视图", Title: "切换到 AI 对话配方", Icon: icons.MessageSquare, Action: func() { a.nav = "r-chat" }},
		{ID: "c3", Group: "主题", Title: "切换深浅外观", Icon: icons.Moon, Action: func() { a.modeIdx = 1 - a.modeIdx }},
	})
}

func (a *galleryApp) renderComponents(c *ui.Context) {
	satin.ScrollArea(c, func() {
		ui.Column(c).FillWidth().Padding(24).Gap(16).Children(func() {
			satin.Card(c, satin.CardOptions{Title: "按钮与浮层触发"}, func() {
				ui.Row(c).Wrap().AlignItems(ui.Center).Gap(8).Children(func() {
					satin.Button(c, "主按钮", satin.ButtonOptions{Variant: satin.ButtonPrimary, Icon: icons.Plus})
					satin.Button(c, "次要描边", satin.ButtonOptions{Variant: satin.ButtonOutline})
					satin.Button(c, "柔和按钮", satin.ButtonOptions{Variant: satin.ButtonSoft})
					satin.Button(c, "幽灵按钮", satin.ButtonOptions{Variant: satin.ButtonGhost})
					satin.Button(c, "危险实心", satin.ButtonOptions{Variant: satin.ButtonDanger})
					satin.Button(c, "弱危险", satin.ButtonOptions{Variant: satin.ButtonDangerSoft})
					satin.Button(c, "打开弹窗", satin.ButtonOptions{Variant: satin.ButtonOutline, OnClick: func() { a.dialog = true }})
					satin.Button(c, "打开抽屉", satin.ButtonOptions{Variant: satin.ButtonOutline, OnClick: func() { a.drawer = true }})
				})
			})
			satin.Grid(c, 2, 16, func() {
				satin.Card(c, satin.CardOptions{Title: "表单控件"}, func() {
					ui.Column(c).Gap(12).Children(func() {
						satin.Field(c, satin.FieldOptions{Label: "工程名称", Required: true}, func() {
							satin.Input(c, &a.inputVal, satin.InputOptions{Clearable: true})
						})
						satin.Field(c, satin.FieldOptions{Label: "访问口令"}, func() {
							satin.Input(c, &a.passVal, satin.InputOptions{Password: true, ShowPass: &a.showPass})
						})
						ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
							satin.NumberInput(c, &a.qty, satin.NumberOptions{Min: 1, Max: 99})
							satin.DatePicker(c, &a.dt, &a.dtOpen)
						})
					})
				})
				satin.Card(c, satin.CardOptions{Title: "选择与状态"}, func() {
					ui.Column(c).Gap(12).Children(func() {
						ui.Row(c).AlignItems(ui.Center).Gap(14).Children(func() {
							satin.Checkbox(c, &a.agree, "启用自动归档")
							satin.Switch(c, &a.swOn, "实时预览")
						})
						satin.Segmented(c, &a.seg, "全部", "待处理", "已完成")
						satin.Slider(c, &a.slider, satin.SliderOptions{Min: 0, Max: 100, ShowValue: true})
						satin.Select(c, &a.selModel, []satin.SelectOption[string]{
							{Value: "fast", Label: "分镜模型 · 快速"},
							{Value: "fine", Label: "分镜模型 · 精细"},
						}, "选择模型")
					})
				})
			})
		})
	}).Fill()
}

func (a *galleryApp) renderAvatarsIcons(c *ui.Context) {
	tok := theme.Of(c)
	satin.ScrollArea(c, func() {
		ui.Column(c).FillWidth().Padding(24).Gap(16).Children(func() {
			satin.Card(c, satin.CardOptions{Title: "预设头像 C 方向（12 张，严禁文字头像）"}, func() {
				ui.Column(c).Gap(12).Children(func() {
					ui.Row(c).Wrap().Gap(10).Children(func() {
						for _, id := range avatars.IDs() {
							avatars.View(c, avatars.Options{ID: id, Size: 42})
						}
					})
					ui.Row(c).Wrap().Gap(8).Children(func() {
						for _, id := range avatars.IDs() {
							avatars.View(c, avatars.Options{ID: id, Size: 22})
						}
					})
				})
			})
			satin.Card(c, satin.CardOptions{Title: fmt.Sprintf("单色线性图标（共 %d 个）", icons.Count)}, func() {
				ui.Row(c).Wrap().Gap(12).Children(func() {
					for _, name := range registry.Names() {
						def, _ := registry.ByName(name)
						ui.Box(c).Size(34, 34).Radius(tok.Radii.MD).Background(tok.Canvas).Center().Tooltip(name).Children(func() {
							icons.View(c, def, 17, tok.TextPrimary)
						})
					}
				})
			})
		})
	}).Fill()
}

func (a *galleryApp) renderFlowMedia(c *ui.Context) {
	satin.ScrollArea(c, func() {
		ui.Column(c).FillWidth().Padding(24).Gap(16).Children(func() {
			satin.Card(c, satin.CardOptions{Title: "原生流程图画布"}, func() {
				flow.View(c, &a.flowSt, a.nodes, a.edges, flow.Options{Height: 340, Minimap: true})
			})
			satin.Card(c, satin.CardOptions{Title: "原生音频控制条（音量条向左展开）"}, func() {
				media.AudioPlayer(c, "雨夜站台环境音 · 第 2 轨", &a.player)
			})
		})
	}).Fill()
}

func main() {
	app := newApp()
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Satin MyGo · 组件与配方总览",
			Width:   1280,
			Height:  800,
			Content: ui.View(app.view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
