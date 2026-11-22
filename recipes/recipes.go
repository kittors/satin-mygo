// Package recipes 提供 8 份完整桌面原生页面配方（逐像素对齐 Web 端 8 份设计配方）：
//   1. 后台项目列表（AdminTable）
//   2. 设置页（Settings）
//   3. 登录页（Auth）
//   4. 仪表盘（Dashboard）
//   5. AI 对话（Chat）
//   6. 产品落地页（Landing）
//   7. 确认订单（Order）
//   8. 新建项目向导（Wizard）
//
// 全部页面严格通过「AI 味七个根源」核验：0 文字头像、0 英文装饰眉题、0 废话说明、语义色克制、深浅双色。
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
// 1. 后台项目列表（对齐 Web recipe-admin-table）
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
	Filter int // 0=全部 1=进行中 2=已完成 3=失败
	Page   int
	Grid   table.State
	Items  []AdminItem
}

func NewAdminState() *AdminState {
	return &AdminState{
		Nav:  "projects",
		Page: 1,
		Items: []AdminItem{
			{ID: "P01", Name: "雨夜车站", Owner: "林夏", Shots: 48, Updated: "3 分钟前", Status: "已完成", Tone: satin.ToneSuccess},
			{ID: "P02", Name: "海边的第七天", Owner: "周屿", Shots: 32, Updated: "1 小时前", Status: "生成中", Tone: satin.ToneNeutral},
			{ID: "P03", Name: "长夜", Owner: "许诺", Shots: 20, Updated: "昨天", Status: "失败", Tone: satin.ToneDanger},
			{ID: "P04", Name: "候车厅 · 第一集", Owner: "林知远", Shots: 44, Updated: "昨天 19:05", Status: "进行中", Tone: satin.ToneAccent},
			{ID: "P05", Name: "旧城电车转场", Owner: "陈默", Shots: 28, Updated: "11-18", Status: "待审核", Tone: satin.ToneWarning},
			{ID: "P06", Name: "片尾字幕分镜", Owner: "陆川", Shots: 14, Updated: "11-15", Status: "已暂停", Tone: satin.ToneNeutral},
		},
	}
}

