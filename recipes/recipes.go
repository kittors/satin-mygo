// Package recipes 提供 8 份完整桌面原生页面配方（与 Web 端 spec/recipes 与 AI 评测 8 个任务一一对应）：
//   1. 后台项目列表（AdminTable）
//   2. 设置页（Settings）
//   3. 登录页（Auth）
//   4. 仪表盘（Dashboard）
//   5. AI 对话（Chat）
//   6. 产品落地页（Landing）
//   7. 确认订单（Order）
//   8. 新建项目向导（Wizard）
//
// 全部页面严格通过「AI 味七个根源」核验：0 文字头像、0 英文装饰眉题、0 废话说明、语义色清晰、深浅双色。
package recipes

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/kittors/satin-mygo/avatars"
	"github.com/kittors/satin-mygo/chat"
	"github.com/kittors/satin-mygo/icons"
	"github.com/kittors/satin-mygo/satin"
	"github.com/kittors/satin-mygo/table"
	"github.com/kittors/satin-mygo/theme"
)

// ============================================================================
// 1. 后台项目列表
// ============================================================================

type AdminItem struct {
	ID      string
	Name    string
	Owner   string
	Shots   int
	Updated string
	Status  string
	Tone    satin.Tone
}

type AdminState struct {
	Nav    string
	Query  string
	Filter int // 0=全部 1=进行中 2=已完成 3=已暂停
	Grid   table.State
	Items  []AdminItem
}

func NewAdminState() *AdminState {
	return &AdminState{
		Nav: "projects",
		Items: []AdminItem{
			{ID: "P01", Name: "候车厅 · 第一集", Owner: "林知远", Shots: 48, Updated: "10 分钟前", Status: "进行中", Tone: satin.ToneAccent},
			{ID: "P02", Name: "雨夜站台预告片", Owner: "陈默", Shots: 24, Updated: "今天 14:20", Status: "已完成", Tone: satin.ToneSuccess},
			{ID: "P03", Name: "天台对白补拍", Owner: "苏晚晴", Shots: 16, Updated: "昨天 19:05", Status: "待审核", Tone: satin.ToneWarning},
			{ID: "P04", Name: "片尾字幕分镜", Owner: "陆川", Shots: 12, Updated: "11-18", Status: "已暂停", Tone: satin.ToneNeutral},
			{ID: "P05", Name: "旧城电车转场", Owner: "许愿", Shots: 31, Updated: "11-16", Status: "进行中", Tone: satin.ToneAccent},
			{ID: "P06", Name: "序幕空镜测试", Owner: "江白", Shots: 19, Updated: "11-15", Status: "已完成", Tone: satin.ToneSuccess},
		},
	}
}

