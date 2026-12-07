package satin

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/kittors/satin-mygo/icons"
	"github.com/kittors/satin-mygo/motion"
	"github.com/kittors/satin-mygo/theme"
)

// DialogOptions 模态对话框选项。
type DialogOptions struct {
	Title         string
	Subtitle      string
	Width         float32 // 默认 440
	BackdropNudge bool    // true 时点击遮罩不误关，而是按 Satin overlay.js 轻轻顶一下（scale 1 → 1.016 → 1）
	NoDrag        bool    // true 时禁用标题栏拖拽移动
	Footer        func()  // 底部操作按钮区（右对齐）
}

type dialogMotionState struct {
	drag      ui.Point
	resetting bool
	nudge     motion.NudgeTracker
}

// Dialog 模态对话框（严格对齐 Satin overlay.css + overlay.js：
// 平级 Overlay 遮罩 200ms/180ms 独立淡入淡出 + 面板 300ms EaseOutStrong 缩放落定 / 180ms EaseIn 原路缩回；
// 标题栏支持拖拽移动与双击平滑复位；支持点击遮罩关闭或轻轻顶一下反馈）。
func Dialog(c *ui.Context, open *bool, opts DialogOptions, body func()) ui.Element {
	if open == nil || !*open {
		return ui.Element{}
	}
	tok := theme.Of(c)
	w := opts.Width
	if w <= 0 {
		w = 440
	}
	baseKey := fmt.Sprintf("sn-dlg-%p", open)

	var panelEl ui.Element
	ui.Overlay(c, func() {
		// 直接子节点 1：独立压暗遮罩（父为 Overlay，100% 触发 Enter 200ms EaseOut 与 Exit 180ms EaseIn）
		ui.Box(c).
			Key(baseKey + "-scrim").
			Absolute().
			Left(0).Top(0).Right(0).Bottom(0).
			Background(tok.Scrim).
			Transition(motion.BackdropFade())

		// 直接子节点 2：全屏透明居中模态容器（父为 Overlay，100% 触发 Enter 300ms 与 Exit 180ms，同时承载 Modal 焦点环与 Esc）
		host := ui.Box(c).
			Key(baseKey + "-host").
			Absolute().
			Left(0).Top(0).Right(0).Bottom(0).
			Center().
			Modal().
			Transition(motion.Dialog())

		if host.OverlayShortcut(0, ui.KeyEscape) {
			*open = false
		}

		st := ui.Local(host, "sn-dlg-st", func() dialogMotionState {
			return dialogMotionState{}
		})
		now := c.Now()
		nudgeScale, nudging := st.nudge.Sample(now)
		if nudging && !motion.Reduced(c) {
			c.AnimationFrame()
		} else {
			nudgeScale = 1
		}

		// 标题栏拖拽紧跟指针零滞后，仅双击标题栏归位时播 240ms EaseOpen 平滑回中
		animDur := time.Duration(0)
		if st.resetting {
			animDur = 240 * time.Millisecond
		}
		tx := host.AnimateWith("sn-dlg-tx", st.drag.X, animDur, motion.EaseOpen)
		ty := host.AnimateWith("sn-dlg-ty", st.drag.Y, animDur, motion.EaseOpen)
		if motion.Reduced(c) || !st.resetting {
			tx, ty = st.drag.X, st.drag.Y
		}
		if st.resetting && tx == st.drag.X && ty == st.drag.Y {
			st.resetting = false
		}

		host.Children(func() {
			panel := ui.Column(c).
				Key(baseKey + "-panel").
				Role(ui.RoleDialog).
				Label(opts.Title).
				AlignItems(ui.Stretch).
				Width(w).
				MaxWidthPercent(92).
				Radius(tok.Radii.XL).
				Background(tok.Overlay).
				Border(1, tok.CardLine).
				Clip().
				Translate(tx, ty).
				Scale(nudgeScale, nudgeScale).
				TransformOrigin(0.5, 0.5)
			theme.ApplyShadows(panel, tok.Shadow.E2)
			panelEl = panel

			panel.Children(func() {
				if opts.Title != "" || opts.Subtitle != "" {
					hd := ui.Row(c).
						Key(baseKey + "-hd").
						FillWidth().
						Padding(20, 20, 0, 20).
						AlignItems(ui.Start).
						Justify(ui.SpaceBetween).
						Gap(12)
					if !opts.NoDrag {
						vw, vh := c.Size()
						maxX := max(float32(40), (vw-w)/2-16)
						maxY := max(float32(40), vh*0.32)
						bounds := ui.Rect{X: -maxX, Y: -maxY, W: maxX * 2, H: maxY * 2}
						hd = hd.Draggable(&st.drag, ui.DraggableOptions{Bounds: &bounds, Rigid: true})
						if hd.Dragging() {
							hd = hd.Cursor(ui.CursorGrabbing)
							st.resetting = false
							tx, ty = st.drag.X, st.drag.Y
						} else {
							hd = hd.Cursor(ui.CursorGrab)
						}
						if hd.DoubleClicked() {
							st.drag = ui.Point{}
							st.resetting = true
						}
					}
					hd.Children(func() {
						ui.Column(c).Gap(4).Grow(1).Shrink(1).Children(func() {
							if opts.Title != "" {
								H2(c, opts.Title)
							}
							if opts.Subtitle != "" {
								Secondary(c, opts.Subtitle)
							}
						})
						IconButton(c, icons.X, "关闭弹窗", IconButtonOptions{
							Size:  SizeSM,
							Round: true,
							OnClick: func() {
								*open = false
							},
						})
					})
				}
				if body != nil {
					padB := float32(20)
					if opts.Footer != nil {
						padB = 4
					}
					ui.Column(c).
						FillWidth().
						Padding(16, 20, padB, 20).
						Gap(14).
						Children(body)
				}
				if opts.Footer != nil {
					ui.Row(c).
						FillWidth().
						Padding(16, 20, 20, 20).
						AlignItems(ui.Center).
						Justify(ui.End).
						Gap(8).
						Children(opts.Footer)
				}
			})

			// 拖拽中的实时零滞后位置覆盖
			if !opts.NoDrag {
				panel = panel.Translate(tx, ty)
			}
			if panel.PressedOutside() {
				if opts.BackdropNudge {
					st.nudge.Trigger(now)
					c.AnimationFrame()
				} else {
					*open = false
				}
			}
		})
	})
	return panelEl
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

// Confirm 标准二次确认对话框（对齐 Web overlay.css .sn-dlg-icon：
// 破坏性操作自动呈现 36×36 柔红警示图标槽 + 危险主按钮，点击背景默认轻顶防误触，与 Satin 双向微动效一致）。
func Confirm(c *ui.Context, open *bool, opts ConfirmOptions) ui.Element {
	if open == nil || !*open {
		return ui.Element{}
	}
	okLbl := opts.ConfirmLabel
	if okLbl == "" {
		okLbl = "确认"
	}
	cancelLbl := opts.CancelLabel
	if cancelLbl == "" {
		cancelLbl = "取消"
	}
	if !opts.Danger {
		return Dialog(c, open, DialogOptions{
			Title: opts.Title,
			Width: 420,
			Footer: func() {
				Button(c, cancelLbl, ButtonOptions{
					Variant: ButtonOutline,
					OnClick: func() { *open = false },
				})
				Button(c, okLbl, ButtonOptions{
					Variant: ButtonPrimary,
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

	tok := theme.Of(c)
	baseKey := fmt.Sprintf("sn-cfm-%p", open)
	var panelEl ui.Element
	ui.Overlay(c, func() {
		ui.Box(c).
			Key(baseKey + "-scrim").
			Absolute().
			Left(0).Top(0).Right(0).Bottom(0).
			Background(tok.Scrim).
			Transition(motion.BackdropFade())

		host := ui.Box(c).
			Key(baseKey + "-host").
			Absolute().
			Left(0).Top(0).Right(0).Bottom(0).
			Center().
			Modal().
			Transition(motion.Dialog())

		if host.OverlayShortcut(0, ui.KeyEscape) {
			*open = false
		}

		st := ui.Local(host, "sn-cfm-st", func() dialogMotionState {
			return dialogMotionState{}
		})
		now := c.Now()
		nudgeScale, nudging := st.nudge.Sample(now)
		if nudging && !motion.Reduced(c) {
			c.AnimationFrame()
		} else {
			nudgeScale = 1
		}

		host.Children(func() {
			panel := ui.Column(c).
				Key(baseKey + "-panel").
				Role(ui.RoleAlertDialog).
				Label(opts.Title).
				AlignItems(ui.Stretch).
				Width(420).
				MaxWidthPercent(92).
				Radius(tok.Radii.XL).
				Background(tok.Overlay).
				Border(1, tok.CardLine).
				Clip().
				Scale(nudgeScale, nudgeScale).
				TransformOrigin(0.5, 0.5)
			theme.ApplyShadows(panel, tok.Shadow.E2)
			panelEl = panel

			panel.Children(func() {
				ui.Row(c).
					FillWidth().
					Padding(20, 20, 4, 20).
					AlignItems(ui.Start).
					Gap(12).
					Children(func() {
						ui.Box(c).
							Size(36, 36).
							Radius(18).
							Background(tok.BtnDangerSoft).
							Center().
							Shrink(0).
							Children(func() {
								icons.View(c, icons.TriangleAlert, 18, tok.Danger)
							})
						ui.Column(c).Gap(6).Grow(1).Shrink(1).Children(func() {
							if opts.Title != "" {
								H2(c, opts.Title)
							}
							if opts.Message != "" {
								ui.Text(c, opts.Message).
									FontSize(tok.Type.Small).
									LineHeight(1.55).
									TextColor(tok.TextSecondary)
							}
						})
					})
				ui.Row(c).
					FillWidth().
					Padding(16, 20, 20, 20).
					AlignItems(ui.Center).
					Justify(ui.End).
					Gap(8).
					Children(func() {
						Button(c, cancelLbl, ButtonOptions{
							Variant: ButtonOutline,
							OnClick: func() { *open = false },
						})
						Button(c, okLbl, ButtonOptions{
							Variant: ButtonDanger,
							OnClick: func() {
								*open = false
								if opts.OnConfirm != nil {
									opts.OnConfirm()
								}
							},
						})
					})
			})

			// 破坏性确认弹窗点背景默认轻顶一下（防误关），同时 Esc 与取消钮均可正常退出
			if panel.PressedOutside() {
				st.nudge.Trigger(now)
				c.AnimationFrame()
			}
		})
	})
	return panelEl
}

// DrawerOptions 侧滑抽屉配置。
type DrawerOptions struct {
	Title  string
	Width  float32 // 默认 400
	Left   bool    // false=右侧滑入（默认），true=左侧滑入
	Footer func()
}

// Drawer 悬浮大圆角侧滑抽屉面板（严格对齐 Satin overlay.css .sn-drawer：
// 平级 Overlay 轻压暗遮罩 200ms/180ms 淡入淡出 + 抽屉面板全程不透明整块从右/左边缘完整滑入 320ms EaseOpen / 滑出 220ms EaseIn；
// 四边 8px 悬浮呼吸缝、16px 大圆角、E2 阴影、零头尾切豆腐分割线）。
func Drawer(c *ui.Context, open *bool, opts DrawerOptions, body func()) ui.Element {
	if open == nil || !*open {
		return ui.Element{}
	}
	tok := theme.Of(c)
	w := opts.Width
	if w <= 0 {
		w = 400
	}
	scrim := ui.RGBA(0, 0, 0, 0.20)
	if tok.Dark {
		scrim = ui.RGBA(0, 0, 0, 0.48)
	}
	baseKey := fmt.Sprintf("sn-drw-%p", open)

	var panelEl ui.Element
	ui.Overlay(c, func() {
		// 直接子节点 1：轻压暗遮罩（独立 200ms EaseOut 淡入 / 180ms EaseIn 淡出，并拦截底层穿透点击）
		ui.Box(c).
			Key(baseKey + "-scrim").
			Absolute().
			Left(0).Top(0).Right(0).Bottom(0).
			Background(scrim).
			Transition(motion.BackdropFade())

		// 直接子节点 2：全高贴边抽屉面板（0px 顶底缝隙避免切碎底层顶栏按钮，保留精致 1px 边线与 E2 柔影）
		panel := ui.Column(c).
			Key(baseKey + "-panel").
			Role(ui.RoleDialog).
			Label(opts.Title).
			Absolute().
			Top(0).
			Bottom(0).
			Width(w).
			MaxWidthPercent(90).
			Background(tok.Overlay).
			Clip().
			Modal().
			Transition(motion.Drawer(!opts.Left))
		if opts.Left {
			panel = panel.Left(0).BorderWidth(0, 1, 0, 0).BorderColor(tok.CardLine)
		} else {
			panel = panel.Right(0).BorderWidth(0, 0, 0, 1).BorderColor(tok.CardLine)
		}
		theme.ApplyShadows(panel, tok.Shadow.E2)
		panelEl = panel

		if panel.OverlayShortcut(0, ui.KeyEscape) {
			*open = false
		}

		panel.Children(func() {
			// 对齐 .sn-drawer .sn-hd：height 56px, padding 0 12px 0 20px，零生硬底线
			ui.Row(c).
				FillWidth().
				Height(56).
				Padding(0, 12, 0, 20).
				AlignItems(ui.Center).
				Justify(ui.SpaceBetween).
				Gap(8).
				Shrink(0).
				Children(func() {
					H3(c, opts.Title)
					IconButton(c, icons.X, "关闭抽屉", IconButtonOptions{
						Size:    SizeSM,
						Round:   true,
						OnClick: func() { *open = false },
					})
				})
			// 对齐 .sn-drawer .sn-bd：padding 4px 20px 20px, gap 16px
			ScrollArea(c, func() {
				if body != nil {
					ui.Column(c).
						FillWidth().
						Padding(4, 20, 20, 20).
						Gap(16).
						Children(body)
				}
			}).Grow(1)
			// 对齐 .sn-drawer .sn-ft：padding 14px 20px，无生硬分隔线
			if opts.Footer != nil {
				ui.Row(c).
					FillWidth().
					Padding(14, 20).
					AlignItems(ui.Center).
					Justify(ui.End).
					Gap(8).
					Shrink(0).
					Children(opts.Footer)
			}
		})

		if panel.PressedOutside() {
			*open = false
		}
	})
	return panelEl
}

// Popover 锚点弹出面板（自动贴靠并在窗口边界自动翻边防裁切，220ms EaseOutStrong 弹出 / 160ms EaseIn 收起）。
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

// MenuButton 带 Satin 浮层菜单的按钮（支持键盘导航、箭头 180° 旋转、快捷键提示与危险项）。
func MenuButton(c *ui.Context, label string, open *bool, items []MenuItemDef, opts ...ButtonOptions) ui.Element {
	tok := theme.Of(c)
	parts := ui.MenuBase(c, open)
	var bo ButtonOptions
	if len(opts) > 0 {
		bo = opts[0]
	}
	isOpen := open != nil && *open
	padX, fs, icSz, height, rad := buttonMetrics(bo.Size, tok)
	bg, fg, border := buttonColors(tok, bo.Variant, parts.Trigger.Hovered(), parts.Trigger.Pressed() || isOpen, bo.Disabled)
	scale := motion.PressScale(parts.Trigger, !bo.Disabled && parts.Trigger.Pressed(), theme.PressScaleText)
	parts.Trigger.
		Height(height).
		Padding(0, padX).
		AlignItems(ui.Center).
		Justify(ui.Center).
		Gap(6).
		Radius(rad).
		Background(bg).
		Scale(scale, scale).
		Shrink(0).
		Cursor(ui.CursorPointer).
		Transition(motion.ButtonTransition())
	if border.A > 0 {
		parts.Trigger.Border(1, border)
	}
	parts.Trigger.Children(func() {
		if bo.Icon != "" {
			icons.View(c, bo.Icon, icSz, fg)
		}
		ui.Text(c, label).FontSize(fs).FontWeight(500).TextColor(fg).SingleLine()
		rot := parts.Trigger.AnimateWith("sn-mb-chev", boolF(isOpen)*180, 200*time.Millisecond, motion.EaseOutStrong)
		if motion.Reduced(c) {
			rot = boolF(isOpen) * 180
		}
		ui.Box(c).Size(13, 13).Center().Rotate(rot).TransformOrigin(0.5, 0.5).Shrink(0).Children(func() {
			icons.View(c, icons.ChevronDown, 13, fg)
		})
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

// Tooltip 为目标元素挂接 Satin 反色悬停提示（自动避边，Esc 收起，200ms EaseOutStrong 浮现）。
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

// CmdK 命令面板（⌘K 唤起，顶部 14% 居中，平级 Overlay 独立遮罩淡入 + 240ms 上缘微落入场 / 120ms 利落退场）。
func CmdK(c *ui.Context, open *bool, query *string, items []CmdItem) ui.Element {
	if open == nil || !*open {
		return ui.Element{}
	}
	tok := theme.Of(c)
	scrim := ui.RGBA(0, 0, 0, 0.08)
	if tok.Dark {
		scrim = ui.RGBA(0, 0, 0, 0.35)
	}
	baseKey := fmt.Sprintf("sn-cmdk-%p", open)

	var panelEl ui.Element
	ui.Overlay(c, func() {
		ui.Box(c).
			Key(baseKey + "-scrim").
			Absolute().
			Left(0).Top(0).Right(0).Bottom(0).
			Background(scrim).
			Transition(motion.BackdropFade())

		vw, vh := c.Size()
		w := min(float32(540), max(float32(280), vw-32))
		topY := max(float32(48), vh*0.14)

		panel := ui.Column(c).
			Key(baseKey + "-panel").
			Role(ui.RoleDialog).
			Label("命令面板").
			Absolute().
			Left((vw - w) / 2).
			Top(topY).
			Width(w).
			MaxHeight(440).
			Radius(tok.Radii.XL).
			Background(tok.Overlay).
			Border(1, tok.CardLine).
			Clip().
			Modal().
			Transition(motion.CmdK())
		theme.ApplyShadows(panel, tok.Shadow.E2)
		panelEl = panel

		if panel.OverlayShortcut(0, ui.KeyEscape) {
			*open = false
		}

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

		if panel.PressedOutside() {
			*open = false
		}
	})
	return panelEl
}

// ToastAction 定义 Toast 胶囊右侧的轻量操作按钮。
type ToastAction struct {
	Label   string
	Primary bool // true 使用柔和填充胶囊，false 使用透明幽灵胶囊
	OnClick func()
}

// ToastOverlay 在窗口顶层 Overlay 底部居中展示 Satin 液态轻提示胶囊：
// 始终浮于抽屉/弹窗之上，0px 布局位移，100% 触发 380ms EaseOvershoot 弹性浮入与 200ms EaseIn 缩隐退场。
func ToastOverlay(c *ui.Context, visible bool, tone Tone, message string, actions ...ToastAction) {
	if !visible {
		return
	}
	ui.Overlay(c, func() {
		ui.Row(c).
			Key("sn-toast-overlay").
			Absolute().
			Left(0).
			Right(0).
			Bottom(20).
			Justify(ui.Center).
			Transition(motion.Toast()).
			Children(func() {
				ToastCardActions(c, tone, message, actions...)
			})
	})
}

// ToastCard 渲染独立轻提示胶囊（严格对齐 Web feedback.css .sn-toast-in + feedback.js 380ms 弹性浮入与 200ms 缩隐退场）。
func ToastCard(c *ui.Context, tone Tone, message string, actionLabel string, onAction func()) ui.Element {
	var actions []ToastAction
	if actionLabel != "" {
		actions = []ToastAction{{Label: actionLabel, Primary: true, OnClick: onAction}}
	}
	return ToastCardActions(c, tone, message, actions...)
}

// ToastCardActions 渲染支持主/次双动作的 Satin 液态轻提示胶囊（对齐 feedback.css .sn-toast-in + feedback.js 380ms 过冲弹入）。
func ToastCardActions(c *ui.Context, tone Tone, message string, actions ...ToastAction) ui.Element {
	tok := theme.Of(c)
	ic := icons.Info
	icCol := tok.TextSecondary
	icBg := tok.FillSubtle
	switch tone {
	case ToneSuccess:
		ic = icons.CircleCheck
		if tok.Dark {
			icCol = ui.Hex("#30d158")
			icBg = ui.RGBA(48, 209, 88, 0.18)
		} else {
			icCol = ui.Hex("#16a34a")
			icBg = ui.RGBA(22, 163, 74, 0.13)
		}
	case ToneWarning:
		ic = icons.TriangleAlert
		icCol = tok.Warning
		icBg = tok.Warning.Alpha(0.14)
	case ToneDanger:
		ic = icons.CircleAlert
		if tok.Dark {
			icCol = ui.Hex("#ff6961")
			icBg = ui.RGBA(255, 105, 97, 0.18)
		} else {
			icCol = ui.Hex("#dc2626")
			icBg = ui.RGBA(239, 68, 68, 0.13)
		}
	case ToneAccent:
		ic = icons.Info
		if tok.Dark {
			icCol = ui.Hex("#60a5fa")
			icBg = ui.RGBA(96, 165, 250, 0.18)
		} else {
			icCol = ui.Hex("#2563eb")
			icBg = ui.RGBA(59, 130, 246, 0.13)
		}
	default:
		if tok.Dark {
			icBg = ui.RGBA(255, 255, 255, 0.09)
		}
	}

	padR := float32(16)
	if len(actions) > 0 {
		padR = 7
	}
	pillBg := ui.RGBA(255, 255, 255, 0.94)
	if tok.Dark {
		pillBg = ui.RGBA(28, 29, 36, 0.92)
	}
	el := ui.Row(c).
		Height(42).
		AlignItems(ui.Center).
		Gap(10).
		Padding(0, padR, 0, 9).
		Radius(tok.Radii.Full).
		Background(pillBg).
		Shrink(0).
		Transition(motion.Toast())
	if tok.Dark {
		el = el.
			Border(1, ui.RGBA(255, 255, 255, 0.10)).
			InsetShadow(0, 1, 0, 0, ui.RGBA(255, 255, 255, 0.14)).
			Shadow(0, 16, 38, -10, ui.RGBA(0, 0, 0, 0.72))
	} else {
		el = el.
			Border(1, ui.RGBA(15, 23, 42, 0.07)).
			InsetShadow(0, 1, 0, 0, ui.RGBA(255, 255, 255, 0.96)).
			Shadow(0, 12, 32, -10, ui.RGBA(15, 23, 42, 0.16)).
			Shadow(0, 2, 6, 0, ui.RGBA(15, 23, 42, 0.05))
	}
	el.Children(func() {
		// 24×24 圆形语义柔底图标槽（.sn-ico）
		ui.Box(c).
			Size(24, 24).
			Radius(12).
			Background(icBg).
			Center().
			Shrink(0).
			Children(func() {
				icons.View(c, ic, 14, icCol)
			})
		ui.Text(c, message).
			FontSize(tok.Type.Small).
			FontWeight(500).
			TextColor(tok.TextPrimary).
			SingleLine()

		if len(actions) > 0 {
			ui.Row(c).AlignItems(ui.Center).Gap(4).Margin(0, 0, 0, 2).Shrink(0).Children(func() {
				for _, act := range actions {
					if act.Label == "" {
						continue
					}
					a := act
					b := ui.ButtonBase(c).
						Height(28).
						Padding(0, 11).
						Center().
						Radius(tok.Radii.Full).
						Cursor(ui.CursorPointer).
						Transition(motion.HoverColors())
					bg := ui.Transparent
					fg := tok.TextSecondary
					if a.Primary {
						fg = tok.TextPrimary
						if tok.Dark {
							bg = ui.RGBA(255, 255, 255, 0.12)
						} else {
							bg = tok.FillSubtle
						}
					}
					if b.Hovered() {
						fg = tok.TextPrimary
						if tok.Dark {
							bg = ui.RGBA(255, 255, 255, 0.20)
						} else {
							bg = tok.FillActive
						}
					}
					scale := motion.PressScale(b, b.Pressed(), theme.PressScaleText)
					b = b.Background(bg).Scale(scale, scale)
					b.Children(func() {
						ui.Text(c, a.Label).
							FontSize(tok.Type.Caption).
							FontWeight(600).
							TextColor(fg).
							SingleLine()
					})
					if b.Clicked() && a.OnClick != nil {
						a.OnClick()
					}
				}
			})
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