func AdminTableView(c *ui.Context, st *AdminState) ui.Element {
	tok := theme.Of(c)
	sections := []satin.SidebarSectionDef{
		{
			Items: []satin.SidebarItemDef{
				{ID: "projects", Label: "全部项目", Icon: icons.LayoutGrid},
				{ID: "assets", Label: "素材库", Icon: icons.Image},
				{ID: "tasks", Label: "任务", Icon: icons.Clock, Badge: "3"},
				{ID: "team", Label: "团队", Icon: icons.Users},
			},
		},
	}

	q := strings.ToLower(strings.TrimSpace(st.Query))
	filtered := make([]AdminItem, 0, len(st.Items))
	for _, it := range st.Items {
		if st.Filter == 1 && it.Status != "进行中" && it.Status != "生成中" {
			continue
		}
		if st.Filter == 2 && it.Status != "已完成" {
			continue
		}
		if st.Filter == 3 && it.Status != "失败" {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(it.Name+it.Owner), q) {
			continue
		}
		filtered = append(filtered, it)
	}

	cols := []table.Column[AdminItem]{
		{
			ID: "name", Title: "项目", Sortable: true,
			Less: func(a, b AdminItem) bool { return a.Name < b.Name },
			Render: func(c *ui.Context, r AdminItem, _ int) {
				ui.Text(c, r.Name).FontSize(tok.Type.Small).FontWeight(500).TextColor(tok.TextPrimary).SingleLine()
			},
		},
		{
			ID: "owner", Title: "负责人", Width: 140,
			Render: func(c *ui.Context, r AdminItem, _ int) {
				ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
					avatars.View(c, avatars.Options{Seed: r.Owner, Size: 24})
					satin.Secondary(c, r.Owner).SingleLine()
				})
			},
		},
		{
			ID: "status", Title: "状态", Width: 112,
			Render: func(c *ui.Context, r AdminItem, _ int) {
				satin.Badge(c, r.Status, satin.BadgeOptions{Tone: r.Tone, Dot: true})
			},
		},
		{
			ID: "shots", Title: "镜头", Width: 84, Numeric: true, Sortable: true,
			Less:   func(a, b AdminItem) bool { return a.Shots < b.Shots },
			Render: func(c *ui.Context, r AdminItem, _ int) { satin.Mono(c, fmt.Sprint(r.Shots)).SingleLine() },
		},
		{
			ID: "updated", Title: "更新", Width: 108, Align: ui.End,
			Render: func(c *ui.Context, r AdminItem, _ int) { satin.Caption(c, r.Updated).SingleLine() },
		},
		{
			ID: "acts", Title: "", Width: 40, Align: ui.End,
			Render: func(c *ui.Context, _ AdminItem, _ int) {
				satin.IconButton(c, icons.Ellipsis, "更多操作", satin.IconButtonOptions{Size: satin.SizeSM})
			},
		},
	}

	return ui.Row(c).Fill().Background(tok.Canvas).Children(func() {
		satin.Sidebar(c, 220, &st.Nav, sections, func() {
			ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Box(c).Size(20, 20).Radius(6).Background(tok.Accent).Shrink(0)
				ui.Text(c, "分镜工作台").FontSize(tok.Type.Body).FontWeight(600).TextColor(tok.TextPrimary).SingleLine()
			})
		}, func() {
			ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
				icons.View(c, icons.Settings, 16, tok.TextSecondary)
				satin.Secondary(c, "设置").SingleLine()
			})
		})

		satin.ScrollArea(c, func() {
			ui.Column(c).FillWidth().Padding(28, 36).Gap(20).Children(func() {
				// 页头：标题 + 副标题在左，次要「导出」+ 主操作「新建项目」在右
				ui.Row(c).FillWidth().AlignItems(ui.End).Justify(ui.SpaceBetween).Gap(16).Children(func() {
					ui.Column(c).Gap(4).Children(func() {
						satin.H1(c, "全部项目")
						satin.Caption(c, "共 128 个项目，本周新增 6 个")
					})
					ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
						satin.Button(c, "导出", satin.ButtonOptions{Variant: satin.ButtonOutline, Icon: icons.Download})
						satin.Button(c, "新建项目", satin.ButtonOptions{Variant: satin.ButtonPrimary, Icon: icons.Plus})
					})
				})

				// 工具条：左 240px 胶囊搜索框紧邻胶囊状态分段筛选（对齐 Web .sn-filters）
				ui.Row(c).FillWidth().Wrap().AlignItems(ui.Center).Gap(12).Children(func() {
					ui.Box(c).Width(240).Children(func() {
						satin.SearchInput(c, &st.Query, "搜索项目或负责人")
					})
					satin.Segmented(c, &st.Filter, "全部", "进行中", "已完成", "失败")
				})

				// 自适应高度、0 竖线、1px 行横线表格
				table.SimpleTable(c, cols, filtered, table.Options[AdminItem]{
					Key: func(r AdminItem) string { return r.ID },
					OnClear: func() {
						st.Query = ""
						st.Filter = 0
					},
				}, &st.Grid)

				// 底部右对齐正圆分页器
				ui.Row(c).FillWidth().Justify(ui.End).Children(func() {
					satin.Pagination(c, &st.Page, 7)
				})
			})
		}).Grow(1).FillHeight()
	})
}

