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
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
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

// State 对话视图的响应式信号状态（可由 NewState 初始化，零值亦可自动补全）。
type State struct {
	Input       *ui.Signal[string]
	Attachments *ui.Signal[[]Attachment]
	ModelID     *ui.Signal[string]
	ModelOpen   *ui.Signal[bool]
	Generating  *ui.Signal[bool]
}

// NewState 创建已初始化信号的对话状态。
func NewState() *State {
	return &State{
		Input:       ui.NewSignal(""),
		Attachments: ui.NewSignalFunc([]Attachment(nil), nil),
		ModelID:     ui.NewSignal(""),
		ModelOpen:   ui.NewSignal(false),
		Generating:  ui.NewSignal(false),
	}
}

func ensureState(st *State) *State {
	if st == nil {
		return NewState()
	}
	if st.Input == nil {
		st.Input = ui.NewSignal("")
	}
	if st.Attachments == nil {
		st.Attachments = ui.NewSignalFunc([]Attachment(nil), nil)
	}
	if st.ModelID == nil {
		st.ModelID = ui.NewSignal("")
	}
	if st.ModelOpen == nil {
		st.ModelOpen = ui.NewSignal(false)
	}
	if st.Generating == nil {
		st.Generating = ui.NewSignal(false)
	}
	return st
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

func readMessages[V ui.ListValue[Message]](v V) []Message {
	switch x := any(v).(type) {
	case []Message:
		return x
	case func() []Message:
		if x == nil {
			return nil
		}
		return x()
	case *ui.Signal[[]Message]:
		if x == nil {
			return nil
		}
		return x.Get()
	case *ui.Memo[[]Message]:
		if x == nil {
			return nil
		}
		return x.Get()
	case *ui.Async[[]Message]:
		if x == nil {
			return nil
		}
		return x.Get()
	default:
		return nil
	}
}

type keyedMessage struct {
	msg Message
	key string
}

// View 绘制完整全高 Satin 对话界面（填满父容器，不写死固定高度，支持静态切片或信号消息列表）。
func View[V ui.ListValue[Message]](st *State, messages V, opts Options) ui.Element {
	st = ensureState(st)
	keyed := ui.NewMemoFunc(func() []keyedMessage {
		list := readMessages(messages)
		out := make([]keyedMessage, len(list))
		for i, m := range list {
			k := m.ID
			if k == "" {
				k = fmt.Sprintf("msg-%d", i)
			}
			out[i] = keyedMessage{msg: m, key: k}
		}
		return out
	}, nil)

	return ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		theme.Style(func(tok *theme.Tokens) s.Attr { return s.Background(tok.Raised) }),
	).Children(func() {
		// 1. 极简顶栏（对齐 Web content.css .sn-chat-hd：52px 高、透明无硬分割线、绝无「在线」与调试条数）
		if opts.Title != "" || opts.OnNewChat != nil || opts.OnSessions != nil {
			ui.Row().
				Style(s.Width(s.Fill), s.Height(52), s.Padding(0, 12), s.Align(s.Center), s.Justify(s.SpaceBetween)).
				Children(func() {
					ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
						if opts.OnSessions != nil {
							satin.IconButton(icons.PanelLeft, "会话列表", satin.IconButtonOptions{OnClick: opts.OnSessions})
						}
						if opts.Title != "" {
							ui.Text(opts.Title).Style(
								s.FontWeight(600), s.SingleLine(true),
								theme.Style(func(tok *theme.Tokens) s.Attr {
									return s.Of(s.FontSize(tok.Type.Body), s.TextColor(tok.TextPrimary))
								}),
							)
						}
						if opts.Status != "" {
							satin.Caption("· " + opts.Status).Style(s.SingleLine(true))
						}
					})
					ui.Row().Style(s.Align(s.Center), s.Gap(4)).Children(func() {
						if opts.OnNewChat != nil {
							satin.IconButton(icons.SquarePen, "新对话", satin.IconButtonOptions{OnClick: opts.OnNewChat})
						}
					})
				})
		}

		// 2. 消息列表或新对话空状态
		ui.Show(func() bool { return len(keyed.Get()) == 0 }, func() {
			renderEmpty(st, opts)
		}, func() {
			ui.List(keyed, func(it keyedMessage) string {
				return it.key
			}, func(it keyedMessage, _ ui.ListRow) {
				renderMessage(it.msg, opts)
			}).FollowEnd().Style(s.Grow(1), s.Width(s.Fill))
		})

		// 3. 底部输入栏（贴底不折行，中性墨色发送 ↔ 停止交叉缩放）
		renderComposer(st, opts)
	})
}