func AdminTableView(c *ui.Context, st *AdminState) ui.Element {
	tok := theme.Of(c)
	sections := []satin.SidebarSectionDef{
		{
			Title: "工作空间",
			Items: []satin.SidebarItemDef{
				{ID: "dashboard", Label: "概览", Icon: icons.LayoutDashboard},
				{ID: "projects", Label: "项目列表", Icon: icons.Clapperboard, Badge: fmt.Sprint(len(st.Items))},
				{ID: "assets", Label: "素材库", Icon: icons.Folder},
			},
		},
		{
			Title: "账户",
			Items: []satin.SidebarItemDef{
				{ID: "settings", Label: "设置", Icon: icons.Settings},
			},
		},
	}

	// 过滤列表
	q := strings.ToLower(strings.TrimSpace(st.Query))
	filtered := make([]AdminItem, 0, len(st.Items))
	for _, it := range st.Items {
		if st.Filter == 1 && it.Status != "进行中" {
			continue
		}
		if st.Filter == 2 && it.Status != "已完成" {
			continue
		}
		if st.Filter == 3 && it.Status != "已暂停" {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(it.Name+it.Owner), q) {
			continue
		}
		filtered = append(filtered, it)
	}

	cols := []table.Column[AdminItem]{
		{
			ID: "name", Title: "项目名称", Sortable: true,
			Less:   func(a, b AdminItem) bool { return a.Name < b.Name },
			Render: func(c *ui.Context, r AdminItem, _ int) { satin.Body(c, r.Name).SingleLine() },
		},
		{
			ID: "owner", Title: "负责人", Width: 130,
			Render: func(c *ui.Context, r AdminItem, _ int) {
				ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
					avatars.View(c, avatars.Options{Seed: r.Owner, Size: 22})
					satin.Secondary(c, r.Owner).SingleLine()
				})
			},
		},
		{
			ID: "shots", Title: "镜头数", Width: 90, Numeric: true, Sortable: true,
			Less:   func(a, b AdminItem) bool { return a.Shots < b.Shots },
			Render: func(c *ui.Context, r AdminItem, _ int) { satin.Mono(c, fmt.Sprint(r.Shots)).SingleLine() },
		},
		{
			ID: "status", Title: "状态", Width: 100,
			Render: func(c *ui.Context, r AdminItem, _ int) {
				satin.Badge(c, r.Status, satin.BadgeOptions{Tone: r.Tone, Dot: true})
			},
		},
		{
			ID: "updated", Title: "最近更新", Width: 110, Align: ui.End,
			Render: func(c *ui.Context, r AdminItem, _ int) { satin.Caption(c, r.Updated).SingleLine() },
		},
	}

	return ui.Row(c).Fill().Background(tok.Canvas).Children(func() {
		satin.Sidebar(c, 210, &st.Nav, sections, func() {
			satin.H3(c, "镜序")
		}, func() {
			ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
				avatars.View(c, avatars.Options{Seed: "林知远", Size: 26})
				satin.Secondary(c, "林知远").SingleLine()
			})
		})

		ui.Column(c).Grow(1).FillHeight().Padding(24).Gap(16).Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
				satin.H2(c, "分镜项目")
				satin.Button(c, "新建项目", satin.ButtonOptions{Variant: satin.ButtonPrimary, Icon: icons.Plus})
			})
			ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(12).Children(func() {
				satin.Segmented(c, &st.Filter, "全部", "进行中", "已完成", "已暂停")
				ui.Box(c).Width(240).Children(func() {
					satin.SearchInput(c, &st.Query, "搜索项目或负责人")
				})
			})
			table.DataGrid(c, &st.Grid, cols, filtered, table.Options[AdminItem]{
				Key:        func(r AdminItem) string { return r.ID },
				Selectable: true,
				Height:     420,
				OnClear: func() {
					st.Query = ""
					st.Filter = 0
				},
			})
		})
	})
}

// ============================================================================
// 2. 设置页
// ============================================================================

type SettingsState struct {
	DisplayName string
	Email       string
	Ratio       int // 0=16:9 1=9:16 2=2.39:1
	AutoBackup  bool
	NotifyDone  bool
	ConfirmDel  bool
}

func NewSettingsState() *SettingsState {
	return &SettingsState{
		DisplayName: "林知远",
		Email:       "lin@jingxu.studio",
		Ratio:       0,
		AutoBackup:  true,
		NotifyDone:  true,
	}
}

