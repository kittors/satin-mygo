package satin

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/kittors/satin-mygo/icons"
	"github.com/kittors/satin-mygo/motion"
	"github.com/kittors/satin-mygo/theme"
)

// DialogOptions 模态对话框选项。
type DialogOptions struct {
	Title    string
	Subtitle string
	Width    float32 // 默认 460
	Footer   func()  // 底部操作按钮区（右对齐）
}

// Dialog 模态对话框（基于 DialogBase：柔和遮罩、E2 阴影、Esc 与点击外侧自动关闭、平滑出入动效）。
func Dialog(c *ui.Context, open *bool, opts DialogOptions, body func()) ui.Element {
	if open == nil {
		return ui.Element{}
	}
	tok := theme.Of(c)
	w := opts.Width
	if w <= 0 {
		w = 460
	}
	return ui.DialogBase(c, open, func(backdrop, panel ui.Element) {
		backdrop.Background(tok.Scrim)
		panel = panel.
			Width(w).
			MaxWidthPercent(92).
			Radius(tok.Radii.XL).
			Background(tok.Overlay).
			Border(1, tok.CardLine).
			Padding(20).
			Gap(16).
			Transition(motion.Dialog())
		theme.ApplyShadows(panel, tok.Shadow.E2)

		panel.Children(func() {
			if opts.Title != "" || opts.Subtitle != "" {
				ui.Row(c).AlignItems(ui.Start).Justify(ui.SpaceBetween).Gap(12).Children(func() {
					ui.Column(c).Gap(3).Grow(1).Shrink(1).Children(func() {
						if opts.Title != "" {
							H3(c, opts.Title)
						}
						if opts.Subtitle != "" {
							Caption(c, opts.Subtitle)
						}
					})
					IconButton(c, icons.X, "关闭弹窗", IconButtonOptions{
						Size: SizeSM,
						OnClick: func() {
							*open = false
						},
					})
				})
			}
			if body != nil {
				ui.Column(c).Gap(12).Children(body)
			}
			if opts.Footer != nil {
				ui.Row(c).AlignItems(ui.Center).Justify(ui.End).Gap(8).Margin(4, 0, 0, 0).Children(opts.Footer)
			}
		})
	})
}

// ConfirmOptions 确认弹窗配置。
type ConfirmOptions struct {
	Title        string
	Message      string
	ConfirmLabel string
	CancelLabel  string
	Danger       bool
	OnConfirm    func()
}

// Confirm 标准二次确认对话框（破坏性操作使用 Danger 红色主按钮，其余使用中性墨色）。
func Confirm(c *ui.Context, open *bool, opts ConfirmOptions) ui.Element {
	okLbl := opts.ConfirmLabel
	if okLbl == "" {
		okLbl = "确认"
	}
	cancelLbl := opts.CancelLabel
	if cancelLbl == "" {
		cancelLbl = "取消"
	}
	variant := ButtonPrimary
	if opts.Danger {
		variant = ButtonDanger
	}
	return Dialog(c, open, DialogOptions{
		Title: opts.Title,
		Width: 400,
		Footer: func() {
			Button(c, cancelLbl, ButtonOptions{
				Variant: ButtonOutline,
				OnClick: func() { *open = false },
			})
			Button(c, okLbl, ButtonOptions{
				Variant: variant,
				OnClick: func() {
					*open = false
					if opts.OnConfirm != nil {
						opts.OnConfirm()
					}
				},
			})
		},
	}, func() {
		if opts.Message != "" {
			Secondary(c, opts.Message)
		}
	})
}

// DrawerOptions 侧滑抽屉配置。
type DrawerOptions struct {
	Title  string
	Width  float32 // 默认 380
	Left   bool    // false=右侧滑入（默认），true=左侧滑入
	Footer func()
}