func renderEmpty(st *State, opts Options) {
	title := opts.EmptyTitle
	if title == "" {
		title = "新对话"
	}
	ui.Column().Style(
		s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(24), s.Gap(16),
	).Children(func() {
		ui.Box().Style(
			s.Width(44), s.Height(44), s.Align(s.Center), s.Justify(s.Center),
			motion.Stagger(0),
			theme.Style(func(tok *theme.Tokens) s.Attr { return s.TextColor(tok.TextTertiary) }),
		).Children(func() {
			icons.View(icons.MessageSquare, 36)
		})
		ui.Column().Style(s.Align(s.Center), s.Justify(s.Center), s.Gap(6), motion.Stagger(1)).Children(func() {
			ui.Text(title).Style(
				s.FontSize(24), s.FontWeight(600),
				theme.Style(func(tok *theme.Tokens) s.Attr { return s.TextColor(tok.TextPrimary) }),
			)
			if opts.EmptyContext != "" {
				satin.Secondary(opts.EmptyContext)
			}
		})
		if len(opts.Suggestions) > 0 {
			ui.Row().Style(
				s.Wrap(true), s.Align(s.Center), s.Justify(s.Center), s.MaxWidth(560), s.Gap(8), s.Margin(8, 0, 0, 0),
			).Children(func() {
				for i, sug := range opts.Suggestions {
					item := sug
					btn := ui.ButtonBase().Style(
						s.Height(34), s.Padding(0, 14), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
						motion.Stagger(i+2),
						theme.Style(func(tok *theme.Tokens) s.Attr {
							return s.Of(
								s.Radius(tok.Radii.Full),
								s.Background(tok.FillSubtle),
								s.TextColor(tok.TextSecondary),
								s.Hover(s.Background(tok.FillActive), s.TextColor(tok.TextPrimary)),
							)
						}),
					).OnClick(func() {
						val := item.Prompt
						if val == "" {
							val = item.Title
						}
						st.Input.Set(val)
					})
					btn.Children(func() {
						ui.Text(item.Title).Style(
							s.SingleLine(true),
							theme.Style(func(tok *theme.Tokens) s.Attr { return s.FontSize(tok.Type.Small) }),
						)
					})
				}
			})
		}
	})
}