func SettingsView(c *ui.Context, st *SettingsState) ui.Element {
	tok := theme.Of(c)
	return ui.Box(c).Fill().Background(tok.Canvas).Children(func() {
		satin.ScrollArea(c, func() {
			ui.Column(c).FillWidth().AlignItems(ui.Center).Padding(28, 24).Children(func() {
				ui.Column(c).MaxWidth(680).FillWidth().Gap(20).Children(func() {
				satin.H2(c, "偏好设置")

				satin.Card(c, satin.CardOptions{Title: "个人资料"}, func() {
					ui.Column(c).Gap(14).Children(func() {
						ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
							avatars.View(c, avatars.Options{Seed: st.DisplayName, Size: 48})
							ui.Column(c).Gap(2).Children(func() {
								satin.Body(c, st.DisplayName)
								satin.Caption(c, st.Email)
							})
						})
						satin.Grid(c, 2, 12, func() {
							satin.Field(c, satin.FieldOptions{Label: "显示名称"}, func() {
								satin.Input(c, &st.DisplayName)
							})
							satin.Field(c, satin.FieldOptions{Label: "工作邮箱"}, func() {
								satin.Input(c, &st.Email)
							})
						})
					})
				})

				satin.Card(c, satin.CardOptions{Title: "默认创作参数"}, func() {
					ui.Column(c).Gap(14).Children(func() {
						ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
							ui.Column(c).Gap(2).Children(func() {
								satin.Body(c, "默认画幅比例")
								satin.Caption(c, "新建分镜工程时自动采用")
							})
							satin.Segmented(c, &st.Ratio, "16:9", "9:16", "2.39:1")
						})
						satin.Divider(c)
						ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
							ui.Column(c).Gap(2).Children(func() {
								satin.Body(c, "自动本地归档")
								satin.Caption(c, "每 10 分钟保存增量快照")
							})
							satin.Switch(c, &st.AutoBackup, "")
						})
						satin.Divider(c)
						ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
							ui.Column(c).Gap(2).Children(func() {
								satin.Body(c, "导出完成通知")
								satin.Caption(c, "长视频渲染完毕时发送系统提醒")
							})
							satin.Switch(c, &st.NotifyDone, "")
						})
					})
				})

				satin.Card(c, satin.CardOptions{Title: "危险区域"}, func() {
					ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
						ui.Column(c).Gap(2).Children(func() {
							satin.Body(c, "清空本地缓存")
							satin.Caption(c, "不会删除已保存的分镜项目")
						})
						satin.Button(c, "清空缓存", satin.ButtonOptions{
							Variant: satin.ButtonDangerSoft,
							OnClick: func() { st.ConfirmDel = true },
						})
					})
				})
				})
			})
		}).Fill()
		satin.Confirm(c, &st.ConfirmDel, satin.ConfirmOptions{
			Title:        "确认清空本地缓存",
			Message:      "缩略图与临时渲染帧将在下次打开项目时重新生成。",
			ConfirmLabel: "清空",
			Danger:       true,
		})
	})
}

// ============================================================================
// 3. 登录页
// ============================================================================

type AuthState struct {
	Email    string
	Password string
	ShowPass bool
	Remember bool
	Error    string
	SignedIn bool
}

func AuthView(c *ui.Context, st *AuthState) ui.Element {
	tok := theme.Of(c)
	return ui.Box(c).Fill().Background(tok.Canvas).Center().Padding(24).Children(func() {
		ui.Column(c).
			Width(380).
			MaxWidthPercent(94).
			Padding(28).
			Gap(16).
			Radius(tok.Radii.XL).
			Background(tok.Raised).
			Border(1, tok.CardLine).
			Children(func() {
				ui.Column(c).Gap(4).Children(func() {
					satin.H2(c, "登录镜序")
					satin.Caption(c, "使用工作邮箱继续")
				})
				satin.Field(c, satin.FieldOptions{Label: "邮箱"}, func() {
					satin.Input(c, &st.Email, satin.InputOptions{Placeholder: "name@studio.com", Icon: icons.Mail})
				})
				satin.Field(c, satin.FieldOptions{Label: "密码", Error: st.Error}, func() {
					satin.Input(c, &st.Password, satin.InputOptions{
						Placeholder: "输入密码",
						Icon:        icons.Lock,
						Password:    true,
						ShowPass:    &st.ShowPass,
						Error:       st.Error != "",
					})
				})
				ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
					satin.Checkbox(c, &st.Remember, "保持登录")
					satin.Link(c, "忘记密码", func() {})
				})
				satin.Button(c, "登录", satin.ButtonOptions{
					Variant: satin.ButtonPrimary,
					Full:    true,
					OnClick: func() {
						if strings.TrimSpace(st.Email) == "" || len(st.Password) < 6 {
							st.Error = "请输入有效邮箱及不少于 6 位密码"
						} else {
							st.Error = ""
							st.SignedIn = true
						}
					},
				})
			})
	})
}