// Drawer 侧滑抽屉面板（基于 DialogBase，支持 Esc 与遮罩点击关闭、平滑滑入滑出）。
func Drawer(c *ui.Context, open *bool, opts DrawerOptions, body func()) ui.Element {
	if open == nil {
		return ui.Element{}
	}
	tok := theme.Of(c)
	w := opts.Width
	if w <= 0 {
		w = 380
	}
	return ui.DialogBase(c, open, func(backdrop, panel ui.Element) {
		backdrop.Background(tok.Scrim)
		panel = panel.
			Absolute().Top(0).Bottom(0).
			Width(w).
			MaxWidthPercent(90).
			Background(tok.Overlay).
			Padding(20).
			Gap(16).
			Transition(motion.Drawer(!opts.Left))
		if opts.Left {
			panel = panel.Left(0).BorderWidth(0, 1, 0, 0).BorderColor(tok.CardLine)
		} else {
			panel = panel.Right(0).BorderWidth(0, 0, 0, 1).BorderColor(tok.CardLine)
		}
		theme.ApplyShadows(panel, tok.Shadow.E2)

		panel.Children(func() {
			ui.Row(c).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(12).Children(func() {
				H3(c, opts.Title)
				IconButton(c, icons.X, "关闭抽屉", IconButtonOptions{
					Size:    SizeSM,
					OnClick: func() { *open = false },
				})
			})
			Divider(c)
			ScrollArea(c, func() {
				if body != nil {
					ui.Column(c).Gap(12).Children(body)
				}
			}).Grow(1)
			if opts.Footer != nil {
				Divider(c)
				ui.Row(c).AlignItems(ui.Center).Justify(ui.End).Gap(8).Children(opts.Footer)
			}
		})
	})
}

// Popover 锚点弹出面板（自动贴靠并在窗口边界自动翻边防裁切）。
func Popover(c *ui.Context, anchor ui.Element, open *bool, width float32, fn func()) ui.Element {
	if open == nil {
		return ui.Element{}
	}
	tok := theme.Of(c)
	return ui.PopoverBase(c, anchor, open, func(panel ui.Element) {
		if width > 0 {
			panel = panel.Width(width)
		}
		panel = panel.
			Padding(12).
			Gap(8).
			Radius(tok.Radii.LG).
			Background(tok.Overlay).
			Border(1, tok.CardLine).
			Transition(motion.Popover())
		theme.ApplyShadows(panel, tok.Shadow.E1)
		panel.Children(fn)
	})
}

// Popconfirm 挂靠在触发元素旁边的轻量二次确认气泡（适合删除行等操作，不弹出整屏遮罩）。
func Popconfirm(c *ui.Context, anchor ui.Element, open *bool, message string, danger bool, onConfirm func()) ui.Element {
	if open == nil {
		return ui.Element{}
	}
	variant := ButtonPrimary
	if danger {
		variant = ButtonDanger
	}
	return Popover(c, anchor, open, 250, func() {
		ui.Row(c).AlignItems(ui.Start).Gap(8).Children(func() {
			ic := icons.Info
			col := theme.Of(c).TextSecondary
			if danger {
				ic = icons.TriangleAlert
				col = theme.Of(c).Danger
			}
			icons.View(c, ic, 15, col)
			ui.Text(c, message).FontSize(theme.Of(c).Type.Small).TextColor(theme.Of(c).TextPrimary).Grow(1).Shrink(1)
		})
		ui.Row(c).Justify(ui.End).Gap(6).Children(func() {
			Button(c, "取消", ButtonOptions{
				Variant: ButtonGhost,
				Size:    SizeSM,
				OnClick: func() { *open = false },
			})
			Button(c, "确定", ButtonOptions{
				Variant: variant,
				Size:    SizeSM,
				OnClick: func() {
					*open = false
					if onConfirm != nil {
						onConfirm()
					}
				},
			})
		})
	})
}

// MenuItemDef 下拉菜单条目定义。
type MenuItemDef struct {
	Label     string
	Icon      icons.Def
	Shortcut  string
	Danger    bool
	Disabled  bool
	Separator bool // true 时渲染一条分隔线
	OnClick   func()
}