func renderMessage(m Message, opts Options) {
	// 外层 Column + Align(Center) 确保 760px 消息流在宽屏严格水平居中（对齐 Web content.css:286）
	ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(8, 20)).Children(func() {
		ui.Box().Style(s.MaxWidth(760), s.Width(s.Fill)).Children(func() {
			if m.Role == RoleUser {
				ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Align(s.End), s.Gap(8)).Children(func() {
					ui.Column().Style(s.MaxWidth(s.Percent(78)), s.Align(s.End), s.Gap(6)).Children(func() {
						if len(m.Attachments) > 0 {
							ui.Row().Style(s.Wrap(true), s.Gap(6), s.Justify(s.End)).Children(func() {
								for _, att := range m.Attachments {
									a := att
									renderAttTile(a, false, nil, opts.OnOpenImage)
								}
							})
						}
						if m.Content != "" {
							ui.Box().Style(
								s.Padding(10, 16), s.Radius(20),
								theme.Style(func(tok *theme.Tokens) s.Attr { return s.Background(tok.FillSubtle) }),
							).Children(func() {
								ui.Text(m.Content).Style(
									s.FontSize(15),
									theme.Style(func(tok *theme.Tokens) s.Attr { return s.TextColor(tok.TextPrimary) }),
								)
							})
						}
					})
					if opts.GroupChat && m.Sender != "" {
						avatars.View(avatars.Options{Seed: m.Sender, Size: 24})
					}
				})
				return
			}

			// 助手回复（左侧无多余外框，正文直铺，克制苹果质感）
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Start), s.Gap(10)).Children(func() {
				if opts.GroupChat && m.Sender != "" {
					avatars.View(avatars.Options{Seed: m.Sender, Size: 24})
				}
				ui.Column().Style(s.Grow(1), s.Shrink(1), s.Gap(4)).Children(func() {
					if opts.GroupChat && m.Sender != "" {
						satin.Micro(m.Sender)
					}
					if m.Thinking && m.Content == "" {
						pulseLoop := ui.Loop(1600*time.Millisecond, ui.Bounce(motion.EaseInOut))
						ui.Row().Style(
							s.Align(s.Center), s.Gap(6),
							ui.LiveOpacity(func() float32 { return 0.45 + 0.55*pulseLoop.Get() }),
						).Children(func() {
							ui.Text("正在思考").Style(
								s.FontSize(15), s.SingleLine(true),
								theme.Style(func(tok *theme.Tokens) s.Attr { return s.TextColor(tok.TextTertiary) }),
							)
						})
					} else if m.Streaming {
						markdown.Stream(m.Content, false)
					} else {
						markdown.View(m.Content)
					}
				})
			})
		})
	})
}

func renderComposer(st *State, opts Options) {
	canSend := ui.NewMemo(func() bool {
		return strings.TrimSpace(st.Input.Get()) != "" || len(st.Attachments.Get()) > 0
	})
	submit := func() {
		if st.Generating.Peek() || !canSend.Peek() {
			return
		}
		text := strings.TrimSpace(st.Input.Peek())
		atts := append([]Attachment(nil), st.Attachments.Peek()...)
		st.Input.Set("")
		st.Attachments.Set(nil)
		if opts.OnSend != nil {
			opts.OnSend(text, atts)
		}
	}

	// 外层 Column + Align(Center) 确保 760px 大圆角输入框在宽屏严格水平居中
	ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(8, 20, 16, 20)).Children(func() {
		comp := ui.Column().Style(
			s.Width(s.Fill), s.MaxWidth(760), s.Radius(24), s.BorderWidth(1), s.Padding(12, 14, 10, 14), s.Gap(8),
			theme.Style(func(tok *theme.Tokens) s.Attr {
				if tok.Dark {
					return s.Of(s.Background(tok.Overlay), s.BorderColor(tok.LineControl))
				}
				return s.Of(
					s.Background(tok.Raised),
					s.BorderColor(tok.LineControl),
					s.Shadow(s.BoxShadow{Y: 8, Blur: 24, Spread: -10, Color: s.RGBA(0, 0, 0, 0.14)}),
				)
			}),
		)
		comp.Children(func() {
			// 顶部上下文栏
			if opts.ContextLabel != "" {
				ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
					icons.View(icons.FileText, 13).Style(theme.Style(func(tok *theme.Tokens) s.Attr {
						return s.TextColor(tok.TextTertiary)
					}))
					satin.Caption(opts.ContextLabel).Style(s.SingleLine(true))
				})
			}

			// 附件预览条
			ui.Show(func() bool { return len(st.Attachments.Get()) > 0 }, func() {
				ui.Row().Style(s.Wrap(true), s.Gap(8)).Children(func() {
					ui.For(st.Attachments, func(a Attachment) string {
						if a.ID != "" {
							return a.ID
						}
						return a.Name
					}, func(a Attachment) {
						att := a
						renderAttTile(att, true, func() {
							cur := st.Attachments.Peek()
							next := make([]Attachment, 0, len(cur))
							for _, item := range cur {
								if item.ID != att.ID || item.Name != att.Name {
									next = append(next, item)
								}
							}
							st.Attachments.Set(next)
						}, opts.OnOpenImage)
					})
				})
			})

			// 输入框
			ui.TextInputBase(st.Input).
				Placeholder("输入消息").
				OnSubmit(submit).
				FocusRing(false).
				Style(
					s.Width(s.Fill), s.MinHeight(28),
					theme.Style(func(tok *theme.Tokens) s.Attr {
						return s.Of(
							s.FontSize(tok.Type.Body),
							s.TextColor(tok.TextPrimary),
							s.PlaceholderColor(tok.TextDisabled),
						)
					}),
				)

			// 底部工具行（单行永不折行，对应 Web #31）
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(6), s.Shrink(1)).Children(func() {
					if opts.OnAttach != nil {
						satin.IconButton(icons.Paperclip, "添加附件", satin.IconButtonOptions{Size: satin.SizeSM, OnClick: opts.OnAttach})
					}
					if len(opts.Models) > 0 {
						renderModelMenu(st, opts.Models)
					}
					if opts.Permission != "" {
						satin.Badge(opts.Permission, satin.BadgeOptions{Tone: satin.ToneNeutral})
					}
				})

				// 中性墨色发送 ↔ 停止按钮（交叉淡入缩放，绝不用危险红，绝无外圈转圈，对应 Web #33）
				renderSendStopButton(st.Generating, canSend, submit, opts.OnStop)
			})
		})
	})
}