// ============================================================================
// 4. 仪表盘
// ============================================================================

type DashboardState struct {
	Range int // 0=本周 1=本月 2=本季
}

func DashboardView(c *ui.Context, st *DashboardState) ui.Element {
	tok := theme.Of(c)
	kpis := []struct {
		label string
		val   float64
		delta string
		tone  satin.Tone
	}{
		{"活跃项目", 14, "+2", satin.ToneSuccess},
		{"本周成镜", 128, "+18%", satin.ToneSuccess},
		{"待审镜头", 9, "-3", satin.ToneWarning},
		{"平均渲染", 4.2, "正常", satin.ToneNeutral},
	}
	bars := []struct {
		label string
		ratio float32
		count string
		tone  satin.Tone
	}{
		{"已完成", 0.62, "79 镜", satin.ToneSuccess},
		{"制作中", 0.24, "31 镜", satin.ToneAccent},
		{"待审核", 0.10, "13 镜", satin.ToneWarning},
		{"已暂停", 0.04, "5 镜", satin.ToneNeutral},
	}
	activities := []struct {
		who, text, at string
	}{
		{"林知远", "更新了「候车厅 · 第一集」第 12 镜运镜备注", "8 分钟前"},
		{"陈默", "导出「雨夜站台预告片」24fps 预览版", "42 分钟前"},
		{"苏晚晴", "提交 4 个天台补拍分镜等待审核", "2 小时前"},
	}

	return ui.Box(c).Fill().Background(tok.Canvas).Children(func() {
		satin.ScrollArea(c, func() {
			ui.Column(c).FillWidth().Padding(24, 28).Gap(20).Children(func() {
				ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
					satin.H2(c, "项目概览")
					satin.Segmented(c, &st.Range, "本周", "本月", "本季")
				})

				// 4 指标一排（无卡片套卡片、无彩色装饰图标）
				satin.Grid(c, 4, 12, func() {
					for i, k := range kpis {
						item := k
						satin.Card(c, satin.CardOptions{Padding: 14}, func() {
							ui.Column(c).Gap(6).Children(func() {
								satin.Caption(c, item.label)
								ui.Row(c).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
									fmtStr := "%.0f"
									if item.val != float64(int(item.val)) {
										fmtStr = "%.1fs"
									}
									satin.NumFlow(c, fmt.Sprintf("kpi-%d-%d", st.Range, i), item.val, fmtStr, 22)
									satin.Badge(c, item.delta, satin.BadgeOptions{Tone: item.tone})
								})
							})
						})
					}
				})

				satin.Grid(c, 2, 16, func() {
					// 状态分布（语义色状态条）
					satin.Card(c, satin.CardOptions{Title: "镜头状态分布"}, func() {
						ui.Column(c).Gap(12).Children(func() {
							for _, b := range bars {
								ui.Column(c).Gap(5).Children(func() {
									ui.Row(c).FillWidth().Justify(ui.SpaceBetween).Children(func() {
										ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
											satin.Dot(c, b.tone)
											satin.Secondary(c, b.label)
										})
										satin.Caption(c, b.count)
									})
									satin.Progress(c, b.ratio, satin.ProgressOptions{Tone: b.tone, Height: 6})
								})
							}
						})
					})

					// 最近动态（全部使用 C 方向预设头像，严禁文字头像）
					satin.Card(c, satin.CardOptions{Title: "最近动态"}, func() {
						ui.Column(c).Gap(12).Children(func() {
							for _, a := range activities {
								ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
									avatars.View(c, avatars.Options{Seed: a.who, Size: 28})
									ui.Column(c).Grow(1).Shrink(1).Gap(2).Children(func() {
										satin.Body(c, a.who+" "+a.text)
										satin.Micro(c, a.at)
									})
								})
							}
						})
					})
				})
			})
		}).Fill()
	})
}

