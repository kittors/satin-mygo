// Package recipes 提供 8 份完整桌面原生页面配方（逐像素对齐 Web 端 8 份设计配方）：
//  1. 后台项目列表（AdminTable）
//  2. 设置页（Settings）
//  3. 登录页（Auth）
//  4. 仪表盘（Dashboard）
//  5. AI 对话（Chat）
//  6. 产品落地页（Landing）
//  7. 确认订单（Order）
//  8. 新建项目向导（Wizard）
//
// 全部页面采用 MyGo 1.0 Retained Mode + Signals + style 类型化属性，
// 严格通过「AI 味七个根源」核验：0 文字头像、0 英文装饰眉题、0 废话说明、语义色克制、深浅双色。
package recipes

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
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
	Nav    *ui.Signal[string]
	Query  *ui.Signal[string]
	Filter *ui.Signal[int] // 0=全部 1=进行中 2=已完成 3=失败
	Page   *ui.Signal[int]
	Grid   *table.State
	Items  *ui.Signal[[]AdminItem]
}

func NewAdminState() *AdminState {
	return &AdminState{
		Nav:    ui.NewSignal("projects"),
		Query:  ui.NewSignal(""),
		Filter: ui.NewSignal(0),
		Page:   ui.NewSignal(1),
		Grid:   table.NewState(),
		Items: ui.NewSignalFunc([]AdminItem{
			{ID: "P01", Name: "雨夜车站", Owner: "林夏", Shots: 48, Updated: "3 分钟前", Status: "已完成", Tone: satin.ToneSuccess},
			{ID: "P02", Name: "海边的第七天", Owner: "周屿", Shots: 32, Updated: "1 小时前", Status: "生成中", Tone: satin.ToneNeutral},
			{ID: "P03", Name: "长夜", Owner: "许诺", Shots: 20, Updated: "昨天", Status: "失败", Tone: satin.ToneDanger},
			{ID: "P04", Name: "候车厅 · 第一集", Owner: "林知远", Shots: 44, Updated: "昨天 19:05", Status: "进行中", Tone: satin.ToneAccent},
			{ID: "P05", Name: "旧城电车转场", Owner: "陈默", Shots: 28, Updated: "11-18", Status: "待审核", Tone: satin.ToneWarning},
			{ID: "P06", Name: "片尾字幕分镜", Owner: "陆川", Shots: 14, Updated: "11-15", Status: "已暂停", Tone: satin.ToneNeutral},
		}, nil),
	}
}

