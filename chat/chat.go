// Package chat 提供 Satin 原生 AI 对话与人聊组件。
//
// 严格兑现去 AI 味七个根源规范：
//   - AI 顶栏默认只留标题与必要按钮，绝不显示「在线」绿点或「已载入 N 条」调试信息；
//   - 新对话空状态错峰淡入，只展示必要上下文与简洁建议，不说自说自话废话；
//   - 用户消息不带虚假发送转圈，等回复显示克制「正在思考」，头像严禁文字头像（全走 C 方向预设头像）；
//   - 发送 ↔ 停止按钮采用中性墨色交叉淡入缩放（绝不用危险红、绝不加外圈转圈）；
//   - 支持上下文栏、模型切换菜单、权限标签、附件缩略图预览与删除、以及流式 Markdown 自动跟底。
package chat

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/kittors/satin-mygo/avatars"
	"github.com/kittors/satin-mygo/icons"
	"github.com/kittors/satin-mygo/markdown"
	"github.com/kittors/satin-mygo/motion"
	"github.com/kittors/satin-mygo/satin"
	"github.com/kittors/satin-mygo/theme"
)

// Role 消息发送角色。
type Role uint8

const (
	RoleUser Role = iota
	RoleAssistant
)

// Attachment 附件条目。
type Attachment struct {
	ID    string
	Name  string
	Kind  string // "image" / "file"
	Thumb *ui.Bitmap
}

// Message 单条消息。
type Message struct {
	ID          string
	Role        Role
	Sender      string // 人聊场景下显示名字与 C 方向预设头像；AI 场景可留空
	Content     string
	Thinking    bool // true 表示正在等待首个 token，显示「正在思考」
	Streaming   bool // true 表示流式输出中
	Attachments []Attachment
}

// Suggestion 新对话空状态快捷建议。
type Suggestion struct {
	Title  string
	Prompt string
}

// ModelOption 模型切换项。
type ModelOption struct {
	ID    string
	Label string
	Short string // 窄窗下只显示短档位名（绝不同时露出长短两遍，对应 Web #28）
}

// State 对话视图的跨帧状态（由调用方持有）。
type State struct {
	List        ui.ListState
	Input       string
	Attachments []Attachment
	ModelID     string
	ModelOpen   bool
	Generating  bool
}

// Options 对话组件配置。
type Options struct {
	Title        string
	Status       string // 仅人聊场景按需传入；AI 场景留空
	GroupChat    bool   // true 时显示发送者预设头像与名字
	ContextLabel string // 输入框顶部的上下文条目（如「候车厅 · 第 1 集」）
	Permission   string // 可选权限标签（如「只读」）
	Models       []ModelOption
	EmptyTitle   string
	EmptyContext string // 仅写上下文（如「上次停在候车厅」），不写操作说明废话
	Suggestions  []Suggestion
	OnSend       func(text string, attachments []Attachment)
	OnStop       func()
	OnAttach     func()
	OnNewChat    func()
	OnSessions   func()
	OnOpenImage  func(att Attachment)
}

// View 绘制完整全高 Satin 对话界面（填满父容器，不写死固定高度）。
func View(c *ui.Context, st *State, messages []Message, opts Options) ui.Element {
	tok := theme.Of(c)
	st.List.FollowEnd = true
	st.List.Key = func(i int) any {
		if i < 0 || i >= len(messages) {
			return i
		}
		if messages[i].ID != "" {
			return messages[i].ID
		}
		return i
	}

	return ui.Column(c).Fill().Background(tok.Raised).Children(func() {
		// 1. 极简顶栏（对齐 Web content.css .sn-chat-hd：52px 高、透明无硬分割线、绝无「在线」与调试条数）
		if opts.Title != "" || opts.OnNewChat != nil || opts.OnSessions != nil {
			ui.Row(c).
				FillWidth().
				Height(52).
				Padding(0, 12).
				AlignItems(ui.Center).
				Justify(ui.SpaceBetween).
				Children(func() {
					ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
						if opts.OnSessions != nil {
							satin.IconButton(c, icons.PanelLeft, "会话列表", satin.IconButtonOptions{OnClick: opts.OnSessions})
						}
						if opts.Title != "" {
							ui.Text(c, opts.Title).FontSize(tok.Type.Body).FontWeight(600).TextColor(tok.TextPrimary).SingleLine()
						}
						if opts.Status != "" {
							satin.Caption(c, "· "+opts.Status).SingleLine()
						}
					})
					ui.Row(c).AlignItems(ui.Center).Gap(4).Children(func() {
						if opts.OnNewChat != nil {
							satin.IconButton(c, icons.SquarePen, "新对话", satin.IconButtonOptions{OnClick: opts.OnNewChat})
						}
					})
				})
		}

		// 2. 消息列表或新对话空状态
		if len(messages) == 0 {
			renderEmpty(c, st, opts)
		} else {
			ui.List(c, &st.List, len(messages), func(i int) {
				if i < 0 || i >= len(messages) {
					return
				}
				renderMessage(c, messages[i], opts)
			}).Grow(1).FillWidth()
		}

		// 3. 底部输入栏（贴底不折行，中性墨色发送 ↔ 停止交叉缩放）
		renderComposer(c, st, opts)
	})
}