// ============================================================================
// 5. AI 对话配方
// ============================================================================

type ChatRecipeState struct {
	Chat     chat.State
	Messages []chat.Message
}

func NewChatRecipeState() *ChatRecipeState {
	return &ChatRecipeState{
		Chat: chat.State{ModelID: "fine"},
		Messages: []chat.Message{
			{ID: "m1", Role: chat.RoleUser, Content: "把雨夜站台开场拆成 3 个镜头，控制总时长在 12 秒内。"},
			{ID: "m2", Role: chat.RoleAssistant, Content: "建议按景别递进分配 12 秒：\n\n1. **远景 · 4s**：列车尾灯掠过湿润站台，雨丝在顶棚灯光下显形。\n2. **中景 · 4s**：主角收伞停在时刻表下，轻微抬头。\n3. **特写 · 4s**：翻转牌跳动落定，车次时间定格。"},
		},
	}
}

func ChatRecipeView(c *ui.Context, st *ChatRecipeState) ui.Element {
	return chat.View(c, &st.Chat, st.Messages, chat.Options{
		Title:        "分镜助手",
		ContextLabel: "候车厅 · 第 1 集",
		Models: []chat.ModelOption{
			{ID: "fast", Label: "分镜模型 · 快速", Short: "快速"},
			{ID: "fine", Label: "分镜模型 · 精细", Short: "精细"},
		},
		EmptyTitle:   "候车厅 · 第 1 集",
		EmptyContext: "上次停在雨夜站台镜头",
		OnNewChat:    func() { st.Messages = nil },
		OnSend: func(text string, atts []chat.Attachment) {
			st.Messages = append(st.Messages,
				chat.Message{ID: fmt.Sprintf("u-%d", len(st.Messages)), Role: chat.RoleUser, Content: text, Attachments: atts},
				chat.Message{ID: fmt.Sprintf("a-%d", len(st.Messages)), Role: chat.RoleAssistant, Content: "已记录镜头调整意见，并同步更新时长估算。"},
			)
		},
	})
}

// ============================================================================
// 6. 产品落地页（桌面克制版）
// ============================================================================

func LandingView(c *ui.Context, onStart func()) ui.Element {
	tok := theme.Of(c)
	features := []struct {
		ic    icons.Def
		title string
		desc  string
	}{
		{icons.FileText, "剧本直出镜头表", "按场次自动拆解景别、时长与运镜备注。"},
		{icons.Layers, "统一风格资产", "角色设定、色调与构图比例在全剧保持一致。"},
		{icons.Download, "一键导出交付", "直接输出 24fps 预览视频与制片 PDF 清单。"},
	}
	return ui.Box(c).Fill().Background(tok.Canvas).Children(func() {
		satin.ScrollArea(c, func() {
			ui.Column(c).FillWidth().AlignItems(ui.Center).Padding(28, 24).Children(func() {
				ui.Column(c).MaxWidth(920).FillWidth().Gap(32).Children(func() {
				// 极简顶栏
				ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
					ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
						icons.View(c, icons.Clapperboard, 18, tok.TextPrimary)
						satin.H3(c, "镜序")
					})
					ui.Row(c).AlignItems(ui.Center).Gap(16).Children(func() {
						satin.Link(c, "功能", func() {})
						satin.Link(c, "模板", func() {})
						satin.Button(c, "开始创作", satin.ButtonOptions{Variant: satin.ButtonPrimary, Size: satin.SizeSM, OnClick: onStart})
					})
				})

				// 首屏主体（黑白灰克制层级）
				ui.Column(c).Center().Gap(14).Padding(24, 0).Children(func() {
					satin.Display(c, "从剧本到分镜，让想象先一步成像。")
					satin.Secondary(c, "为导演与分镜师打造的本地原生工作台，离线可用、零延迟预览。")
					ui.Row(c).AlignItems(ui.Center).Gap(12).Margin(8, 0, 0, 0).Children(func() {
						satin.Button(c, "新建第一份分镜", satin.ButtonOptions{Variant: satin.ButtonPrimary, Size: satin.SizeLG, OnClick: onStart})
						satin.Button(c, "查看示例工程", satin.ButtonOptions{Variant: satin.ButtonOutline, Size: satin.SizeLG})
					})
				})

				// 三栏卖点（0 彩色装饰、单色线性图标）
				satin.Grid(c, 3, 16, func() {
					for _, f := range features {
						item := f
						satin.Card(c, satin.CardOptions{}, func() {
							ui.Column(c).Gap(8).Children(func() {
								icons.View(c, item.ic, 18, tok.TextPrimary)
								satin.H3(c, item.title)
								satin.Secondary(c, item.desc)
							})
						})
					}
				})
				})
			})
		}).Fill()
	})
}