func AdminTableView(st *AdminState) ui.Element {
	if st == nil {
		st = NewAdminState()
	}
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

	filtered := ui.NewMemoFunc(func() []AdminItem {
		q := strings.ToLower(strings.TrimSpace(st.Query.Get()))
		f := st.Filter.Get()
		items := st.Items.Get()
		out := make([]AdminItem, 0, len(items))
		for _, it := range items {
			if f == 1 && it.Status != "进行中" && it.Status != "生成中" {
				continue
			}
			if f == 2 && it.Status != "已完成" {
				continue
			}
			if f == 3 && it.Status != "失败" {
				continue
			}
			if q != "" && !strings.Contains(strings.ToLower(it.Name+it.Owner), q) {
				continue
			}
			out = append(out, it)
		}
		return out
	}, nil)

	cols := []table.Column[AdminItem]{
		{
			ID: "name", Title: "项目", Sortable: true,
			Less: func(a, b AdminItem) bool { return a.Name < b.Name },
			Render: func(r AdminItem, _ int) {
				ui.Text(r.Name).Style(
					s.FontWeight(500), s.SingleLine(true),
					theme.Style(func(tok *theme.Tokens) s.Attr {
						return s.Of(s.FontSize(tok.Type.Small), s.TextColor(tok.TextPrimary))
					}),
				)
			},
		},
		{
			ID: "owner", Title: "负责人", Width: 140,
			Render: func(r AdminItem, _ int) {
				ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
					avatars.View(avatars.Options{Seed: r.Owner, Size: 24})
					satin.Secondary(r.Owner).Style(s.SingleLine(true))
				})
			},
		},
		{
			ID: "status", Title: "状态", Width: 112,
			Render: func(r AdminItem, _ int) {
				satin.Badge(r.Status, satin.BadgeOptions{Tone: r.Tone, Dot: true})
			},
		},
		{
			ID: "shots", Title: "镜头", Width: 84, Numeric: true, Sortable: true,
			Less:   func(a, b AdminItem) bool { return a.Shots < b.Shots },
			Render: func(r AdminItem, _ int) { satin.Mono(fmt.Sprint(r.Shots)).Style(s.SingleLine(true)) },
		},
		{
			ID: "updated", Title: "更新", Width: 108, Align: s.End,
			Render: func(r AdminItem, _ int) { satin.Caption(r.Updated).Style(s.SingleLine(true)) },
		},
		{
			ID: "acts", Title: "", Width: 40, Align: s.End,
			Render: func(_ AdminItem, _ int) {
				satin.IconButton(icons.Ellipsis, "更多操作", satin.IconButtonOptions{Size: satin.SizeSM})
			},
		},
	}

	return ui.Row().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		theme.Style(func(tok *theme.Tokens) s.Attr { return s.Background(tok.Canvas) }),
	).Children(func() {
		satin.Sidebar(220, st.Nav, sections, func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Box().Style(
					s.Width(20), s.Height(20), s.Radius(6), s.NoShrink(true),
					theme.Style(func(tok *theme.Tokens) s.Attr { return s.Background(tok.Accent) }),
				)
				ui.Text("分镜工作台").Style(
					s.FontWeight(600), s.SingleLine(true),
					theme.Style(func(tok *theme.Tokens) s.Attr {
						return s.Of(s.FontSize(tok.Type.Body), s.TextColor(tok.TextPrimary))
					}),
				)
			})
		}, func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
				icons.View(icons.Settings, 16).Style(theme.Style(func(tok *theme.Tokens) s.Attr {
					return s.TextColor(tok.TextSecondary)
				}))
				satin.Secondary("设置").Style(s.SingleLine(true))
			})
		})

		satin.ScrollArea(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(28, 36), s.Gap(20)).Children(func() {
				// 页头：标题 + 副标题在左，次要「导出」+ 主操作「新建项目」在右
				ui.Row().Style(s.Width(s.Fill), s.Align(s.End), s.Justify(s.SpaceBetween), s.Gap(16)).Children(func() {
					ui.Column().Style(s.Gap(4)).Children(func() {
						satin.H1("全部项目")
						satin.Caption("共 128 个项目，本周新增 6 个")
					})
					ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
						satin.Button("导出", satin.ButtonOptions{Variant: satin.ButtonOutline, Icon: icons.Download})
						satin.Button("新建项目", satin.ButtonOptions{Variant: satin.ButtonPrimary, Icon: icons.Plus})
					})
				})

				// 工具条：左 240px 胶囊搜索框紧邻胶囊状态分段筛选（对齐 Web .sn-filters）
				ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Align(s.Center), s.Gap(12)).Children(func() {
					ui.Box().Style(s.Width(240)).Children(func() {
						satin.SearchInput(st.Query, "搜索项目或负责人")
					})
					satin.Segmented(st.Filter, "全部", "进行中", "已完成", "失败")
				})

				// 自适应高度、0 竖线、1px 行横线表格
				table.SimpleTable(cols, filtered, table.Options[AdminItem]{
					Key: func(r AdminItem) string { return r.ID },
					OnClear: func() {
						st.Query.Set("")
						st.Filter.Set(0)
					},
				}, st.Grid)

				// 底部右对齐正圆分页器
				ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
					satin.Pagination(st.Page, 7)
				})
			})
		}).Style(s.Grow(1), s.Height(s.Fill))
	})
}

// ============================================================================
// 2. 设置页（对齐 Web recipe-settings：760px 窄栏、左标题右字段节奏）
// ============================================================================

type SettingsState struct {
	DisplayName *ui.Signal[string]
	Email       *ui.Signal[string]
	Ratio       *ui.Signal[int] // 0=16:9 1=9:16 2=2.39:1
	AutoBackup  *ui.Signal[bool]
	NotifyDone  *ui.Signal[bool]
	ConfirmDel  *ui.Signal[bool]
}

func NewSettingsState() *SettingsState {
	return &SettingsState{
		DisplayName: ui.NewSignal("林知远"),
		Email:       ui.NewSignal("lin@jingxu.studio"),
		Ratio:       ui.NewSignal(0),
		AutoBackup:  ui.NewSignal(true),
		NotifyDone:  ui.NewSignal(true),
		ConfirmDel:  ui.NewSignal(false),
	}
}

