// cmd/satin-gallery 是 Satin MyGo 原生桌面组件总览与 8 份配方体验应用。
// 用法：CGO_ENABLED=0 go run ./cmd/satin-gallery
package main

import (
	"fmt"
	"log"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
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
	nav      *ui.Signal[string]
	modeIdx  *ui.Signal[int] // 0=浅色 1=深色
	densIdx  *ui.Signal[int] // 0=紧凑 1=默认 2=宽松
	radIdx   *ui.Signal[int] // 0=胶囊 1=6 2=8 3=10
	cmdOpen  *ui.Signal[bool]
	cmdQuery *ui.Signal[string]

	// 组件演示态
	inputVal *ui.Signal[string]
	passVal  *ui.Signal[string]
	showPass *ui.Signal[bool]
	agree    *ui.Signal[bool]
	swOn     *ui.Signal[bool]
	seg      *ui.Signal[int]
	slider   *ui.Signal[float64]
	selModel *ui.Signal[string]
	qty      *ui.Signal[float64]
	dialog   *ui.Signal[bool]
	drawer   *ui.Signal[bool]
	dt       *ui.Signal[time.Time]
	dtOpen   *ui.Signal[bool]
	player   *media.PlayerState
	flowSt   *flow.State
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
	player := media.NewPlayerState(185)
	player.Volume.Set(0.8)
	player.CurrentSec.Set(36)
	player.ShowVolume.Set(true)

	return &galleryApp{
		nav:      ui.NewSignal("components"),
		modeIdx:  ui.NewSignal(0),
		densIdx:  ui.NewSignal(1),
		radIdx:   ui.NewSignal(0),
		cmdOpen:  ui.NewSignal(false),
		cmdQuery: ui.NewSignal(""),
		inputVal: ui.NewSignal("候车厅 · 第一集"),
		passVal:  ui.NewSignal("satin2026"),
		showPass: ui.NewSignal(false),
		agree:    ui.NewSignal(true),
		swOn:     ui.NewSignal(true),
		seg:      ui.NewSignal(0),
		slider:   ui.NewSignal(64.0),
		selModel: ui.NewSignal("fine"),
		qty:      ui.NewSignal(2.0),
		dialog:   ui.NewSignal(false),
		drawer:   ui.NewSignal(false),
		dt:       ui.NewSignal(time.Date(2026, 11, 22, 0, 0, 0, 0, time.UTC)),
		dtOpen:   ui.NewSignal(false),
		player:   player,
		flowSt:   flow.NewState("shots"),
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
		auth:     recipes.NewAuthState("lin@jingxu.studio"),
		dash:     recipes.NewDashboardState(),
		chat:     recipes.NewChatRecipeState(),
		order:    recipes.NewOrderState(),
		wizard:   recipes.NewWizardState(),
	}
}

func (a *galleryApp) themeConfig() theme.Config {
	mode := theme.ModeLight
	if a.modeIdx.Get() == 1 {
		mode = theme.ModeDark
	}
	dens := theme.DensityDefault
	if a.densIdx.Get() == 0 {
		dens = theme.DensityCompact
	} else if a.densIdx.Get() == 2 {
		dens = theme.DensityComfortable
	}
	rad := theme.RadiusPill
	switch a.radIdx.Get() {
	case 1:
		rad = theme.Radius6
	case 2:
		rad = theme.Radius8
	case 3:
		rad = theme.Radius10
	}
	return theme.Config{Mode: mode, Density: dens, Radius: rad}
}