// ============================================================================
// 7. 确认订单页
// ============================================================================

type OrderState struct {
	ColorIdx int // 0=暖瓷白 1=曜石黑 2=雾灰
	Qty      float64
	Note     string
	Submitted bool
}

func NewOrderState() *OrderState {
	return &OrderState{Qty: 1}
}

func OrderView(c *ui.Context, st *OrderState) ui.Element {
	tok := theme.Of(c)
	unitPrice := 189.0
	discount := 20.0
	total := max(0, unitPrice*st.Qty-discount)

	return ui.Box(c).Fill().Background(tok.Canvas).Center().Padding(24).Children(func() {
		ui.Column(c).
			Width(440).
			MaxWidthPercent(96).
			Radius(tok.Radii.XL).
			Background(tok.Raised).
			Border(1, tok.CardLine).
			Clip().
			Children(func() {
				ui.Column(c).Padding(20).Gap(16).Children(func() {
					satin.H3(c, "确认订单")
					ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
						ui.Column(c).Gap(2).Children(func() {
							satin.Body(c, "折叠护眼台灯 · USB-C")
							satin.Caption(c, "三档色温，金属转轴")
						})
						satin.Mono(c, fmt.Sprintf("¥%.2f", unitPrice))
					})
					satin.Divider(c)
					ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
						satin.Secondary(c, "颜色规格")
						satin.Segmented(c, &st.ColorIdx, "暖瓷白", "曜石黑", "雾灰")
					})
					ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
						satin.Secondary(c, "购买数量")
						satin.NumberInput(c, &st.Qty, satin.NumberOptions{Min: 1, Max: 20})
					})
					satin.Field(c, satin.FieldOptions{Label: "订单备注"}, func() {
						satin.Input(c, &st.Note, satin.InputOptions{Placeholder: "选填，如配送时段偏好"})
					})
					satin.Divider(c)
					ui.Row(c).FillWidth().Justify(ui.SpaceBetween).Children(func() {
						satin.Caption(c, "满减优惠")
						ui.Textf(c, "-¥%.2f", discount).FontSize(tok.Type.Caption).FontFeatures("tnum").TextColor(tok.SuccessText())
					})
				})
				// 贴底结算操作栏
				ui.Row(c).
					FillWidth().
					AlignItems(ui.Center).
					Justify(ui.SpaceBetween).
					Padding(14, 20).
					Background(tok.Canvas).
					BorderWidth(1, 0, 0, 0).
					BorderColor(tok.LineSubtle).
					Children(func() {
						ui.Row(c).AlignItems(ui.Baseline).Gap(4).Children(func() {
							satin.Caption(c, "合计")
							satin.NumFlow(c, "order-total", total, "¥%.2f", 20)
						})
						lbl := "提交订单"
						if st.Submitted {
							lbl = "已提交"
						}
						satin.Button(c, lbl, satin.ButtonOptions{
							Variant:  satin.ButtonPrimary,
							Disabled: st.Submitted,
							OnClick:  func() { st.Submitted = true },
						})
					})
			})
	})
}