func SettingsView(st *SettingsState) ui.Element {
	if st == nil {
		st = NewSettingsState()
	}
	return ui.Box().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		theme.Style(func(tok *theme.Tokens) s.Attr { return s.Background(tok.Canvas) }),
	).Children(func() {
		satin.ScrollArea(func() {
			ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(32, 24)).Children(func() {
				ui.Column().Style(s.MaxWidth(720), s.Width(s.Fill), s.Gap(20)).Children(func() {
					ui.Column().Style(s.Gap(4)).Children(func() {
						satin.H1("偏好设置")
						satin.Caption("管理账号信息与默认分镜工作台选项")
					})

					satin.Card(satin.CardOptions{Title: "个人资料", Padding: 20}, func() {
						ui.Column().Style(s.Gap(16)).Children(func() {
							ui.Row().Style(s.Align(s.Center), s.Gap(12)).Children(func() {
								ui.DynamicOn(st.DisplayName.Get, func(name string) {
									avatars.View(avatars.Options{Seed: name, Size: 44})
								})
								ui.Column().Style(s.Gap(2)).Children(func() {
									ui.Text(st.DisplayName).Style(
										s.FontWeight(500), s.SingleLine(true),
										theme.Style(func(tok *theme.Tokens) s.Attr {
											return s.Of(s.FontSize(tok.Type.Body), s.TextColor(tok.TextPrimary))
										}),
									)
									satin.Caption(st.Email)
								})
							})
							satin.Grid(2, 16, func() {
								satin.Field(satin.FieldOptions{Label: "显示名称"}, func() {
									satin.Input(st.DisplayName)
								})
								satin.Field(satin.FieldOptions{Label: "工作邮箱"}, func() {
									satin.Input(st.Email)
								})
							})
						})
					})

					satin.Card(satin.CardOptions{Title: "默认创作参数", Padding: 20}, func() {
						ui.Column().Style(s.Gap(16)).Children(func() {
							settingRow("默认画幅比例", "新建分镜工程时自动采用", func() {
								satin.Segmented(st.Ratio, "16:9", "9:16", "2.39:1")
							})
							satin.Divider()
							settingRow("自动本地归档", "每 10 分钟保存增量快照", func() {
								satin.Switch(st.AutoBackup, "")
							})
							satin.Divider()
							settingRow("导出完成通知", "长视频渲染完毕时发送系统提醒", func() {
								satin.Switch(st.NotifyDone, "")
							})
						})
					})

					satin.Card(satin.CardOptions{Title: "危险区域", Padding: 20}, func() {
						settingRow("清空本地缓存", "不会删除已保存的分镜项目", func() {
							satin.Button("清空缓存", satin.ButtonOptions{
								Variant: satin.ButtonDangerSoft,
								OnClick: func() { st.ConfirmDel.Set(true) },
							})
						})
					})
				})
			})
		}).Style(s.Width(s.Fill), s.Height(s.Fill))

		satin.Confirm(st.ConfirmDel, satin.ConfirmOptions{
			Title:        "确认清空本地缓存",
			Message:      "缩略图与临时渲染帧将在下次打开项目时重新生成。",
			ConfirmLabel: "清空",
			Danger:       true,
		})
	})
}

func settingRow(title, subtitle string, control func()) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(16)).Children(func() {
		ui.Column().Style(s.Gap(2)).Children(func() {
			ui.Text(title).Style(
				s.FontWeight(500), s.SingleLine(true),
				theme.Style(func(tok *theme.Tokens) s.Attr {
					return s.Of(s.FontSize(tok.Type.Small), s.TextColor(tok.TextPrimary))
				}),
			)
			satin.Caption(subtitle)
		})
		if control != nil {
			control()
		}
	})
}

// ============================================================================
// 3. 登录页（对齐 Web shell.css .sn-auth：400px 卡片、32px 内边距、胶囊控件）
// ============================================================================

type AuthState struct {
	Email    *ui.Signal[string]
	Password *ui.Signal[string]
	ShowPass *ui.Signal[bool]
	Remember *ui.Signal[bool]
	Error    *ui.Signal[string]
	SignedIn *ui.Signal[bool]
}

func NewAuthState(email ...string) *AuthState {
	em := ""
	if len(email) > 0 {
		em = email[0]
	}
	return &AuthState{
		Email:    ui.NewSignal(em),
		Password: ui.NewSignal(""),
		ShowPass: ui.NewSignal(false),
		Remember: ui.NewSignal(false),
		Error:    ui.NewSignal(""),
		SignedIn: ui.NewSignal(false),
	}
}