// MenuButton 带 Satin 浮层菜单的按钮（支持键盘导航、快捷键提示与危险项）。
func MenuButton(c *ui.Context, label string, open *bool, items []MenuItemDef, opts ...ButtonOptions) ui.Element {
	tok := theme.Of(c)
	parts := ui.MenuBase(c, open)
	var bo ButtonOptions
	if len(opts) > 0 {
		bo = opts[0]
	}
	padX, fs, icSz, height, rad := buttonMetrics(bo.Size, tok)
	bg, fg, border := buttonColors(tok, bo.Variant, parts.Trigger.Hovered(), parts.Trigger.Pressed(), bo.Disabled)
	parts.Trigger.
		Height(height).
		Padding(0, padX).
		AlignItems(ui.Center).
		Justify(ui.Center).
		Gap(6).
		Radius(rad).
		Background(bg).
		Shrink(0).
		Cursor(ui.CursorPointer).
		Transition(motion.HoverColors())
	if border.A > 0 {
		parts.Trigger.Border(1, border)
	}
	parts.Trigger.Children(func() {
		if bo.Icon != "" {
			icons.View(c, bo.Icon, icSz, fg)
		}
		ui.Text(c, label).FontSize(fs).FontWeight(500).TextColor(fg).SingleLine()
		icons.View(c, icons.ChevronDown, 13, fg)
	})

	parts.Popup(func(panel ui.Element) {
		panel = panel.
			MinWidth(176).
			Padding(4).
			Gap(2).
			Radius(tok.Radii.LG).
			Background(tok.MenuBg).
			Border(1, tok.CardLine).
			Transition(motion.Popover())
		theme.ApplyShadows(panel, tok.Shadow.Menu)
		panel.Children(func() {
			for _, item := range items {
				if item.Separator {
					ui.Box(c).Padding(3, 6).Children(func() { Divider(c) })
					continue
				}
				it := parts.Item().
					Disabled(item.Disabled).
					Padding(6, 10).
					Gap(8).
					Radius(tok.Radii.SM).
					AlignItems(ui.Center).
					Justify(ui.SpaceBetween).
					Cursor(ui.CursorPointer).
					Transition(motion.HoverColors())
				textCol := tok.TextPrimary
				if item.Danger {
					textCol = tok.Danger
				}
				if it.Hovered() && !item.Disabled {
					if item.Danger {
						it = it.Background(tok.BtnDangerSoft)
					} else {
						it = it.Background(tok.FillHover)
					}
				}
				if item.Disabled {
					it = it.Opacity(0.45).Cursor(ui.CursorNotAllowed)
				}
				it.Children(func() {
					ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
						if item.Icon != "" {
							icons.View(c, item.Icon, 14, textCol)
						}
						ui.Text(c, item.Label).FontSize(tok.Type.Small).TextColor(textCol).SingleLine()
					})
					if item.Shortcut != "" {
						Kbd(c, item.Shortcut)
					}
				})
				if !item.Disabled && it.Clicked() && item.OnClick != nil {
					item.OnClick()
				}
			}
		})
	})

	return parts.Trigger
}

// Tooltip 为目标元素挂接 Satin 反色悬停提示（自动避边，Esc 收起）。
func Tooltip(c *ui.Context, anchor ui.Element, text string, shortcut ...string) ui.Element {
	if text == "" {
		return ui.Element{}
	}
	tok := theme.Of(c)
	return ui.TooltipBase(c, anchor, func(tip ui.Element) {
		tip = tip.
			Padding(5, 9).
			Radius(tok.Radii.SM).
			Background(tok.TooltipBg).
			Transition(motion.Tooltip())
		theme.ApplyShadows(tip, tok.Shadow.Tooltip)
		tip.Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
				ui.Text(c, text).FontSize(tok.Type.Caption).TextColor(tok.TooltipFg).SingleLine()
				if len(shortcut) > 0 && shortcut[0] != "" {
					ui.Text(c, shortcut[0]).Font(tok.Mono).FontSize(tok.Type.Micro).TextColor(tok.TooltipFg.Alpha(0.75)).SingleLine()
				}
			})
		})
	})
}