func (a *galleryApp) view() {
	theme.Bind(a.themeConfig)
	ui.Shortcut(ui.Cmd, ui.KeyK, func() {
		a.cmdOpen.Set(!a.cmdOpen.Peek())
	})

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

	ui.Row().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		theme.Style(func(tok *theme.Tokens) s.Attr {
			return s.Background(tok.Canvas)
		}),
	).Children(func() {
		satin.Sidebar(220, a.nav, sections, func() {
			ui.Row().Style(
				s.Align(s.Center), s.Gap(8),
				theme.Style(func(tok *theme.Tokens) s.Attr {
					return s.TextColor(tok.TextPrimary)
				}),
			).Children(func() {
				icons.View(icons.Box, 18)
				satin.H3("Satin MyGo")
			})
		}, func() {
			satin.Button("命令面板", satin.ButtonOptions{
				Variant: satin.ButtonSoft,
				Size:    satin.SizeSM,
				Icon:    icons.Command,
				Full:    true,
				OnClick: func() { a.cmdOpen.Set(true) },
			})
		})

		ui.Column().Style(s.Grow(1), s.Height(s.Fill)).Children(func() {
			// 顶部实时令牌切换条
			ui.Row().Style(
				s.Width(s.Fill), s.Height(48), s.Padding(0, 16), s.Align(s.Center), s.Justify(s.SpaceBetween),
				s.BorderWidth(0, 0, 1, 0),
				theme.Style(func(tok *theme.Tokens) s.Attr {
					return s.Of(s.Background(tok.Raised), s.BorderColor(tok.LineSubtle))
				}),
			).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
					satin.Segmented(a.modeIdx, "浅色", "深色")
					satin.Segmented(a.densIdx, "紧凑", "默认", "宽松")
					satin.Segmented(a.radIdx, "胶囊", "6px", "8px", "10px")
				})
				satin.Caption("零 WebView · 零 CGO · 单源令牌")
			})

			// 主视图区
			ui.Box().Style(s.Grow(1), s.Width(s.Fill), s.Overflow(s.Clip)).Children(func() {
				ui.Dynamic(func() {
					switch a.nav.Get() {
					case "components":
						a.renderComponents()
					case "avatars-icons":
						a.renderAvatarsIcons()
					case "flow-media":
						a.renderFlowMedia()
					case "r-admin":
						recipes.AdminTableView(a.admin)
					case "r-settings":
						recipes.SettingsView(a.settings)
					case "r-auth":
						recipes.AuthView(a.auth)
					case "r-dash":
						recipes.DashboardView(a.dash)
					case "r-chat":
						recipes.ChatRecipeView(a.chat)
					case "r-landing":
						recipes.LandingView(func() { a.nav.Set("r-wizard") })
					case "r-order":
						recipes.OrderView(a.order)
					case "r-wizard":
						recipes.WizardView(a.wizard)
					}
				})
			})
		})
	})

	satin.Dialog(a.dialog, satin.DialogOptions{
		Title: "原生对话框预览",
		Footer: func() {
			satin.Button("关闭", satin.ButtonOptions{Variant: satin.ButtonPrimary, OnClick: func() { a.dialog.Set(false) }})
		},
	}, func() {
		satin.Secondary("支持 Esc 与点击遮罩关闭，阴影与圆角同步自 Satin DTCG 令牌。")
	})

	satin.Drawer(a.drawer, satin.DrawerOptions{Title: "侧滑抽屉预览"}, func() {
		satin.Secondary("平滑右侧滑入，不打断主页面状态。")
	})

	satin.CmdK(a.cmdOpen, a.cmdQuery, []satin.CmdItem{
		{ID: "c1", Group: "视图", Title: "切换到核心组件", Icon: icons.Component, Action: func() { a.nav.Set("components") }},
		{ID: "c2", Group: "视图", Title: "切换到 AI 对话配方", Icon: icons.MessageSquare, Action: func() { a.nav.Set("r-chat") }},
		{ID: "c3", Group: "主题", Title: "切换深浅外观", Icon: icons.Moon, Action: func() { a.modeIdx.Set(1 - a.modeIdx.Peek()) }},
	})
}