func AuthView(st *AuthState) ui.Element {
	if st == nil {
		st = NewAuthState()
	}
	hasErr := ui.NewSignal(st.Error.Peek() != "")
	ui.Watch(st.Error.Get, func(msg, _ string) {
		hasErr.Set(msg != "")
	})

	return ui.Box().Style(
		s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(24),
		theme.Style(func(tok *theme.Tokens) s.Attr { return s.Background(tok.Canvas) }),
	).Children(func() {
		ui.Column().Style(
			s.Width(400), s.MaxWidth(s.Percent(94)), s.Padding(32), s.Gap(20), s.BorderWidth(1),
			theme.Style(func(tok *theme.Tokens) s.Attr {
				return s.Of(s.Radius(tok.Radii.LG), s.Background(tok.Raised), s.BorderColor(tok.LineSubtle))
			}),
		).Children(func() {
			ui.Column().Style(s.Gap(4)).Children(func() {
				satin.H1("登录镜序")
				satin.Caption("使用工作邮箱继续")
			})
			ui.Column().Style(s.Gap(16)).Children(func() {
				satin.Field(satin.FieldOptions{Label: "邮箱"}, func() {
					satin.Input(st.Email, satin.InputOptions{Placeholder: "name@studio.com", Icon: icons.Mail})
				})
				satin.Field(satin.FieldOptions{Label: "密码", ErrorSignal: st.Error}, func() {
					satin.Input(st.Password, satin.InputOptions{
						Placeholder: "输入密码",
						Icon:        icons.Lock,
						Password:    true,
						ShowPass:    st.ShowPass,
						ErrorSignal: hasErr,
					})
				})
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
					satin.Checkbox(st.Remember, "保持登录")
					satin.TextButton("忘记密码", satin.TextButtonOptions{Quiet: true, OnClick: func() {}})
				})
				satin.Button("登录", satin.ButtonOptions{
					Variant: satin.ButtonPrimary,
					Full:    true,
					OnClick: func() {
						if strings.TrimSpace(st.Email.Peek()) == "" || len(st.Password.Peek()) < 6 {
							st.Error.Set("请输入有效邮箱及不少于 6 位密码")
						} else {
							st.Error.Set("")
							st.SignedIn.Set(true)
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
	Range *ui.Signal[int] // 0=本周 1=本月 2=全年
}

func NewDashboardState() *DashboardState {
	return &DashboardState{Range: ui.NewSignal(0)}
}

func DashboardView(st *DashboardState) ui.Element {
	if st == nil {
		st = NewDashboardState()
	}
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

	return ui.Box().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		theme.Style(func(tok *theme.Tokens) s.Attr { return s.Background(tok.Canvas) }),
	).Children(func() {
		satin.ScrollArea(func() {
			ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(32, 36)).Children(func() {
				ui.Column().Style(s.MaxWidth(1120), s.Width(s.Fill), s.Gap(20)).Children(func() {
					// 页头：标题与日期在左，胶囊时间分段在右
					ui.Row().Style(s.Width(s.Fill), s.Align(s.End), s.Justify(s.SpaceBetween)).Children(func() {
						ui.Column().Style(s.Gap(4)).Children(func() {
							satin.H1("概览")
							satin.Caption("11 月 14 日 – 11 月 20 日")
						})
						satin.Segmented(st.Range, "本周", "本月", "全年")
					})

					// 顶部 4 项指标合在一张大白卡内自然分列（0 碎片小卡、0 花胶囊）
					satin.StatGroup(stats)

					// 下方 2:1 非对称两栏（对齐 Web .sn-with-aside：左状态分布宽、右最近动态 340px）
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Start), s.Gap(20)).Children(func() {
						satin.Card(satin.CardOptions{
							Title:    "各状态的项目",
							Subtitle: "共 128 个",
							Padding:  20,
							Action: func() {
								satin.TextButton("全部项目", satin.TextButtonOptions{OnClick: func() {}})
							},
						}, func() {
							ui.Column().Style(s.Gap(16)).Children(func() {
								for _, b := range bars {
									bar := b
									ui.Column().Style(s.Gap(6)).Children(func() {
										ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween)).Children(func() {
											ui.Text(bar.label).Style(
												s.SingleLine(true),
												theme.Style(func(tok *theme.Tokens) s.Attr {
													return s.Of(s.FontSize(tok.Type.Small), s.TextColor(tok.TextPrimary))
												}),
											)
											ui.Text(bar.count).Style(
												s.FontFeatures("tnum"), s.SingleLine(true),
												theme.Style(func(tok *theme.Tokens) s.Attr {
													return s.Of(s.FontSize(tok.Type.Small), s.TextColor(tok.TextSecondary))
												}),
											)
										})
										satin.Progress(bar.ratio, satin.ProgressOptions{Tone: bar.tone, Height: 4})
									})
								}
							})
						}).Style(s.Grow(1), s.Shrink(1))

						satin.Card(satin.CardOptions{Title: "最近动态", Padding: 20}, func() {
							ui.Column().Style(s.Gap(14)).Children(func() {
								for _, a := range activities {
									act := a
									ui.Row().Style(s.Align(s.Start), s.Gap(10)).Children(func() {
										avatars.View(avatars.Options{Seed: act.who, Size: 28})
										ui.Column().Style(s.Grow(1), s.Shrink(1), s.Gap(2)).Children(func() {
											ui.Text(act.who + act.text).Style(theme.Style(func(tok *theme.Tokens) s.Attr {
												return s.Of(s.FontSize(tok.Type.Small), s.TextColor(tok.TextPrimary))
											}))
											satin.Caption(act.at)
										})
									})
								}
							})
						}).Style(s.Width(340), s.NoShrink(true))
					})
				})
			})
		}).Style(s.Width(s.Fill), s.Height(s.Fill))
	})
}

// ============================================================================
// 5. AI 对话配方（居中 760px 消息流 + 居中 24px 大圆角输入卡片）
// ============================================================================

type ChatRecipeState struct {
	Chat     *chat.State
	Messages *ui.Signal[[]chat.Message]
}

func NewChatRecipeState() *ChatRecipeState {
	cs := chat.NewState()
	cs.ModelID.Set("fine")
	return &ChatRecipeState{
		Chat: cs,
		Messages: ui.NewSignalFunc([]chat.Message{
			{ID: "m1", Role: chat.RoleUser, Content: "把雨夜站台开场拆成 3 个镜头，控制总时长在 12 秒内。"},
			{ID: "m2", Role: chat.RoleAssistant, Content: "建议按景别递进分配 12 秒：\n\n1. **远景 · 4s**：列车尾灯掠过湿润站台，雨丝在顶棚灯光下显形。\n2. **中景 · 4s**：主角收伞停在时刻表下，轻微抬头。\n3. **特写 · 4s**：翻转牌跳动落定，车次时间定格。"},
		}, nil),
	}
}

func ChatRecipeView(st *ChatRecipeState) ui.Element {
	if st == nil {
		st = NewChatRecipeState()
	}
	return chat.View(st.Chat, st.Messages, chat.Options{
		Title:        "分镜助手",
		ContextLabel: "候车厅 · 第 1 集",
		Models: []chat.ModelOption{
			{ID: "fast", Label: "分镜模型 · 快速", Short: "快速"},
			{ID: "fine", Label: "分镜模型 · 精细", Short: "精细"},
		},
		EmptyTitle:   "有什么可以帮你？",
		EmptyContext: "上次停在雨夜站台镜头",
		OnSessions:   func() {},
		OnNewChat:    func() { st.Messages.Set(nil) },
		OnSend: func(text string, atts []chat.Attachment) {
			cur := st.Messages.Peek()
			n := len(cur)
			next := append(append([]chat.Message(nil), cur...),
				chat.Message{ID: fmt.Sprintf("u-%d", n), Role: chat.RoleUser, Content: text, Attachments: atts},
				chat.Message{ID: fmt.Sprintf("a-%d", n), Role: chat.RoleAssistant, Content: "已记录镜头调整意见，并同步更新时长估算。"},
			)
			st.Messages.Set(next)
		},
	})
}

// ============================================================================
// 6. 产品落地页（桌面克制版：顶栏无下划线 TextButton + 精致 28px 字阶）
// ============================================================================

func LandingView(onStart func()) ui.Element {
	features := []struct {
		ic    icons.Def
		title string
		desc  string
	}{
		{icons.FileText, "剧本直出镜头表", "按场次自动拆解景别、时长与运镜备注。"},
		{icons.Layers, "统一风格资产", "角色设定、色调与构图比例在全剧保持一致。"},
		{icons.Download, "一键导出交付", "直接输出 24fps 预览视频与制片 PDF 清单。"},
	}
	return ui.Box().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		theme.Style(func(tok *theme.Tokens) s.Attr { return s.Background(tok.Canvas) }),
	).Children(func() {
		satin.ScrollArea(func() {
			ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(28, 24)).Children(func() {
				ui.Column().Style(s.MaxWidth(920), s.Width(s.Fill), s.Gap(36)).Children(func() {
					// 极简顶栏（导航文字采用无下划线 TextButton，绝不挂下划线）
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
						ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
							ui.Box().Style(
								s.Width(20), s.Height(20), s.Radius(6), s.NoShrink(true),
								theme.Style(func(tok *theme.Tokens) s.Attr { return s.Background(tok.Accent) }),
							)
							satin.H3("镜序")
						})
						ui.Row().Style(s.Align(s.Center), s.Gap(12)).Children(func() {
							satin.TextButton("功能", satin.TextButtonOptions{Quiet: true, OnClick: func() {}})
							satin.TextButton("模板", satin.TextButtonOptions{Quiet: true, OnClick: func() {}})
							satin.Button("开始创作", satin.ButtonOptions{Variant: satin.ButtonPrimary, Size: satin.SizeSM, OnClick: onStart})
						})
					})

					// 首屏主体（黑白灰克制层级）
					ui.Column().Style(s.Align(s.Center), s.Justify(s.Center), s.Gap(12), s.Padding(24, 0)).Children(func() {
						satin.Display("从剧本到分镜，让想象先一步成像。")
						satin.Secondary("为导演与分镜师打造的本地原生工作台，离线可用、零延迟预览。")
						ui.Row().Style(s.Align(s.Center), s.Gap(10), s.Margin(12, 0, 0, 0)).Children(func() {
							satin.Button("新建第一份分镜", satin.ButtonOptions{Variant: satin.ButtonPrimary, Size: satin.SizeLG, OnClick: onStart})
							satin.Button("查看示例工程", satin.ButtonOptions{Variant: satin.ButtonOutline, Size: satin.SizeLG})
						})
					})

					// 三栏卖点（0 彩色装饰、单色线性图标）
					satin.Grid(3, 16, func() {
						for _, f := range features {
							item := f
							satin.Card(satin.CardOptions{Padding: 20}, func() {
								ui.Column().Style(s.Gap(8)).Children(func() {
									icons.View(item.ic, 18).Style(theme.Style(func(tok *theme.Tokens) s.Attr {
										return s.TextColor(tok.TextPrimary)
									}))
									satin.H3(item.title)
									satin.Secondary(item.desc)
								})
							})
						}
					})
				})
			})
		}).Style(s.Width(s.Fill), s.Height(s.Fill))
	})
}