// ============================================================================
// 2. 设置页（对齐 Web recipe-settings：760px 窄栏、左标题右字段节奏）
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
			ui.Column(c).FillWidth().AlignItems(ui.Center).Padding(32, 24).Children(func() {
				ui.Column(c).MaxWidth(720).FillWidth().Gap(20).Children(func() {
					ui.Column(c).Gap(4).Children(func() {
						satin.H1(c, "偏好设置")
						satin.Caption(c, "管理账号信息与默认分镜工作台选项")
					})

					satin.Card(c, satin.CardOptions{Title: "个人资料", Padding: 20}, func() {
						ui.Column(c).Gap(16).Children(func() {
							ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
								avatars.View(c, avatars.Options{Seed: st.DisplayName, Size: 44})
								ui.Column(c).Gap(2).Children(func() {
									ui.Text(c, st.DisplayName).FontSize(tok.Type.Body).FontWeight(500).TextColor(tok.TextPrimary).SingleLine()
									satin.Caption(c, st.Email)
								})
							})
							satin.Grid(c, 2, 16, func() {
								satin.Field(c, satin.FieldOptions{Label: "显示名称"}, func() {
									satin.Input(c, &st.DisplayName)
								})
								satin.Field(c, satin.FieldOptions{Label: "工作邮箱"}, func() {
									satin.Input(c, &st.Email)
								})
							})
						})
					})

					satin.Card(c, satin.CardOptions{Title: "默认创作参数", Padding: 20}, func() {
						ui.Column(c).Gap(16).Children(func() {
							ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(16).Children(func() {
								ui.Column(c).Gap(2).Children(func() {
									ui.Text(c, "默认画幅比例").FontSize(tok.Type.Small).FontWeight(500).TextColor(tok.TextPrimary).SingleLine()
									satin.Caption(c, "新建分镜工程时自动采用")
								})
								satin.Segmented(c, &st.Ratio, "16:9", "9:16", "2.39:1")
							})
							satin.Divider(c)
							ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(16).Children(func() {
								ui.Column(c).Gap(2).Children(func() {
									ui.Text(c, "自动本地归档").FontSize(tok.Type.Small).FontWeight(500).TextColor(tok.TextPrimary).SingleLine()
									satin.Caption(c, "每 10 分钟保存增量快照")
								})
								satin.Switch(c, &st.AutoBackup, "")
							})
							satin.Divider(c)
							ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(16).Children(func() {
								ui.Column(c).Gap(2).Children(func() {
									ui.Text(c, "导出完成通知").FontSize(tok.Type.Small).FontWeight(500).TextColor(tok.TextPrimary).SingleLine()
									satin.Caption(c, "长视频渲染完毕时发送系统提醒")
								})
								satin.Switch(c, &st.NotifyDone, "")
							})
						})
					})

					satin.Card(c, satin.CardOptions{Title: "危险区域", Padding: 20}, func() {
						ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(16).Children(func() {
							ui.Column(c).Gap(2).Children(func() {
								ui.Text(c, "清空本地缓存").FontSize(tok.Type.Small).FontWeight(500).TextColor(tok.TextPrimary).SingleLine()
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
// 3. 登录页（对齐 Web shell.css .sn-auth：400px 卡片、32px 内边距、胶囊控件）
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
			Width(400).
			MaxWidthPercent(94).
			Padding(32).
			Gap(20).
			Radius(tok.Radii.LG).
			Background(tok.Raised).
			Border(1, tok.LineSubtle).
			Children(func() {
				ui.Column(c).Gap(4).Children(func() {
					satin.H1(c, "登录镜序")
					satin.Caption(c, "使用工作邮箱继续")
				})
				ui.Column(c).Gap(16).Children(func() {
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
						satin.TextButton(c, "忘记密码", satin.TextButtonOptions{Quiet: true, OnClick: func() {}})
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
	})
}

// ============================================================================
// 4. 仪表盘（逐像素对齐 Web recipe-dashboard：单张大卡 4 列指标 + 2:1 下栏）
// ============================================================================

type DashboardState struct {
	Range int // 0=本周 1=本月 2=全年
}

func DashboardView(c *ui.Context, st *DashboardState) ui.Element {
	tok := theme.Of(c)
	stats := []satin.StatItem{
		{Label: "生成的镜头", Value: "1,284", Delta: "比上周 +12%", Tone: satin.ToneSuccess},
		{Label: "完成的项目", Value: "36", Delta: "比上周 +4", Tone: satin.ToneNeutral},
		{Label: "平均生成时长", Value: "2 分 18 秒", Delta: "比上周慢 9 秒", Tone: satin.ToneDanger},
		{Label: "本月用量", Value: "68%", Delta: "还剩 3,200 次", Tone: satin.ToneNeutral},
	}
	bars := []struct {
		label string
		ratio float32
		count string
		tone  satin.Tone
	}{
		{"已完成", 0.45, "58", satin.ToneSuccess},
		{"生成中", 0.24, "31", satin.ToneAccent},
		{"待审核", 0.21, "27", satin.ToneWarning},
		{"失败", 0.09, "12", satin.ToneDanger},
	}
	activities := []struct {
		who, text, at string
	}{
		{"林夏", "完成了「雨夜车站」", "3 分钟前"},
		{"周屿", "上传了 12 张素材", "1 小时前"},
		{"许诺", "重新生成了「长夜」的第 12 个镜头", "昨天 18:40"},
		{"陈默", "加入了团队", "11 月 18 日"},
	}

	return ui.Box(c).Fill().Background(tok.Canvas).Children(func() {
		satin.ScrollArea(c, func() {
			ui.Column(c).FillWidth().AlignItems(ui.Center).Padding(32, 36).Children(func() {
				ui.Column(c).MaxWidth(1120).FillWidth().Gap(20).Children(func() {
					// 页头：标题与日期在左，胶囊时间分段在右
					ui.Row(c).FillWidth().AlignItems(ui.End).Justify(ui.SpaceBetween).Children(func() {
						ui.Column(c).Gap(4).Children(func() {
							satin.H1(c, "概览")
							satin.Caption(c, "11 月 14 日 – 11 月 20 日")
						})
						satin.Segmented(c, &st.Range, "本周", "本月", "全年")
					})

					// 顶部 4 项指标合在一张大白卡内自然分列（0 碎片小卡、0 花胶囊）
					satin.StatGroup(c, stats)

					// 下方 2:1 非对称两栏（对齐 Web .sn-with-aside：左状态分布宽、右最近动态 320px）
					ui.Row(c).FillWidth().AlignItems(ui.Start).Gap(20).Children(func() {
						satin.Card(c, satin.CardOptions{
							Title:    "各状态的项目",
							Subtitle: "共 128 个",
							Padding:  20,
							Action: func() {
								satin.TextButton(c, "全部项目", satin.TextButtonOptions{OnClick: func() {}})
							},
						}, func() {
							ui.Column(c).Gap(16).Children(func() {
								for _, b := range bars {
									ui.Column(c).Gap(6).Children(func() {
										ui.Row(c).FillWidth().Justify(ui.SpaceBetween).Children(func() {
											ui.Text(c, b.label).FontSize(tok.Type.Small).TextColor(tok.TextPrimary).SingleLine()
											ui.Text(c, b.count).FontSize(tok.Type.Small).FontFeatures("tnum").TextColor(tok.TextSecondary).SingleLine()
										})
										satin.Progress(c, b.ratio, satin.ProgressOptions{Tone: b.tone, Height: 4})
									})
								}
							})
						}).Grow(1).Shrink(1)

						satin.Card(c, satin.CardOptions{Title: "最近动态", Padding: 20}, func() {
							ui.Column(c).Gap(14).Children(func() {
								for _, a := range activities {
									ui.Row(c).AlignItems(ui.Start).Gap(10).Children(func() {
										avatars.View(c, avatars.Options{Seed: a.who, Size: 28})
										ui.Column(c).Grow(1).Shrink(1).Gap(2).Children(func() {
											ui.Text(c, a.who+a.text).FontSize(tok.Type.Small).TextColor(tok.TextPrimary)
											satin.Caption(c, a.at)
										})
									})
								}
							})
						}).Width(340).Shrink(0)
					})
				})
			})
		}).Fill()
	})
}

// ============================================================================
// 5. AI 对话配方（居中 760px 消息流 + 居中 24px 大圆角输入卡片）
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
		EmptyTitle:   "有什么可以帮你？",
		EmptyContext: "上次停在雨夜站台镜头",
		OnSessions:   func() {},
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
// 6. 产品落地页（桌面克制版：顶栏无下划线 TextButton + 精致 28px 字阶）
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
				ui.Column(c).MaxWidth(920).FillWidth().Gap(36).Children(func() {
					// 极简顶栏（导航文字采用无下划线 TextButton，绝不挂下划线）
					ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
						ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
							ui.Box(c).Size(20, 20).Radius(6).Background(tok.Accent).Shrink(0)
							satin.H3(c, "镜序")
						})
						ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
							satin.TextButton(c, "功能", satin.TextButtonOptions{Quiet: true, OnClick: func() {}})
							satin.TextButton(c, "模板", satin.TextButtonOptions{Quiet: true, OnClick: func() {}})
							satin.Button(c, "开始创作", satin.ButtonOptions{Variant: satin.ButtonPrimary, Size: satin.SizeSM, OnClick: onStart})
						})
					})

					// 首屏主体（黑白灰克制层级）
					ui.Column(c).Center().Gap(12).Padding(24, 0).Children(func() {
						satin.Display(c, "从剧本到分镜，让想象先一步成像。")
						satin.Secondary(c, "为导演与分镜师打造的本地原生工作台，离线可用、零延迟预览。")
						ui.Row(c).AlignItems(ui.Center).Gap(10).Margin(12, 0, 0, 0).Children(func() {
							satin.Button(c, "新建第一份分镜", satin.ButtonOptions{Variant: satin.ButtonPrimary, Size: satin.SizeLG, OnClick: onStart})
							satin.Button(c, "查看示例工程", satin.ButtonOptions{Variant: satin.ButtonOutline, Size: satin.SizeLG})
						})
					})

					// 三栏卖点（0 彩色装饰、单色线性图标）
					satin.Grid(c, 3, 16, func() {
						for _, f := range features {
							item := f
							satin.Card(c, satin.CardOptions{Padding: 20}, func() {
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
// 7. 确认订单页（对齐 Web recipe-mobile-order：清晰分层卡片 + 全宽胶囊分段 + 实心单选）
// ============================================================================

type OrderState struct {
	ColorIdx  int // 0=暖白 1=冷白 2=木纹
	Qty       float64
	Note      string
	PayMethod string // wechat / alipay
	Submitted bool
}

func NewOrderState() *OrderState {
	return &OrderState{Qty: 1, PayMethod: "wechat"}
}

func OrderView(c *ui.Context, st *OrderState) ui.Element {
	tok := theme.Of(c)
	unitPrice := 189.0
	discount := 20.0
	total := max(0, unitPrice*st.Qty-discount)

	return ui.Box(c).Fill().Background(tok.Canvas).Children(func() {
		satin.ScrollArea(c, func() {
			ui.Column(c).FillWidth().AlignItems(ui.Center).Padding(24, 24, 40, 24).Children(func() {
				ui.Column(c).MaxWidth(620).FillWidth().Gap(14).Children(func() {
					// 返回 + 标题
					ui.Column(c).AlignItems(ui.Start).Gap(4).Children(func() {
						satin.TextButton(c, "购物车", satin.TextButtonOptions{Icon: icons.ChevronLeft, Quiet: true, OnClick: func() {}})
						satin.H1(c, "确认订单")
					})

					// 1. 地址卡
					satin.Card(c, satin.CardOptions{Padding: 14}, func() {
						ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(12).Children(func() {
							ui.Box(c).Size(28, 28).Radius(tok.Radii.SM).Background(tok.FillSubtle).Center().Shrink(0).Children(func() {
								icons.View(c, icons.MapPin, 15, tok.TextSecondary)
							})
							ui.Column(c).Grow(1).Shrink(1).Gap(2).Children(func() {
								ui.Text(c, "林夏 138 0000 1234").FontSize(tok.Type.Small).FontWeight(500).TextColor(tok.TextPrimary).SingleLine()
								satin.Caption(c, "上海市徐汇区漕溪北路 88 号 12 楼")
							})
							icons.View(c, icons.ChevronRight, 15, tok.TextTertiary)
						})
					})

					// 2. 商品与规格卡（全宽胶囊分段 + 带单位胶囊步进器）
					satin.Card(c, satin.CardOptions{Padding: 20}, func() {
						ui.Column(c).Gap(16).Children(func() {
							ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(12).Children(func() {
								ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
									ui.Box(c).Size(52, 52).Radius(tok.Radii.MD).Background(tok.Sunken).Center().Shrink(0).Children(func() {
										icons.View(c, icons.Sun, 20, tok.TextSecondary)
									})
									ui.Column(c).Gap(2).Children(func() {
										ui.Text(c, "折叠台灯").FontSize(tok.Type.Body).FontWeight(500).TextColor(tok.TextPrimary).SingleLine()
										satin.Caption(c, "三档亮度 · USB-C 充电")
									})
								})
								ui.Textf(c, "¥%.2f", unitPrice).FontSize(tok.Type.Body).FontWeight(600).FontFeatures("tnum").TextColor(tok.TextPrimary).SingleLine()
							})
							satin.Field(c, satin.FieldOptions{Label: "颜色"}, func() {
								satin.SegmentedFull(c, &st.ColorIdx, "暖白", "冷白", "木纹")
							})
							ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
								ui.Text(c, "数量").FontSize(tok.Type.Small).TextColor(tok.TextPrimary).SingleLine()
								satin.NumberInput(c, &st.Qty, satin.NumberOptions{Min: 1, Max: 20, Unit: "件"})
							})
						})
					})

					// 3. 配送与优惠券
					satin.Card(c, satin.CardOptions{Padding: 14}, func() {
						ui.Column(c).Gap(12).Children(func() {
							ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
								ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
									ui.Box(c).Size(28, 28).Radius(tok.Radii.SM).Background(tok.FillSubtle).Center().Shrink(0).Children(func() {
										icons.View(c, icons.Clock, 15, tok.TextSecondary)
									})
									ui.Text(c, "配送时间").FontSize(tok.Type.Small).FontWeight(500).TextColor(tok.TextPrimary).SingleLine()
								})
								ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
									satin.Caption(c, "明天 9:00–12:00")
									icons.View(c, icons.ChevronRight, 14, tok.TextTertiary)
								})
							})
							satin.Divider(c)
							ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
								ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
									ui.Box(c).Size(28, 28).Radius(tok.Radii.SM).Background(tok.FillSubtle).Center().Shrink(0).Children(func() {
										icons.View(c, icons.Tag, 15, tok.TextSecondary)
									})
									ui.Text(c, "优惠券").FontSize(tok.Type.Small).FontWeight(500).TextColor(tok.TextPrimary).SingleLine()
								})
								ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
									satin.Caption(c, "满 150 减 20")
									icons.View(c, icons.ChevronRight, 14, tok.TextTertiary)
								})
							})
						})
					})

					// 4. 支付方式（对齐 Web 实心单选圆）
					satin.Card(c, satin.CardOptions{Padding: 14}, func() {
						ui.Column(c).Gap(12).Children(func() {
							ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
								ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
									ui.Box(c).Size(28, 28).Radius(tok.Radii.SM).Background(tok.FillSubtle).Center().Shrink(0).Children(func() {
										icons.View(c, icons.CreditCard, 15, tok.TextSecondary)
									})
									ui.Text(c, "微信支付").FontSize(tok.Type.Small).FontWeight(500).TextColor(tok.TextPrimary).SingleLine()
								})
								satin.Radio(c, &st.PayMethod, "wechat", "")
							})
							satin.Divider(c)
							ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
								ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
									ui.Box(c).Size(28, 28).Radius(tok.Radii.SM).Background(tok.FillSubtle).Center().Shrink(0).Children(func() {
										icons.View(c, icons.CreditCard, 15, tok.TextSecondary)
									})
									ui.Text(c, "支付宝").FontSize(tok.Type.Small).FontWeight(500).TextColor(tok.TextPrimary).SingleLine()
								})
								satin.Radio(c, &st.PayMethod, "alipay", "")
							})
						})
					})

					// 5. 金额明细卡
					satin.Card(c, satin.CardOptions{Padding: 16}, func() {
						ui.Column(c).Gap(8).Children(func() {
							ui.Row(c).FillWidth().Justify(ui.SpaceBetween).Children(func() {
								satin.Secondary(c, "商品")
								satin.Mono(c, fmt.Sprintf("¥%.2f", unitPrice*st.Qty))
							})
							ui.Row(c).FillWidth().Justify(ui.SpaceBetween).Children(func() {
								satin.Secondary(c, "运费")
								satin.Mono(c, "¥0.00")
							})
							ui.Row(c).FillWidth().Justify(ui.SpaceBetween).Children(func() {
								satin.Secondary(c, "优惠")
								ui.Textf(c, "-¥%.2f", discount).FontSize(tok.Type.Small).FontFeatures("tnum").TextColor(tok.SuccessText())
							})
						})
					})

					// 6. 底部结算行（无额外厚重底框，对齐 Web 宽屏 .sn-bottom-bar）
					ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Padding(6, 0).Children(func() {
						ui.Row(c).AlignItems(ui.Baseline).Gap(6).Children(func() {
							satin.Caption(c, "合计")
							satin.NumFlow(c, "order-total", total, "¥%.2f", 18)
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
		}).Fill()
	})
}