func renderModelMenu(st *State, models []ModelOption) {
	winSize := ui.Current().Size()
	type menuKey struct {
		modelID string
		narrow  bool
	}
	ui.DynamicOn(func() menuKey {
		return menuKey{modelID: st.ModelID.Get(), narrow: winSize.Get().Width < 520}
	}, func(k menuKey) {
		curLabel := models[0].Label
		if k.narrow && models[0].Short != "" {
			curLabel = models[0].Short
		}
		for _, m := range models {
			if m.ID == k.modelID {
				curLabel = m.Label
				if k.narrow && m.Short != "" {
					curLabel = m.Short
				}
				break
			}
		}
		items := make([]satin.MenuItemDef, 0, len(models))
		for _, m := range models {
			id := m.ID
			ic := icons.Def("")
			if id == k.modelID {
				ic = icons.Check
			}
			items = append(items, satin.MenuItemDef{
				Label: m.Label,
				Icon:  ic,
				OnClick: func() {
					st.ModelID.Set(id)
				},
			})
		}
		satin.MenuButton(curLabel, st.ModelOpen, items, satin.ButtonOptions{Variant: satin.ButtonGhost, Size: satin.SizeSM})
	})
}

func renderSendStopButton(generating *ui.Signal[bool], canSend *ui.Memo[bool], onSend, onStop func()) {
	isActive := func() bool {
		return generating.Get() || canSend.Get()
	}
	btnLabel := func() string {
		if generating.Get() {
			return "停止"
		}
		return "发送"
	}

	stopT := ui.AnimateTo(func() float32 {
		return boolFloat(generating.Get())
	}, ui.Animation{Duration: motion.DurationInstant, Ease: motion.EaseOutStrong})

	btn := ui.ButtonBase().
		Label(btnLabel).
		Tooltip(btnLabel).
		Disabled(func() bool { return !isActive() }).
		Style(
			s.Width(32), s.Height(32), s.Radius(16),
			s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
			motion.ButtonTransition(),
			theme.Style(func(tok *theme.Tokens) s.Attr {
				if !isActive() {
					return s.Of(
						s.Background(tok.FillActive),
						s.TextColor(tok.TextDisabled),
						s.Cursor(s.CursorNotAllowed),
					)
				}
				return s.Of(
					s.Background(tok.BtnPrimary),
					s.TextColor(tok.BtnOnPrimary),
					s.Cursor(s.CursorPointer),
					s.Hover(s.Background(tok.BtnPrimaryHover)),
					s.Pressed(s.Background(tok.BtnPrimaryActive), s.Scale(0.96)),
				)
			}),
		).
		OnClick(func() {
			if generating.Peek() {
				if onStop != nil {
					onStop()
				}
			} else if canSend.Peek() && onSend != nil {
				onSend()
			}
		})

	btn.Children(func() {
		// 发送箭头图层
		ui.Box().Style(
			s.Position(s.Absolute), s.Width(s.Fill), s.Height(s.Fill),
			s.Align(s.Center), s.Justify(s.Center),
			ui.LiveOpacity(func() float32 { return 1 - stopT.Get() }),
			ui.LivePose(func() s.Transform {
				sc := 1 - 0.25*stopT.Get()
				return s.Transform{Scale: sc}
			}),
		).Children(func() {
			icons.View(icons.ArrowUp, 15)
		})
		// 停止实心方块图层
		ui.Box().Style(
			s.Position(s.Absolute), s.Width(s.Fill), s.Height(s.Fill),
			s.Align(s.Center), s.Justify(s.Center),
			ui.LiveOpacity(stopT),
			ui.LivePose(func() s.Transform {
				sc := 0.75 + 0.25*stopT.Get()
				return s.Transform{Scale: sc}
			}),
		).Children(func() {
			ui.Box().Style(
				s.Width(10), s.Height(10), s.Radius(2),
				theme.Style(func(tok *theme.Tokens) s.Attr {
					if !isActive() {
						return s.Background(tok.TextDisabled)
					}
					return s.Background(tok.BtnOnPrimary)
				}),
			)
		})
	})
}