// ============================================================================
// 7. 确认订单页（对齐 Web recipe-mobile-order：清晰分层卡片 + 全宽胶囊分段 + 实心单选）
// ============================================================================

type OrderState struct {
	ColorIdx  *ui.Signal[int] // 0=暖白 1=冷白 2=木纹
	Qty       *ui.Signal[float64]
	Note      *ui.Signal[string]
	PayMethod *ui.Signal[string] // wechat / alipay
	Submitted *ui.Signal[bool]
}

func NewOrderState() *OrderState {
	return &OrderState{
		ColorIdx:  ui.NewSignal(0),
		Qty:       ui.NewSignal(1.0),
		Note:      ui.NewSignal(""),
		PayMethod: ui.NewSignal("wechat"),
		Submitted: ui.NewSignal(false),
	}
}

func orderIconRow(ic icons.Def, title string, right func()) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
			ui.Box().Style(
				s.Width(28), s.Height(28), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
				theme.Style(func(tok *theme.Tokens) s.Attr {
					return s.Of(s.Radius(tok.Radii.SM), s.Background(tok.FillSubtle), s.TextColor(tok.TextSecondary))
				}),
			).Children(func() {
				icons.View(ic, 15)
			})
			ui.Text(title).Style(
				s.FontWeight(500), s.SingleLine(true),
				theme.Style(func(tok *theme.Tokens) s.Attr {
					return s.Of(s.FontSize(tok.Type.Small), s.TextColor(tok.TextPrimary))
				}),
			)
		})
		if right != nil {
			right()
		}
	})
}