func (a *galleryApp) renderComponents() {
	satin.ScrollArea(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(24), s.Gap(16)).Children(func() {
			satin.Card(satin.CardOptions{Title: "按钮与浮层触发"}, func() {
				ui.Row().Style(s.Wrap(true), s.Align(s.Center), s.Gap(8)).Children(func() {
					satin.Button("主按钮", satin.ButtonOptions{Variant: satin.ButtonPrimary, Icon: icons.Plus})
					satin.Button("次要描边", satin.ButtonOptions{Variant: satin.ButtonOutline})
					satin.Button("柔和按钮", satin.ButtonOptions{Variant: satin.ButtonSoft})
					satin.Button("幽灵按钮", satin.ButtonOptions{Variant: satin.ButtonGhost})
					satin.Button("危险实心", satin.ButtonOptions{Variant: satin.ButtonDanger})
					satin.Button("弱危险", satin.ButtonOptions{Variant: satin.ButtonDangerSoft})
					satin.Button("打开弹窗", satin.ButtonOptions{Variant: satin.ButtonOutline, OnClick: func() { a.dialog.Set(true) }})
					satin.Button("打开抽屉", satin.ButtonOptions{Variant: satin.ButtonOutline, OnClick: func() { a.drawer.Set(true) }})
				})
			})
			satin.Grid(2, 16, func() {
				satin.Card(satin.CardOptions{Title: "表单控件"}, func() {
					ui.Column().Style(s.Gap(12)).Children(func() {
						satin.Field(satin.FieldOptions{Label: "工程名称", Required: true}, func() {
							satin.Input(a.inputVal, satin.InputOptions{Clearable: true})
						})
						satin.Field(satin.FieldOptions{Label: "访问口令"}, func() {
							satin.Input(a.passVal, satin.InputOptions{Password: true, ShowPass: a.showPass})
						})
						ui.Row().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
							satin.NumberInput(a.qty, satin.NumberOptions{Min: 1, Max: 99})
							satin.DatePicker(a.dt, a.dtOpen)
						})
					})
				})
				satin.Card(satin.CardOptions{Title: "选择与状态"}, func() {
					ui.Column().Style(s.Gap(12)).Children(func() {
						ui.Row().Style(s.Align(s.Center), s.Gap(14)).Children(func() {
							satin.Checkbox(a.agree, "启用自动归档")
							satin.Switch(a.swOn, "实时预览")
						})
						satin.Segmented(a.seg, "全部", "待处理", "已完成")
						satin.Slider(a.slider, satin.SliderOptions{Min: 0, Max: 100, ShowValue: true})
						satin.Select(a.selModel, []satin.SelectOption[string]{
							{Value: "fast", Label: "分镜模型 · 快速"},
							{Value: "fine", Label: "分镜模型 · 精细"},
						}, "选择模型")
					})
				})
			})
		})
	}).Style(s.Width(s.Fill), s.Height(s.Fill))
}

func (a *galleryApp) renderAvatarsIcons() {
	satin.ScrollArea(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(24), s.Gap(16)).Children(func() {
			satin.Card(satin.CardOptions{Title: "预设头像 C 方向（12 张，严禁文字头像）"}, func() {
				ui.Column().Style(s.Gap(12)).Children(func() {
					ui.Row().Style(s.Wrap(true), s.Gap(10)).Children(func() {
						for _, id := range avatars.IDs() {
							avatars.View(avatars.Options{ID: id, Size: 42})
						}
					})
					ui.Row().Style(s.Wrap(true), s.Gap(8)).Children(func() {
						for _, id := range avatars.IDs() {
							avatars.View(avatars.Options{ID: id, Size: 22})
						}
					})
				})
			})
			satin.Card(satin.CardOptions{Title: fmt.Sprintf("单色线性图标（共 %d 个）", icons.Count)}, func() {
				ui.Row().Style(s.Wrap(true), s.Gap(12)).Children(func() {
					for _, name := range registry.Names() {
						def, _ := registry.ByName(name)
						cell := ui.Box().Style(
							s.Width(34), s.Height(34), s.Align(s.Center), s.Justify(s.Center),
							theme.Style(func(tok *theme.Tokens) s.Attr {
								return s.Of(s.Radius(tok.Radii.MD), s.Background(tok.Canvas), s.TextColor(tok.TextPrimary))
							}),
						).Children(func() {
							icons.View(def, 17)
						})
						satin.Tooltip(cell, name)
					}
				})
			})
		})
	}).Style(s.Width(s.Fill), s.Height(s.Fill))
}

func (a *galleryApp) renderFlowMedia() {
	satin.ScrollArea(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(24), s.Gap(16)).Children(func() {
			satin.Card(satin.CardOptions{Title: "原生流程图画布"}, func() {
				flow.View(a.flowSt, a.nodes, a.edges, flow.Options{Height: 340, Minimap: true})
			})
			satin.Card(satin.CardOptions{Title: "原生音频控制条（音量条向左展开）"}, func() {
				media.AudioPlayer("雨夜站台环境音 · 第 2 轨", a.player)
			})
		})
	}).Style(s.Width(s.Fill), s.Height(s.Fill))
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