func renderEmpty(c *ui.Context, st *State, opts Options) {
	tok := theme.Of(c)
	title := opts.EmptyTitle
	if title == "" {
		title = "新对话"
	}
	ui.Column(c).Grow(1).FillWidth().Center().Padding(24).Gap(16).Children(func() {
		ui.Box(c).
			Size(44, 44).
			Center().
			Transition(motion.Stagger(0)).
			Children(func() {
				icons.View(c, icons.MessageSquare, 36, tok.TextTertiary)
			})
		ui.Column(c).Center().Gap(6).Transition(motion.Stagger(1)).Children(func() {
			ui.Text(c, title).FontSize(24).FontWeight(600).TextColor(tok.TextPrimary)
			if opts.EmptyContext != "" {
				satin.Secondary(c, opts.EmptyContext)
			}
		})
		if len(opts.Suggestions) > 0 {
			ui.Row(c).Wrap().Center().MaxWidth(560).Gap(8).Margin(8, 0, 0, 0).Children(func() {
				for i, sug := range opts.Suggestions {
					s := sug
					btn := ui.ButtonBase(c).
						Height(34).
						Padding(0, 14).
						Center().
						Radius(tok.Radii.Full).
						Background(tok.FillSubtle).
						Cursor(ui.CursorPointer).
						Transition(motion.Stagger(i + 2))
					fg := tok.TextSecondary
					if btn.Hovered() {
						btn.Background(tok.FillActive)
						fg = tok.TextPrimary
					}
					btn.Children(func() {
						ui.Text(c, s.Title).FontSize(tok.Type.Small).TextColor(fg).SingleLine()
					})
					if btn.Clicked() {
						st.Input = s.Prompt
						if st.Input == "" {
							st.Input = s.Title
						}
					}
				}
			})
		}
	})
}

func renderMessage(c *ui.Context, m Message, opts Options) {
	tok := theme.Of(c)
	// 外层 Column + AlignItems(ui.Center) 确保 760px 消息流在宽屏严格水平居中（对齐 Web content.css:286）
	ui.Column(c).FillWidth().AlignItems(ui.Center).Padding(8, 20).Children(func() {
		ui.Box(c).MaxWidth(760).FillWidth().Children(func() {
			if m.Role == RoleUser {
				ui.Row(c).FillWidth().Justify(ui.End).AlignItems(ui.End).Gap(8).Children(func() {
					ui.Column(c).MaxWidthPercent(78).AlignItems(ui.End).Gap(6).Children(func() {
						if len(m.Attachments) > 0 {
							ui.Row(c).Wrap().Gap(6).Justify(ui.End).Children(func() {
								for _, att := range m.Attachments {
									a := att
									renderAttTile(c, a, false, nil, opts.OnOpenImage)
								}
							})
						}
						if m.Content != "" {
							ui.Box(c).
								Padding(10, 16).
								Radius(20).
								Background(tok.FillSubtle).
								Children(func() {
									ui.Text(c, m.Content).FontSize(15).TextColor(tok.TextPrimary)
								})
						}
					})
					if opts.GroupChat && m.Sender != "" {
						avatars.View(c, avatars.Options{Seed: m.Sender, Size: 24})
					}
				})
				return
			}

			// 助手回复（左侧无多余外框，正文直铺，克制苹果质感）
			ui.Row(c).FillWidth().AlignItems(ui.Start).Gap(10).Children(func() {
				if opts.GroupChat && m.Sender != "" {
					avatars.View(c, avatars.Options{Seed: m.Sender, Size: 24})
				}
				ui.Column(c).Grow(1).Shrink(1).Gap(4).Children(func() {
					if opts.GroupChat && m.Sender != "" {
						satin.Micro(c, m.Sender)
					}
					if m.Thinking && m.Content == "" {
						pulse := ui.Row(c).AlignItems(ui.Center).Gap(6)
						alpha := 0.45 + 0.55*pulse.Loop("sn-think", 1600*time.Millisecond, ui.Bounce(motion.EaseInOut))
						pulse.Opacity(alpha).Children(func() {
							ui.Text(c, "正在思考").FontSize(15).TextColor(tok.TextTertiary).SingleLine()
						})
					} else if m.Streaming {
						markdown.Stream(c, m.Content)
					} else {
						markdown.View(c, m.Content)
					}
				})
			})
		})
	})
}