func OrderView(st *OrderState) ui.Element {
	if st == nil {
		st = NewOrderState()
	}
	unitPrice := 189.0
	discount := 20.0
	total := ui.NewMemo(func() float64 {
		return max(0, unitPrice*st.Qty.Get()-discount)
	})

	return ui.Box().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		theme.Style(func(tok *theme.Tokens) s.Attr { return s.Background(tok.Canvas) }),
	).Children(func() {
		satin.ScrollArea(func() {
			ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(24, 24, 40, 24)).Children(func() {
				ui.Column().Style(s.MaxWidth(620), s.Width(s.Fill), s.Gap(14)).Children(func() {
					// 返回 + 标题
					ui.Column().Style(s.Align(s.Start), s.Gap(4)).Children(func() {
						satin.TextButton("购物车", satin.TextButtonOptions{Icon: icons.ChevronLeft, Quiet: true, OnClick: func() {}})
						satin.H1("确认订单")
					})

					// 1. 地址卡
					satin.Card(satin.CardOptions{Padding: 14}, func() {
						ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12)).Children(func() {
							ui.Box().Style(
								s.Width(28), s.Height(28), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
								theme.Style(func(tok *theme.Tokens) s.Attr {
									return s.Of(s.Radius(tok.Radii.SM), s.Background(tok.FillSubtle), s.TextColor(tok.TextSecondary))
								}),
							).Children(func() {
								icons.View(icons.MapPin, 15)
							})
							ui.Column().Style(s.Grow(1), s.Shrink(1), s.Gap(2)).Children(func() {
								ui.Text("林夏 138 0000 1234").Style(
									s.FontWeight(500), s.SingleLine(true),
									theme.Style(func(tok *theme.Tokens) s.Attr {
										return s.Of(s.FontSize(tok.Type.Small), s.TextColor(tok.TextPrimary))
									}),
								)
								satin.Caption("上海市徐汇区漕溪北路 88 号 12 楼")
							})
							icons.View(icons.ChevronRight, 15).Style(theme.Style(func(tok *theme.Tokens) s.Attr {
								return s.TextColor(tok.TextTertiary)
							}))
						})
					})

					// 2. 商品与规格卡（全宽胶囊分段 + 带单位胶囊步进器）
					satin.Card(satin.CardOptions{Padding: 20}, func() {
						ui.Column().Style(s.Gap(16)).Children(func() {
							ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12)).Children(func() {
								ui.Row().Style(s.Align(s.Center), s.Gap(12)).Children(func() {
									ui.Box().Style(
										s.Width(52), s.Height(52), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
										theme.Style(func(tok *theme.Tokens) s.Attr {
											return s.Of(s.Radius(tok.Radii.MD), s.Background(tok.Sunken), s.TextColor(tok.TextSecondary))
										}),
									).Children(func() {
										icons.View(icons.Sun, 20)
									})
									ui.Column().Style(s.Gap(2)).Children(func() {
										ui.Text("折叠台灯").Style(
											s.FontWeight(500), s.SingleLine(true),
											theme.Style(func(tok *theme.Tokens) s.Attr {
												return s.Of(s.FontSize(tok.Type.Body), s.TextColor(tok.TextPrimary))
											}),
										)
										satin.Caption("三档亮度 · USB-C 充电")
									})
								})
								ui.Textf("¥%.2f", unitPrice).Style(
									s.FontWeight(600), s.FontFeatures("tnum"), s.SingleLine(true),
									theme.Style(func(tok *theme.Tokens) s.Attr {
										return s.Of(s.FontSize(tok.Type.Body), s.TextColor(tok.TextPrimary))
									}),
								)
							})
							satin.Field(satin.FieldOptions{Label: "颜色"}, func() {
								satin.SegmentedFull(st.ColorIdx, "暖白", "冷白", "木纹")
							})
							ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
								ui.Text("数量").Style(
									s.SingleLine(true),
									theme.Style(func(tok *theme.Tokens) s.Attr {
										return s.Of(s.FontSize(tok.Type.Small), s.TextColor(tok.TextPrimary))
									}),
								)
								satin.NumberInput(st.Qty, satin.NumberOptions{Min: 1, Max: 20, Unit: "件"})
							})
						})
					})

					// 3. 配送与优惠券
					satin.Card(satin.CardOptions{Padding: 14}, func() {
						ui.Column().Style(s.Gap(12)).Children(func() {
							orderIconRow(icons.Clock, "配送时间", func() {
								ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
									satin.Caption("明天 9:00–12:00")
									icons.View(icons.ChevronRight, 14).Style(theme.Style(func(tok *theme.Tokens) s.Attr {
										return s.TextColor(tok.TextTertiary)
									}))
								})
							})
							satin.Divider()
							orderIconRow(icons.Tag, "优惠券", func() {
								ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
									satin.Caption("满 150 减 20")
									icons.View(icons.ChevronRight, 14).Style(theme.Style(func(tok *theme.Tokens) s.Attr {
										return s.TextColor(tok.TextTertiary)
									}))
								})
							})
						})
					})

					// 4. 支付方式（对齐 Web 实心单选圆）
					satin.Card(satin.CardOptions{Padding: 14}, func() {
						ui.Column().Style(s.Gap(12)).Children(func() {
							orderIconRow(icons.CreditCard, "微信支付", func() {
								satin.Radio(st.PayMethod, "wechat", "")
							})
							satin.Divider()
							orderIconRow(icons.CreditCard, "支付宝", func() {
								satin.Radio(st.PayMethod, "alipay", "")
							})
						})
					})

					// 5. 金额明细卡
					satin.Card(satin.CardOptions{Padding: 16}, func() {
						ui.Column().Style(s.Gap(8)).Children(func() {
							ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween)).Children(func() {
								satin.Secondary("商品")
								satin.Mono(func() string { return fmt.Sprintf("¥%.2f", unitPrice*st.Qty.Get()) })
							})
							ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween)).Children(func() {
								satin.Secondary("运费")
								satin.Mono("¥0.00")
							})
							ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween)).Children(func() {
								satin.Secondary("优惠")
								ui.Textf("-¥%.2f", discount).Style(
									s.FontFeatures("tnum"),
									theme.Style(func(tok *theme.Tokens) s.Attr {
										return s.Of(s.FontSize(tok.Type.Small), s.TextColor(tok.SuccessText()))
									}),
								)
							})
						})
					})

					// 6. 底部结算行（无额外厚重底框，对齐 Web 宽屏 .sn-bottom-bar）
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Padding(6, 0)).Children(func() {
						ui.Row().Style(s.Align(s.Baseline), s.Gap(6)).Children(func() {
							satin.Caption("合计")
							satin.NumFlow("order-total", total, "¥%.2f", 18)
						})
						ui.Show(st.Submitted, func() {
							satin.Button("已提交", satin.ButtonOptions{Variant: satin.ButtonPrimary, Disabled: true})
						}, func() {
							satin.Button("提交订单", satin.ButtonOptions{
								Variant: satin.ButtonPrimary,
								OnClick: func() { st.Submitted.Set(true) },
							})
						})
					})
				})
			})
		}).Style(s.Width(s.Fill), s.Height(s.Fill))
	})
}