func renderAttTile(att Attachment, removable bool, onRemove func(), onOpen func(Attachment)) {
	attrs := []s.Attr{
		s.Height(40), s.Padding(4, 8), s.BorderWidth(1),
		s.Align(s.Center), s.Direction(s.Horizontal), s.Gap(6), s.NoShrink(true),
		theme.Style(func(tok *theme.Tokens) s.Attr {
			return s.Of(s.Radius(tok.Radii.MD), s.Background(tok.Sunken), s.BorderColor(tok.LineSubtle))
		}),
	}
	if onOpen != nil && att.Kind == "image" {
		attrs = append(attrs, s.Cursor(s.CursorPointer))
	}
	tile := ui.Box().Style(attrs...)
	if onOpen != nil && att.Kind == "image" {
		tile.OnClick(func() { onOpen(att) })
	}
	tile.Children(func() {
		if att.Thumb != nil {
			ui.Image(att.Thumb).Fit(ui.Cover).Style(s.Width(28), s.Height(28), s.Radius(4), s.Overflow(s.Clip))
		} else if att.Kind == "image" {
			icons.View(icons.Image, 15).Style(theme.Style(func(tok *theme.Tokens) s.Attr {
				return s.TextColor(tok.TextSecondary)
			}))
		} else {
			icons.View(icons.FileText, 15).Style(theme.Style(func(tok *theme.Tokens) s.Attr {
				return s.TextColor(tok.TextSecondary)
			}))
		}
		ui.Text(att.Name).Style(
			s.MaxWidth(120), s.SingleLine(true),
			theme.Style(func(tok *theme.Tokens) s.Attr {
				return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextPrimary))
			}),
		)
		if removable && onRemove != nil {
			satin.IconButton(icons.X, "移除附件", satin.IconButtonOptions{Size: satin.SizeSM, OnClick: onRemove})
		}
	})
}

func boolFloat(b bool) float32 {
	if b {
		return 1
	}
	return 0
}