// CmdItem 命令面板条目。
type CmdItem struct {
	ID       string
	Group    string
	Title    string
	Keywords string
	Icon     icons.Def
	Shortcut string
	Action   func()
}

// CmdK 命令面板（⌘K 唤起，顶部输入实时过滤、无结果克制空态、点击或回车执行并关闭）。
func CmdK(c *ui.Context, open *bool, query *string, items []CmdItem) ui.Element {
	if open == nil {
		return ui.Element{}
	}
	tok := theme.Of(c)
	return ui.DialogBase(c, open, func(backdrop, panel ui.Element) {
		backdrop.Background(tok.Scrim)
		panel = panel.
			Width(520).
			MaxWidthPercent(92).
			MaxHeight(440).
			Radius(tok.Radii.XL).
			Background(tok.Overlay).
			Border(1, tok.CardLine).
			Clip().
			Transition(motion.Dialog())
		theme.ApplyShadows(panel, tok.Shadow.E2)

		q := ""
		if query != nil {
			q = strings.ToLower(strings.TrimSpace(*query))
		}
		var matched []CmdItem
		for _, it := range items {
			if q == "" ||
				strings.Contains(strings.ToLower(it.Title), q) ||
				strings.Contains(strings.ToLower(it.Group), q) ||
				strings.Contains(strings.ToLower(it.Keywords), q) {
				matched = append(matched, it)
			}
		}

		panel.Children(func() {
			// 搜索栏
			ui.Row(c).AlignItems(ui.Center).Gap(8).Padding(12, 14).BorderWidth(0, 0, 1, 0).BorderColor(tok.LineSubtle).Children(func() {
				icons.View(c, icons.Search, 16, tok.TextTertiary)
				inp := ui.TextInputBase(c, query).
					Grow(1).
					Height(24).
					FontSize(tok.Type.Body).
					TextColor(tok.TextPrimary).
					Placeholder("输入命令或页面名称").
					PlaceholderColor(tok.TextDisabled).
					AutoFocus().
					FocusRing(false)
				Kbd(c, "Esc")
				if inp.Submitted() && len(matched) > 0 {
					*open = false
					if matched[0].Action != nil {
						matched[0].Action()
					}
				}
			})

			// 匹配列表
			ScrollArea(c, func() {
				ui.Column(c).Padding(6).Gap(2).Children(func() {
					if len(matched) == 0 {
						Empty(c, EmptyOptions{Icon: icons.Search, Title: "没有匹配的命令"})
						return
					}
					lastGroup := ""
					for _, it := range matched {
						if it.Group != "" && it.Group != lastGroup {
							lastGroup = it.Group
							ui.Box(c).Padding(6, 10, 2, 10).Children(func() {
								Micro(c, it.Group)
							})
						}
						item := it
						row := ui.ButtonBase(c).
							FillWidth().
							AlignItems(ui.Center).
							Justify(ui.SpaceBetween).
							Padding(8, 10).
							Radius(tok.Radii.MD).
							Cursor(ui.CursorPointer).
							Transition(motion.HoverColors())
						if row.Hovered() {
							row.Background(tok.FillHover)
						}
						row.Children(func() {
							ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
								if item.Icon != "" {
									icons.View(c, item.Icon, 15, tok.TextSecondary)
								}
								ui.Text(c, item.Title).FontSize(tok.Type.Small).TextColor(tok.TextPrimary).SingleLine()
							})
							if item.Shortcut != "" {
								Kbd(c, item.Shortcut)
							}
						})
						if row.Clicked() {
							*open = false
							if item.Action != nil {
								item.Action()
							}
						}
					}
				})
			}).MaxHeight(340)
		})
	})
}