// ============================================================================
// 8. 新建项目分步向导（对齐 Web recipe-wizard：卡片外编号圆圈 Steps + 全宽胶囊分段）
// ============================================================================

type WizardState struct {
	Step        int // 0=基本信息 1=导入原文 2=生成设置
	SourceKind  int // 0=小说改编 1=原创剧本 2=空白项目
	ProjectName string
	ScriptText  string
	Ratio       int
	Done        bool
}

func NewWizardState() *WizardState {
	return &WizardState{Step: 1}
}

func WizardView(c *ui.Context, st *WizardState) ui.Element {
	tok := theme.Of(c)

	return ui.Box(c).Fill().Background(tok.Canvas).Children(func() {
		satin.ScrollArea(c, func() {
			ui.Column(c).FillWidth().AlignItems(ui.Center).Padding(32, 24).Children(func() {
				ui.Column(c).MaxWidth(640).FillWidth().Gap(20).Children(func() {
					// 返回 + 标题
					ui.Column(c).AlignItems(ui.Start).Gap(4).Children(func() {
						satin.TextButton(c, "全部项目", satin.TextButtonOptions{Icon: icons.ChevronLeft, Quiet: true, OnClick: func() {}})
						satin.H1(c, "新建项目")
					})

					// 标准编号圆圈步骤条（放在表单卡片上方，对齐 Web recipe-wizard）
					satin.Steps(c, st.Step, "基本信息", "导入原文", "生成设置")

					// 表单卡片
					satin.Card(c, satin.CardOptions{Padding: 24}, func() {
						ui.Column(c).Gap(20).Children(func() {
							switch st.Step {
							case 0:
								satin.Field(c, satin.FieldOptions{Label: "项目名称", Required: true}, func() {
									satin.Input(c, &st.ProjectName, satin.InputOptions{Placeholder: "例如：雨夜车站"})
								})
								satin.Field(c, satin.FieldOptions{Label: "从哪里开始"}, func() {
									satin.SegmentedFull(c, &st.SourceKind, "小说改编", "原创剧本", "空白项目")
								})
							case 1:
								satin.Field(c, satin.FieldOptions{Label: "从哪里开始"}, func() {
									satin.SegmentedFull(c, &st.SourceKind, "小说改编", "原创剧本", "空白项目")
								})
								satin.Field(c, satin.FieldOptions{Label: "粘贴原文", Hint: "最多 2 万字；更长的分几集导入。"}, func() {
									satin.TextArea(c, &st.ScriptText, satin.TextAreaOptions{Placeholder: "把第一集的原文贴在这里", MinHeight: 120})
								})
							default:
								satin.Field(c, satin.FieldOptions{Label: "默认画幅"}, func() {
									satin.SegmentedFull(c, &st.Ratio, "16:9", "9:16", "2.39:1")
								})
								satin.Banner(c, satin.BannerOptions{
									Tone:    satin.ToneSuccess,
									Title:   "配置已就绪",
									Message: fmt.Sprintf("项目「%s」将在本地目录创建。", orDefault(st.ProjectName, "未命名项目")),
								})
							}

							// 底部导航按钮（左幽灵「← 上一步」，右主胶囊「下一步」）
							ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Margin(4, 0, 0, 0).Children(func() {
								if st.Step > 0 {
									satin.Button(c, "上一步", satin.ButtonOptions{
										Variant: satin.ButtonGhost,
										Icon:    icons.ArrowLeft,
										OnClick: func() { st.Step-- },
									})
								} else {
									ui.Box(c)
								}
								if st.Step < 2 {
									satin.Button(c, "下一步", satin.ButtonOptions{
										Variant: satin.ButtonPrimary,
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
				})
			})
		}).Fill()
	})
}

func orDefault(s, d string) string {
	if strings.TrimSpace(s) == "" {
		return d
	}
	return s
}