func renderComposer(c *ui.Context, st *State, opts Options) {
	tok := theme.Of(c)
	canSend := strings.TrimSpace(st.Input) != "" || len(st.Attachments) > 0
	submit := func() {
		if st.Generating || !canSend {
			return
		}
		text := strings.TrimSpace(st.Input)
		atts := append([]Attachment(nil), st.Attachments...)
		st.Input = ""
		st.Attachments = nil
		if opts.OnSend != nil {
			opts.OnSend(text, atts)
		}
	}

	compBg := tok.Raised
	if tok.Dark {
		compBg = tok.Overlay // 对齐 Web content.css:360 深色模式浮起灰面
	}
	// 外层 Column + AlignItems(ui.Center) 确保 760px 大圆角输入框在宽屏严格水平居中
	ui.Column(c).FillWidth().AlignItems(ui.Center).Padding(8, 20, 16, 20).Children(func() {
		comp := ui.Column(c).
			FillWidth().
			MaxWidth(760).
			Radius(24).
			Background(compBg).
			Border(1, tok.LineControl).
			Padding(12, 14, 10, 14).
			Gap(8)
		if !tok.Dark {
			comp = comp.Shadow(0, 8, 24, -10, ui.RGBA(0, 0, 0, 0.14))
		}
		comp.Children(func() {
				// 顶部上下文栏
				if opts.ContextLabel != "" {
					ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
						icons.View(c, icons.FileText, 13, tok.TextTertiary)
						satin.Caption(c, opts.ContextLabel).SingleLine()
					})
				}

				// 附件预览条
				if len(st.Attachments) > 0 {
					ui.Row(c).Wrap().Gap(8).Children(func() {
						for i, att := range st.Attachments {
							idx := i
							a := att
							renderAttTile(c, a, true, func() {
								st.Attachments = append(st.Attachments[:idx], st.Attachments[idx+1:]...)
							}, opts.OnOpenImage)
						}
					})
				}

				// 输入框
				ta := ui.TextInputBase(c, &st.Input).
					FillWidth().
					MinHeight(28).
					FontSize(tok.Type.Body).
					TextColor(tok.TextPrimary).
					Placeholder("输入消息").
					PlaceholderColor(tok.TextDisabled).
					FocusRing(false)
				if ta.Submitted() {
					submit()
				}

				// 底部工具行（单行永不折行，对应 Web #31）
				ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
					ui.Row(c).AlignItems(ui.Center).Gap(6).Shrink(1).Children(func() {
						if opts.OnAttach != nil {
							satin.IconButton(c, icons.Paperclip, "添加附件", satin.IconButtonOptions{Size: satin.SizeSM, OnClick: opts.OnAttach})
						}
						if len(opts.Models) > 0 {
							renderModelMenu(c, st, opts.Models)
						}
						if opts.Permission != "" {
							satin.Badge(c, opts.Permission, satin.BadgeOptions{Tone: satin.ToneNeutral})
						}
					})

					// 中性墨色发送 ↔ 停止按钮（交叉淡入缩放，绝不用危险红，绝无外圈转圈，对应 Web #33）
					renderSendStopButton(c, st.Generating, canSend, submit, opts.OnStop)
				})
			})
	})
}