// ============================================================================
// 8. 新建项目分步向导
// ============================================================================

type WizardState struct {
	Step        int // 0=基本信息 1=导入剧本 2=画幅设置
	ProjectName string
	Kind        string
	ScriptText  string
	Ratio       int
	Done        bool
}

func NewWizardState() *WizardState {
	return &WizardState{Kind: "短片"}
}

func WizardView(c *ui.Context, st *WizardState) ui.Element {
	tok := theme.Of(c)
	steps := []string{"1. 基本信息", "2. 导入剧本", "3. 完成确认"}

	return ui.Box(c).Fill().Background(tok.Canvas).Center().Padding(24).Children(func() {
		ui.Column(c).
			Width(560).
			MaxWidthPercent(96).
			Radius(tok.Radii.XL).
			Background(tok.Raised).
			Border(1, tok.CardLine).
			Padding(24).
			Gap(20).
			Children(func() {
				satin.H2(c, "新建分镜项目")

				// 水平三步进度条
				ui.Row(c).FillWidth().Gap(8).Children(func() {
					for i, lbl := range steps {
						active := i <= st.Step
						col := tok.Sunken
						fg := tok.TextTertiary
						if active {
							col = tok.Accent
							fg = tok.TextPrimary
						}
						ui.Column(c).Grow(1).Gap(6).Children(func() {
							ui.Box(c).FillWidth().Height(3).Radius(2).Background(col)
							ui.Text(c, lbl).FontSize(tok.Type.Caption).FontWeight(500).TextColor(fg).SingleLine()
						})
					}
				})

				// 步骤表单区
				switch st.Step {
				case 0:
					satin.Field(c, satin.FieldOptions{Label: "项目名称", Required: true}, func() {
						satin.Input(c, &st.ProjectName, satin.InputOptions{Placeholder: "例如：候车厅"})
					})
					satin.Field(c, satin.FieldOptions{Label: "项目类型"}, func() {
						ui.Row(c).Gap(16).Children(func() {
							satin.Radio(c, &st.Kind, "短片", "短片")
							satin.Radio(c, &st.Kind, "动画", "动画")
							satin.Radio(c, &st.Kind, "广告", "广告")
						})
					})
				case 1:
					satin.Field(c, satin.FieldOptions{Label: "场次剧本"}, func() {
						satin.TextArea(c, &st.ScriptText, satin.TextAreaOptions{Placeholder: "粘贴或输入首场文字", MinHeight: 110})
					})
				default:
					satin.Field(c, satin.FieldOptions{Label: "默认画幅"}, func() {
						satin.Segmented(c, &st.Ratio, "16:9", "9:16", "2.39:1")
					})
					satin.Banner(c, satin.BannerOptions{
						Tone:    satin.ToneSuccess,
						Title:   "配置已就绪",
						Message: fmt.Sprintf("项目「%s」（%s）将在本地目录创建。", orDefault(st.ProjectName, "未命名项目"), st.Kind),
					})
				}

				// 底部导航按钮
				ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
					if st.Step > 0 {
						satin.Button(c, "上一步", satin.ButtonOptions{
							Variant: satin.ButtonOutline,
							OnClick: func() { st.Step-- },
						})
					} else {
						ui.Box(c)
					}
					if st.Step < 2 {
						satin.Button(c, "下一步", satin.ButtonOptions{
							Variant: satin.ButtonPrimary,
							EndIcon: icons.ArrowRight,
							OnClick: func() { st.Step++ },
						})
					} else {
						satin.Button(c, "创建项目", satin.ButtonOptions{
							Variant: satin.ButtonPrimary,
							Icon:    icons.Check,
							OnClick: func() { st.Done = true },
						})
					}
				})
			})
	})
}

func orDefault(s, d string) string {
	if strings.TrimSpace(s) == "" {
		return d
	}
	return s
}