// ToastCard 渲染独立轻提示卡片（对齐 Web feedback.css .sn-toast-in：40px 高、12px 圆角、深底高对比语义色、带柔和底的动作按钮）。
func ToastCard(c *ui.Context, tone Tone, message string, actionLabel string, onAction func()) ui.Element {
	tok := theme.Of(c)
	ic := icons.Info
	icCol := ui.RGBA(255, 255, 255, 0.72)
	switch tone {
	case ToneSuccess:
		ic, icCol = icons.CircleCheck, ui.Hex("#30d158")
	case ToneWarning:
		ic, icCol = icons.TriangleAlert, ui.Hex("#ffd60a")
	case ToneDanger:
		ic, icCol = icons.CircleAlert, ui.Hex("#ff6961")
	}
	padR := float32(14)
	if actionLabel != "" {
		padR = 6
	}
	el := ui.Row(c).
		Height(40).
		AlignItems(ui.Center).
		Gap(10).
		Padding(0, padR, 0, 12).
		Radius(tok.Radii.LG).
		Background(tok.TooltipBg).
		Shrink(0).
		Transition(motion.SmallFade())
	if tok.Dark {
		el = el.Border(1, ui.RGBA(255, 255, 255, 0.09))
	}
	el = el.Shadow(0, 10, 26, 0, ui.RGBA(0, 0, 0, 0.18)).Shadow(0, 2, 6, 0, ui.RGBA(0, 0, 0, 0.08))
	el.Children(func() {
		icons.View(c, ic, 16, icCol)
		ui.Text(c, message).FontSize(tok.Type.Small).FontWeight(500).TextColor(tok.TooltipFg).SingleLine()
		if actionLabel != "" {
			b := ui.ButtonBase(c).
				Height(28).
				Padding(0, 10).
				Center().
				Radius(tok.Radii.MD).
				Background(ui.RGBA(255, 255, 255, 0.11)).
				Cursor(ui.CursorPointer).
				Transition(motion.HoverColors())
			if b.Hovered() {
				b = b.Background(ui.RGBA(255, 255, 255, 0.18))
			}
			b.Children(func() {
				ui.Text(c, actionLabel).FontSize(tok.Type.Small).FontWeight(600).TextColor(tok.TooltipFg).SingleLine()
			})
			if b.Clicked() && onAction != nil {
				onAction()
			}
		}
	})
	return el
}

// NotifyCard 渲染右上角通知卡片（对齐 Web feedback.css .sn-notif：360px 宽、32×32 图标底块、整齐标题时间行）。
func NotifyCard(c *ui.Context, tone Tone, title, message, timeText string, onClose func()) ui.Element {
	tok := theme.Of(c)
	ic := icons.Bell
	icCol := tok.TextSecondary
	switch tone {
	case ToneSuccess:
		ic, icCol = icons.CircleCheck, tok.SuccessText()
	case ToneWarning:
		ic, icCol = icons.TriangleAlert, tok.Warning
	case ToneDanger:
		ic, icCol = icons.CircleAlert, tok.DangerText()
	}
	el := ui.Row(c).
		Width(360).
		AlignItems(ui.Start).
		Gap(12).
		Padding(12, 14, 12, 12).
		Radius(tok.Radii.LG).
		Background(tok.Overlay).
		Border(1, tok.CardLine).
		Transition(motion.SmallFade())
	el = el.Shadow(0, 8, 24, 0, ui.RGBA(0, 0, 0, 0.10))
	el.Children(func() {
		ui.Box(c).
			Size(32, 32).
			Radius(tok.Radii.MD).
			Background(tok.FillSubtle).
			Center().
			Shrink(0).
			Children(func() {
				icons.View(c, ic, 16, icCol)
			})
		ui.Column(c).Gap(2).Grow(1).Shrink(1).Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
				ui.Text(c, title).FontSize(tok.Type.Small).FontWeight(600).TextColor(tok.TextPrimary).SingleLine().Grow(1).Shrink(1)
				ui.Row(c).AlignItems(ui.Center).Gap(4).Shrink(0).Children(func() {
					if timeText != "" {
						Caption(c, timeText).SingleLine()
					}
					if onClose != nil {
						IconButton(c, icons.X, "关闭通知", IconButtonOptions{Size: SizeSM, OnClick: onClose})
					}
				})
			})
			if message != "" {
				Secondary(c, message)
			}
		})
	})
	return el
}