func renderModelMenu(c *ui.Context, st *State, models []ModelOption) {
	winW, _ := c.Size()
	narrow := winW < 520
	curLabel := models[0].Label
	if narrow && models[0].Short != "" {
		curLabel = models[0].Short
	}
	for _, m := range models {
		if m.ID == st.ModelID {
			curLabel = m.Label
			if narrow && m.Short != "" {
				curLabel = m.Short
			}
			break
		}
	}
	items := make([]satin.MenuItemDef, 0, len(models))
	for _, m := range models {
		id := m.ID
		ic := icons.Def("")
		if id == st.ModelID {
			ic = icons.Check
		}
		items = append(items, satin.MenuItemDef{
			Label: m.Label,
			Icon:  ic,
			OnClick: func() {
				st.ModelID = id
			},
		})
	}
	satin.MenuButton(c, curLabel, &st.ModelOpen, items, satin.ButtonOptions{Variant: satin.ButtonGhost, Size: satin.SizeSM})
}

func renderSendStopButton(c *ui.Context, generating, canSend bool, onSend, onStop func()) {
	tok := theme.Of(c)
	active := generating || canSend
	label := "发送"
	if generating {
		label = "停止"
	}
	btn := ui.ButtonBase(c).
		Label(label).
		Tooltip(label).
		Disabled(!active).
		Size(32, 32).
		Radius(16).
		Center().
		Shrink(0).
		Transition(motion.HoverColors())

	bg := tok.BtnPrimary
	fg := tok.BtnOnPrimary
	if !active {
		bg = tok.FillActive
		fg = tok.TextDisabled
		btn = btn.Cursor(ui.CursorNotAllowed)
	} else {
		btn = btn.Cursor(ui.CursorPointer)
		if btn.Pressed() {
			bg = tok.BtnPrimaryActive
		} else if btn.Hovered() {
			bg = tok.BtnPrimaryHover
		}
	}
	press := motion.PressScale(btn, active && btn.Pressed(), 0.96)
	btn.Background(bg).Scale(press, press)

	// 发送图标与停止实心方块之间交叉淡入缩放（0..1）
	stopT := btn.AnimateWith("sn-send-stop", boolFloat(generating), motion.DurationInstant, motion.EaseOutStrong)
	btn.Children(func() {
		if stopT < 0.99 {
			s := 1 - 0.25*stopT
			ui.Box(c).Absolute().Fill().Center().Opacity(1 - stopT).Scale(s, s).Children(func() {
				icons.View(c, icons.ArrowUp, 15, fg)
			})
		}
		if stopT > 0.01 {
			s := 0.75 + 0.25*stopT
			ui.Box(c).Absolute().Fill().Center().Opacity(stopT).Scale(s, s).Children(func() {
				ui.Box(c).Size(10, 10).Radius(2).Background(fg)
			})
		}
	})

	if active && btn.Clicked() {
		if generating {
			if onStop != nil {
				onStop()
			}
		} else if onSend != nil {
			onSend()
		}
	}
}

func renderAttTile(c *ui.Context, att Attachment, removable bool, onRemove func(), onOpen func(Attachment)) {
	tok := theme.Of(c)
	tile := ui.Box(c).
		Height(40).
		Padding(4, 8).
		Radius(tok.Radii.MD).
		Background(tok.Sunken).
		Border(1, tok.LineSubtle).
		AlignItems(ui.Center).
		Row().
		Gap(6).
		Shrink(0)
	if onOpen != nil && att.Kind == "image" {
		tile = tile.Cursor(ui.CursorPointer)
	}
	tile.Children(func() {
		if att.Thumb != nil {
			ui.Image(c, att.Thumb).Size(28, 28).Radius(4).Fit(ui.Cover).Clip()
		} else if att.Kind == "image" {
			icons.View(c, icons.Image, 15, tok.TextSecondary)
		} else {
			icons.View(c, icons.FileText, 15, tok.TextSecondary)
		}
		ui.Text(c, att.Name).FontSize(tok.Type.Caption).TextColor(tok.TextPrimary).MaxWidth(120).SingleLine()
		if removable && onRemove != nil {
			satin.IconButton(c, icons.X, "移除附件", satin.IconButtonOptions{Size: satin.SizeSM, OnClick: onRemove})
		}
	})
	if onOpen != nil && att.Kind == "image" && tile.Clicked() {
		onOpen(att)
	}
}

func boolFloat(b bool) float32 {
	if b {
		return 1
	}
	return 0
}