// ============================================================================
// 8. 新建项目分步向导（对齐 Web recipe-wizard：卡片外编号圆圈 Steps + 全宽胶囊分段）
// ============================================================================

type WizardState struct {
	Step        *ui.Signal[int] // 0=基本信息 1=导入原文 2=生成设置
	SourceKind  *ui.Signal[int] // 0=小说改编 1=原创剧本 2=空白项目
	ProjectName *ui.Signal[string]
	ScriptText  *ui.Signal[string]
	Ratio       *ui.Signal[int]
	Done        *ui.Signal[bool]
}

func NewWizardState() *WizardState {
	return &WizardState{
		Step:        ui.NewSignal(1),
		SourceKind:  ui.NewSignal(0),
		ProjectName: ui.NewSignal(""),
		ScriptText:  ui.NewSignal(""),
		Ratio:       ui.NewSignal(0),
		Done:        ui.NewSignal(false),
	}
}

func WizardView(st *WizardState) ui.Element {
	if st == nil {
		st = NewWizardState()
	}

	return ui.Box().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		theme.Style(func(tok *theme.Tokens) s.Attr { return s.Background(tok.Canvas) }),
	).Children(func() {
		satin.ScrollArea(func() {
			ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(32, 24)).Children(func() {
				ui.Column().Style(s.MaxWidth(640), s.Width(s.Fill), s.Gap(20)).Children(func() {
					// 返回 + 标题
					ui.Column().Style(s.Align(s.Start), s.Gap(4)).Children(func() {
						satin.TextButton("全部项目", satin.TextButtonOptions{Icon: icons.ChevronLeft, Quiet: true, OnClick: func() {}})
						satin.H1("新建项目")
					})

					// 标准编号圆圈步骤条（放在表单卡片上方，对齐 Web recipe-wizard）
					satin.Steps(st.Step, "基本信息", "导入原文", "生成设置")

					// 表单卡片
					satin.Card(satin.CardOptions{Padding: 24}, func() {
						ui.Column().Style(s.Gap(20)).Children(func() {
							ui.DynamicOn(st.Step.Get, func(step int) {
								switch step {
								case 0:
									satin.Field(satin.FieldOptions{Label: "项目名称", Required: true}, func() {
										satin.Input(st.ProjectName, satin.InputOptions{Placeholder: "例如：雨夜车站"})
									})
									satin.Field(satin.FieldOptions{Label: "从哪里开始"}, func() {
										satin.SegmentedFull(st.SourceKind, "小说改编", "原创剧本", "空白项目")
									})
								case 1:
									satin.Field(satin.FieldOptions{Label: "从哪里开始"}, func() {
										satin.SegmentedFull(st.SourceKind, "小说改编", "原创剧本", "空白项目")
									})
									satin.Field(satin.FieldOptions{Label: "粘贴原文", Hint: "最多 2 万字；更长的分几集导入。"}, func() {
										satin.TextArea(st.ScriptText, satin.TextAreaOptions{Placeholder: "把第一集的原文贴在这里", MinHeight: 120})
									})
								default:
									satin.Field(satin.FieldOptions{Label: "默认画幅"}, func() {
										satin.SegmentedFull(st.Ratio, "16:9", "9:16", "2.39:1")
									})
									satin.Banner(satin.BannerOptions{
										Tone:    satin.ToneSuccess,
										Title:   "配置已就绪",
										Message: fmt.Sprintf("项目「%s」将在本地目录创建。", orDefault(st.ProjectName.Peek(), "未命名项目")),
									})
								}

								// 底部导航按钮（左幽灵「← 上一步」，右主胶囊「下一步」）
								ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center), s.Margin(4, 0, 0, 0)).Children(func() {
									if step > 0 {
										satin.Button("上一步", satin.ButtonOptions{
											Variant: satin.ButtonGhost,
											Icon:    icons.ArrowLeft,
											OnClick: func() { st.Step.Set(st.Step.Peek() - 1) },
										})
									} else {
										ui.Box()
									}
									if step < 2 {
										satin.Button("下一步", satin.ButtonOptions{
											Variant: satin.ButtonPrimary,
											OnClick: func() { st.Step.Set(st.Step.Peek() + 1) },
										})
									} else {
										satin.Button("创建项目", satin.ButtonOptions{
											Variant: satin.ButtonPrimary,
											Icon:    icons.Check,
											OnClick: func() { st.Done.Set(true) },
										})
									}
								})
							})
						})
					})
				})
			})
		}).Style(s.Width(s.Fill), s.Height(s.Fill))
	})
}

func orDefault(val, fallback string) string {
	if strings.TrimSpace(val) == "" {
		return fallback
	}
	return val
}
