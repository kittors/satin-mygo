package satin

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kittors/satin-mygo/icons"
	"github.com/kittors/satin-mygo/motion"
	"github.com/kittors/satin-mygo/theme"
)

// overlayKey 以信号指针与部位名组合出类型安全的唯一元素 Key，避免在视图中对信号调用 fmt.Sprintf。
type overlayKey struct {
	kind string
	ptr  *ui.Signal[bool]
	part string
}

// DialogOptions 模态对话框选项。
type DialogOptions struct {
	Title         string
	Subtitle      string
	Width         float32 // 默认 440
	BackdropNudge bool    // true 时点击遮罩不误关，而是按 Satin overlay.js 轻轻顶一下（scale 1 → 1.016 → 1）
	NoDrag        bool    // true 时禁用标题栏拖拽移动
	Footer        func()  // 底部操作按钮区（右对齐）
}

func makeNudgeDriver() (nudgeScale *ui.Signal[float32], trigger func()) {
	nudgeScale = ui.NewSignal[float32](1)
	tracker := &motion.NudgeTracker{}
	c := ui.Current()
	loop := ui.OnFrame(func(f ui.Frame) bool {
		if c.Preferences().ReduceMotion {
			nudgeScale.Set(1)
			return false
		}
		sc, moving := tracker.Sample(f.Now)
		nudgeScale.Set(sc)
		return moving
	})
	loop.Stop()
	trigger = func() {
		if c.Preferences().ReduceMotion {
			return
		}
		tracker.Trigger(c.Now())
		loop.Start()
	}
	return nudgeScale, trigger
}

// Dialog 模态对话框（严格对齐 Satin overlay.css + overlay.js：
// 平级 Overlay 遮罩 200ms/180ms 独立淡入淡出 + 面板 260ms EaseOutStrong 缩放落定 / 180ms EaseIn 原路缩回；
// 标题栏支持拖拽移动与双击平滑复位；支持点击遮罩关闭或轻轻顶一下反馈）。
func Dialog(open *ui.Signal[bool], opts DialogOptions, body func()) {
	if open == nil {
		return
	}
	w := opts.Width
	if w <= 0 {
		w = 440
	}
	ui.Show(open, func() {
		drag := ui.NewSignal(ui.Point{})
		dragging := ui.NewSignal(false)
		resetting := ui.NewSignal(false)
		tx := ui.NewAnimated(0, ui.Animation{Duration: 240 * time.Millisecond, Ease: motion.EaseOpen})
		ty := ui.NewAnimated(0, ui.Animation{Duration: 240 * time.Millisecond, Ease: motion.EaseOpen})
		nudgeScale, triggerNudge := makeNudgeDriver()

		ui.Watch(drag.Get, func(p, _ ui.Point) {
			if resetting.Peek() && p == (ui.Point{}) {
				tx.Set(0)
				ty.Set(0)
			} else {
				tx.Jump(p.X)
				ty.Jump(p.Y)
			}
		})

		ui.Overlay(func() {
			ui.Box().Key(overlayKey{"dlg", open, "scrim"}).Style(
				s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
				motion.BackdropFade(),
				theme.Style(func(tok *theme.Tokens) s.Attr { return s.Background(tok.Scrim) }),
			)

			host := ui.Box().Key(overlayKey{"dlg", open, "host"}).Style(
				s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
				s.Align(s.Center), s.Justify(s.Center),
				motion.Dialog(),
			).Modal().OverlayShortcut(0, ui.KeyEscape, func() {
				open.Set(false)
			})

			host.Children(func() {
				panel := ui.Column().Key(overlayKey{"dlg", open, "panel"}).
					Role(ui.RoleDialog).
					Label(opts.Title).
					Style(
						s.Align(s.Stretch), s.Width(w), s.MaxWidth(s.Percent(92)),
						s.BorderWidth(1), s.Overflow(s.Clip),
						ui.LivePose(func() s.Transform {
							return s.Transform{X: tx.Get(), Y: ty.Get(), Scale: nudgeScale.Get()}
						}),
						theme.Style(func(tok *theme.Tokens) s.Attr {
							return s.Of(
								s.Radius(tok.Radii.XL),
								s.Background(tok.Overlay),
								s.BorderColor(tok.CardLine),
								theme.ShadowAttr(tok.Shadow.E2),
							)
						}),
					)

				panel.Children(func() {
					if opts.Title != "" || opts.Subtitle != "" {
						hd := ui.Row().Key(overlayKey{"dlg", open, "hd"}).Style(
							s.Width(s.Fill), s.Padding(20, 20, 0, 20),
							s.Align(s.Start), s.Justify(s.SpaceBetween), s.Gap(12),
						)
						if !opts.NoDrag {
							winSz := ui.Current().Size().Peek()
							maxX := max(float32(40), (winSz.Width-w)/2-16)
							maxY := max(float32(40), winSz.Height*0.32)
							bounds := ui.Rect{X: -maxX, Y: -maxY, W: maxX * 2, H: maxY * 2}
							hd.Draggable(drag, ui.DraggableOptions{Bounds: &bounds, Rigid: true}).
								OnDragging(func(on bool) {
									dragging.Set(on)
									if on {
										resetting.Set(false)
									}
								}).
								OnPointer(func(ev ui.PointerEvent) {
									if ev.Kind == ui.PointerPress && ev.Clicks == 2 {
										resetting.Set(true)
										drag.Set(ui.Point{})
									}
								}).
								Style(s.Dynamic(func() s.Attr {
									if dragging.Get() {
										return s.Cursor(s.CursorGrabbing)
									}
									return s.Cursor(s.CursorGrab)
								}))
						}
						hd.Children(func() {
							ui.Column().Style(s.Gap(4), s.Grow(1), s.Shrink(1)).Children(func() {
								if opts.Title != "" {
									H2(opts.Title)
								}
								if opts.Subtitle != "" {
									Secondary(opts.Subtitle)
								}
							})
							IconButton(icons.X, "关闭弹窗", IconButtonOptions{
								Size:    SizeSM,
								Round:   true,
								OnClick: func() { open.Set(false) },
							})
						})
					}
					if body != nil {
						padB := float32(20)
						if opts.Footer != nil {
							padB = 4
						}
						ui.Column().Style(s.Width(s.Fill), s.Padding(16, 20, padB, 20), s.Gap(14)).Children(body)
					}
					if opts.Footer != nil {
						ui.Row().Style(s.Width(s.Fill), s.Padding(16, 20, 20, 20), s.Align(s.Center), s.Justify(s.End), s.Gap(8)).Children(opts.Footer)
					}
				})

				panel.OnPressOutside(func() {
					if opts.BackdropNudge {
						triggerNudge()
					} else {
						open.Set(false)
					}
				})
			})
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

// Confirm 标准二次确认对话框（对齐 Web overlay.css .sn-dlg-icon：
// 破坏性操作自动呈现 36×36 柔红警示图标槽 + 危险主按钮，点击背景默认轻顶防误触）。
func Confirm(open *ui.Signal[bool], opts ConfirmOptions) {
	if open == nil {
		return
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
		Dialog(open, DialogOptions{
			Title: opts.Title,
			Width: 420,
			Footer: func() {
				Button(cancelLbl, ButtonOptions{
					Variant: ButtonOutline,
					OnClick: func() { open.Set(false) },
				})
				Button(okLbl, ButtonOptions{
					Variant: ButtonPrimary,
					OnClick: func() {
						open.Set(false)
						if opts.OnConfirm != nil {
							opts.OnConfirm()
						}
					},
				})
			},
		}, func() {
			if opts.Message != "" {
				Secondary(opts.Message)
			}
		})
		return
	}

	ui.Show(open, func() {
		nudgeScale, triggerNudge := makeNudgeDriver()

		ui.Overlay(func() {
			ui.Box().Key(overlayKey{"cfm", open, "scrim"}).Style(
				s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
				motion.BackdropFade(),
				theme.Style(func(tok *theme.Tokens) s.Attr { return s.Background(tok.Scrim) }),
			)

			host := ui.Box().Key(overlayKey{"cfm", open, "host"}).Style(
				s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
				s.Align(s.Center), s.Justify(s.Center),
				motion.Dialog(),
			).Modal().OverlayShortcut(0, ui.KeyEscape, func() {
				open.Set(false)
			})

			host.Children(func() {
				panel := ui.Column().Key(overlayKey{"cfm", open, "panel"}).
					Role(ui.RoleAlertDialog).
					Label(opts.Title).
					Style(
						s.Align(s.Stretch), s.Width(420), s.MaxWidth(s.Percent(92)),
						s.BorderWidth(1), s.Overflow(s.Clip),
						ui.LivePose(func() s.Transform {
							return s.Transform{Scale: nudgeScale.Get()}
						}),
						theme.Style(func(tok *theme.Tokens) s.Attr {
							return s.Of(
								s.Radius(tok.Radii.XL),
								s.Background(tok.Overlay),
								s.BorderColor(tok.CardLine),
								theme.ShadowAttr(tok.Shadow.E2),
							)
						}),
					)

				panel.Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Padding(20, 20, 4, 20), s.Align(s.Start), s.Gap(12)).Children(func() {
						ui.Box().Style(
							s.Width(36), s.Height(36), s.Radius(18),
							s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
							theme.Style(func(tok *theme.Tokens) s.Attr {
								return s.Of(s.Background(tok.BtnDangerSoft), s.TextColor(tok.Danger))
							}),
						).Children(func() {
							icons.View(icons.TriangleAlert, 18)
						})
						ui.Column().Style(s.Gap(6), s.Grow(1), s.Shrink(1)).Children(func() {
							if opts.Title != "" {
								H2(opts.Title)
							}
							if opts.Message != "" {
								ui.Text(opts.Message).Style(
									s.LineHeight(1.55),
									theme.Style(func(tok *theme.Tokens) s.Attr {
										return s.Of(s.FontSize(tok.Type.Small), s.TextColor(tok.TextSecondary))
									}),
								)
							}
						})
					})
					ui.Row().Style(s.Width(s.Fill), s.Padding(16, 20, 20, 20), s.Align(s.Center), s.Justify(s.End), s.Gap(8)).Children(func() {
						Button(cancelLbl, ButtonOptions{
							Variant: ButtonOutline,
							OnClick: func() { open.Set(false) },
						})
						Button(okLbl, ButtonOptions{
							Variant: ButtonDanger,
							OnClick: func() {
								open.Set(false)
								if opts.OnConfirm != nil {
									opts.OnConfirm()
								}
							},
						})
					})
				})

				panel.OnPressOutside(func() { triggerNudge() })
			})
		})
	})
}

// DrawerOptions 侧滑抽屉配置。
type DrawerOptions struct {
	Title  string
	Width  float32 // 默认 400
	Left   bool    // false=右侧滑入（默认），true=左侧滑入
	Footer func()
}

// Drawer 侧滑抽屉面板（对齐 Satin overlay.css .sn-drawer：
// 平级 Overlay 轻压暗遮罩 200ms/180ms 淡入淡出 + 抽屉面板全程不透明整块滑入 320ms EaseOpen / 滑出 220ms EaseIn）。
func Drawer(open *ui.Signal[bool], opts DrawerOptions, body func()) {
	if open == nil {
		return
	}
	w := opts.Width
	if w <= 0 {
		w = 400
	}
	ui.Show(open, func() {
		ui.Overlay(func() {
			ui.Box().Key(overlayKey{"drw", open, "scrim"}).Style(
				s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
				motion.BackdropFade(),
				theme.Style(func(tok *theme.Tokens) s.Attr {
					if tok.Dark {
						return s.Background(s.RGBA(0, 0, 0, 0.48))
					}
					return s.Background(s.RGBA(0, 0, 0, 0.20))
				}),
			)

			edgeAttr := s.Of(s.Right(0), s.BorderWidth(0, 0, 0, 1))
			if opts.Left {
				edgeAttr = s.Of(s.Left(0), s.BorderWidth(0, 1, 0, 0))
			}

			panel := ui.Column().Key(overlayKey{"drw", open, "panel"}).
				Role(ui.RoleDialog).
				Label(opts.Title).
				Style(
					s.Position(s.Absolute), s.Top(0), s.Bottom(0),
					s.Width(w), s.MaxWidth(s.Percent(90)), s.Overflow(s.Clip),
					edgeAttr,
					motion.Drawer(!opts.Left),
					theme.Style(func(tok *theme.Tokens) s.Attr {
						return s.Of(
							s.Background(tok.Overlay),
							s.BorderColor(tok.CardLine),
							theme.ShadowAttr(tok.Shadow.E2),
						)
					}),
				).
				Modal().
				OverlayShortcut(0, ui.KeyEscape, func() { open.Set(false) })

			panel.Children(func() {
				ui.Row().Style(
					s.Width(s.Fill), s.Height(56), s.Padding(0, 12, 0, 20),
					s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8), s.NoShrink(true),
				).Children(func() {
					H3(opts.Title)
					IconButton(icons.X, "关闭抽屉", IconButtonOptions{
						Size:    SizeSM,
						Round:   true,
						OnClick: func() { open.Set(false) },
					})
				})
				ScrollArea(func() {
					if body != nil {
						ui.Column().Style(s.Width(s.Fill), s.Padding(4, 20, 20, 20), s.Gap(16)).Children(body)
					}
				}).Style(s.Grow(1))
				if opts.Footer != nil {
					ui.Row().Style(
						s.Width(s.Fill), s.Padding(14, 20),
						s.Align(s.Center), s.Justify(s.End), s.Gap(8), s.NoShrink(true),
					).Children(opts.Footer)
				}
			})

			panel.OnPressOutside(func() { open.Set(false) })
		})
	})
}

// Popover 锚点弹出面板（自动贴靠并在窗口边界自动翻边防裁切，220ms EaseOutStrong 弹出 / 160ms EaseIn 收起）。
func Popover(anchor ui.Element, open *ui.Signal[bool], width float32, fn func()) {
	if open == nil {
		return
	}
	ui.PopoverBase(anchor, open, func(panel ui.Element) {
		attrs := []s.Attr{
			s.Padding(12), s.Gap(8), s.BorderWidth(1),
			motion.Popover(),
			theme.Style(func(tok *theme.Tokens) s.Attr {
				return s.Of(
					s.Radius(tok.Radii.LG),
					s.Background(tok.Overlay),
					s.BorderColor(tok.CardLine),
					theme.ShadowAttr(tok.Shadow.E1),
				)
			}),
		}
		if width > 0 {
			attrs = append(attrs, s.Width(width))
		}
		panel.Style(attrs...)
		if fn != nil {
			fn()
		}
	})
}

// Popconfirm 挂靠在触发元素旁边的轻量二次确认气泡（适合删除行等操作，不弹出整屏遮罩）。
func Popconfirm(anchor ui.Element, open *ui.Signal[bool], message string, danger bool, onConfirm func()) {
	if open == nil {
		return
	}
	variant := ButtonPrimary
	if danger {
		variant = ButtonDanger
	}
	Popover(anchor, open, 250, func() {
		ui.Row().Style(s.Align(s.Start), s.Gap(8)).Children(func() {
			ic := icons.Info
			if danger {
				ic = icons.TriangleAlert
			}
			icons.View(ic, 15).Style(theme.Style(func(tok *theme.Tokens) s.Attr {
				if danger {
					return s.TextColor(tok.Danger)
				}
				return s.TextColor(tok.TextSecondary)
			}))
			ui.Text(message).Style(
				s.Grow(1), s.Shrink(1),
				theme.Style(func(tok *theme.Tokens) s.Attr {
					return s.Of(s.FontSize(tok.Type.Small), s.TextColor(tok.TextPrimary))
				}),
			)
		})
		ui.Row().Style(s.Justify(s.End), s.Gap(6)).Children(func() {
			Button("取消", ButtonOptions{
				Variant: ButtonGhost,
				Size:    SizeSM,
				OnClick: func() { open.Set(false) },
			})
			Button("确定", ButtonOptions{
				Variant: variant,
				Size:    SizeSM,
				OnClick: func() {
					open.Set(false)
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
func MenuButton(label string, open *ui.Signal[bool], items []MenuItemDef, opts ...ButtonOptions) ui.Element {
	parts := ui.MenuBase(open)
	var bo ButtonOptions
	if len(opts) > 0 {
		bo = opts[0]
	}

	chevRot := ui.AnimateTo(func() float32 {
		return boolF(open != nil && open.Get()) * 180
	}, ui.Animation{Duration: 200 * time.Millisecond, Ease: motion.EaseOutStrong})

	trigAttrs := []s.Attr{
		s.Align(s.Center), s.Justify(s.Center), s.Gap(6), s.NoShrink(true),
		motion.ButtonTransition(),
		theme.Style(func(tok *theme.Tokens) s.Attr {
			padX, _, _, height, rad := buttonMetrics(bo.Size, tok)
			isOpen := open != nil && open.Get()
			st := buttonStateStyle(tok, bo.Variant, bo.Disabled)
			if isOpen && !bo.Disabled {
				bg, fg, border := buttonColors(tok, bo.Variant, false, true, false)
				openAttrs := []s.Attr{s.Background(bg), s.TextColor(fg)}
				if border.A > 0 {
					openAttrs = append(openAttrs, s.BorderColor(border))
				}
				st = s.Of(st, s.Of(openAttrs...))
			}
			return s.Of(s.Height(height), s.Padding(0, padX), s.Radius(rad), st)
		}),
	}
	if bo.Disabled {
		trigAttrs = append(trigAttrs, s.Cursor(s.CursorNotAllowed), s.Opacity(0.4))
	} else {
		trigAttrs = append(trigAttrs, s.Cursor(s.CursorPointer), motion.PressScaleState(theme.PressScaleText))
	}
	parts.Trigger.Disabled(bo.Disabled).Style(trigAttrs...)

	_, _, icSz, _, _ := buttonMetrics(bo.Size, theme.Of())
	parts.Trigger.Children(func() {
		if bo.Icon != "" {
			icons.View(bo.Icon, icSz)
		}
		ui.Text(label).Style(
			s.FontWeight(500), s.SingleLine(true),
			theme.Style(func(tok *theme.Tokens) s.Attr {
				_, fs, _, _, _ := buttonMetrics(bo.Size, tok)
				return s.FontSize(fs)
			}),
		)
		ui.Box().Style(
			s.Width(13), s.Height(13), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
			ui.LivePose(ui.AnimatedPose{Rotate: chevRot}),
		).Children(func() {
			icons.View(icons.ChevronDown, 13)
		})
	})

	parts.Popup(func(panel ui.Element) {
		panel.Style(
			s.MinWidth(176), s.Padding(4), s.Gap(2), s.BorderWidth(1),
			motion.Popover(),
			theme.Style(func(tok *theme.Tokens) s.Attr {
				return s.Of(
					s.Radius(tok.Radii.LG),
					s.Background(tok.MenuBg),
					s.BorderColor(tok.CardLine),
					theme.ShadowAttr(tok.Shadow.Menu),
				)
			}),
		)
		for _, def := range items {
			item := def
			if item.Separator {
				ui.Box().Style(s.Padding(3, 6)).Children(func() { Divider() })
				continue
			}
			itAttrs := []s.Attr{
				s.Padding(6, 10), s.Gap(8),
				s.Align(s.Center), s.Justify(s.SpaceBetween),
				motion.HoverColors(),
				theme.Style(func(tok *theme.Tokens) s.Attr {
					textCol := tok.TextPrimary
					hoverBg := tok.FillHover
					if item.Danger {
						textCol = tok.Danger
						hoverBg = tok.BtnDangerSoft
					}
					attrs := []s.Attr{
						s.Radius(tok.Radii.SM),
						s.TextColor(textCol),
					}
					if !item.Disabled {
						attrs = append(attrs,
							s.Hover(s.Background(hoverBg)),
							s.Focused(s.Background(hoverBg)),
						)
					}
					return s.Of(attrs...)
				}),
			}
			if item.Disabled {
				itAttrs = append(itAttrs, s.Opacity(0.45), s.Cursor(s.CursorNotAllowed))
			} else {
				itAttrs = append(itAttrs, s.Cursor(s.CursorPointer))
			}
			it := parts.Item().Label(item.Label).Disabled(item.Disabled).Style(itAttrs...)
			if !item.Disabled && item.OnClick != nil {
				it.OnClick(item.OnClick)
			}
			it.Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
					if item.Icon != "" {
						icons.View(item.Icon, 14)
					}
					ui.Text(item.Label).Style(
						s.SingleLine(true),
						theme.Style(func(tok *theme.Tokens) s.Attr { return s.FontSize(tok.Type.Small) }),
					)
				})
				if item.Shortcut != "" {
					Kbd(item.Shortcut)
				}
			})
		}
	})

	return parts.Trigger
}

// Tooltip 为目标元素挂接 Satin 反色悬停提示（自动避边，Esc 收起，200ms EaseOutStrong 浮现）。
func Tooltip(anchor ui.Element, text string, shortcut ...string) {
	if text == "" {
		return
	}
	sc := ""
	if len(shortcut) > 0 {
		sc = shortcut[0]
	}
	ui.TooltipBase(anchor, text, func(tip ui.Element) {
		tip.Style(
			s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6), s.Padding(5, 9),
			motion.Tooltip(),
			theme.Style(func(tok *theme.Tokens) s.Attr {
				return s.Of(
					s.Radius(tok.Radii.SM),
					s.Background(tok.TooltipBg),
					theme.ShadowAttr(tok.Shadow.Tooltip),
				)
			}),
		)
		ui.Text(text).Style(
			s.SingleLine(true),
			theme.Style(func(tok *theme.Tokens) s.Attr {
				return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TooltipFg))
			}),
		)
		if sc != "" {
			ui.Text(sc).Style(
				s.SingleLine(true),
				theme.Style(func(tok *theme.Tokens) s.Attr {
					return s.Of(s.Font(tok.Mono), s.FontSize(tok.Type.Micro), s.TextColor(tok.TooltipFg.Alpha(0.75)))
				}),
			)
		}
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
func CmdK(open *ui.Signal[bool], query *ui.Signal[string], items []CmdItem) {
	if open == nil {
		return
	}
	ui.Show(open, func() {
		winSize := ui.Current().Size()
		matched := ui.NewMemoFunc(func() []CmdItem {
			q := ""
			if query != nil {
				q = strings.ToLower(strings.TrimSpace(query.Get()))
			}
			out := make([]CmdItem, 0, len(items))
			for _, it := range items {
				if q == "" ||
					strings.Contains(strings.ToLower(it.Title), q) ||
					strings.Contains(strings.ToLower(it.Group), q) ||
					strings.Contains(strings.ToLower(it.Keywords), q) {
					out = append(out, it)
				}
			}
			return out
		}, nil)

		ui.Overlay(func() {
			ui.Box().Key(overlayKey{"cmdk", open, "scrim"}).Style(
				s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
				motion.BackdropFade(),
				theme.Style(func(tok *theme.Tokens) s.Attr {
					if tok.Dark {
						return s.Background(s.RGBA(0, 0, 0, 0.35))
					}
					return s.Background(s.RGBA(0, 0, 0, 0.08))
				}),
			)

			panel := ui.Column().Key(overlayKey{"cmdk", open, "panel"}).
				Role(ui.RoleDialog).
				Label("命令面板").
				Style(
					s.Position(s.Absolute), s.MaxHeight(440), s.BorderWidth(1), s.Overflow(s.Clip),
					motion.CmdK(),
					s.Dynamic(func() s.Attr {
						sz := winSize.Get()
						w := min(float32(540), max(float32(280), sz.Width-32))
						topY := max(float32(48), sz.Height*0.14)
						return s.Of(s.Left((sz.Width-w)/2), s.Top(topY), s.Width(w))
					}),
					theme.Style(func(tok *theme.Tokens) s.Attr {
						return s.Of(
							s.Radius(tok.Radii.XL),
							s.Background(tok.Overlay),
							s.BorderColor(tok.CardLine),
							theme.ShadowAttr(tok.Shadow.E2),
						)
					}),
				).
				Modal().
				OverlayShortcut(0, ui.KeyEscape, func() { open.Set(false) })

			panel.Children(func() {
				// 搜索栏
				ui.Row().Style(
					s.Align(s.Center), s.Gap(8), s.Padding(12, 14), s.BorderWidth(0, 0, 1, 0),
					theme.Style(func(tok *theme.Tokens) s.Attr { return s.BorderColor(tok.LineSubtle) }),
				).Children(func() {
					icons.View(icons.Search, 16).Style(theme.Style(func(tok *theme.Tokens) s.Attr {
						return s.TextColor(tok.TextTertiary)
					}))
					ui.TextInputBase(query).
						Placeholder("输入命令或页面名称").
						OnSubmit(func() {
							list := matched.Peek()
							if len(list) > 0 {
								open.Set(false)
								if list[0].Action != nil {
									list[0].Action()
								}
							}
						}).
						AutoFocus().
						FocusRing(false).
						Style(
							s.Grow(1), s.Height(24),
							theme.Style(func(tok *theme.Tokens) s.Attr {
								return s.Of(
									s.FontSize(tok.Type.Body),
									s.TextColor(tok.TextPrimary),
									s.PlaceholderColor(tok.TextDisabled),
								)
							}),
						)
					Kbd("Esc")
				})

				// 匹配列表
				ScrollArea(func() {
					ui.Column().Style(s.Padding(6), s.Gap(2)).Children(func() {
						ui.Dynamic(func() {
							list := matched.Get()
							if len(list) == 0 {
								Empty(EmptyOptions{Icon: icons.Search, Title: "没有匹配的命令"})
								return
							}
							lastGroup := ""
							for _, it := range list {
								if it.Group != "" && it.Group != lastGroup {
									lastGroup = it.Group
									ui.Box().Style(s.Padding(6, 10, 2, 10)).Children(func() {
										Micro(it.Group)
									})
								}
								item := it
								row := ui.ButtonBase().Style(
									s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween),
									s.Padding(8, 10), s.Cursor(s.CursorPointer),
									motion.HoverColors(),
									theme.Style(func(tok *theme.Tokens) s.Attr {
										return s.Of(
											s.Radius(tok.Radii.MD),
											s.Hover(s.Background(tok.FillHover)),
										)
									}),
								).OnClick(func() {
									open.Set(false)
									if item.Action != nil {
										item.Action()
									}
								})
								row.Children(func() {
									ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
										if item.Icon != "" {
											icons.View(item.Icon, 15).Style(theme.Style(func(tok *theme.Tokens) s.Attr {
												return s.TextColor(tok.TextSecondary)
											}))
										}
										ui.Text(item.Title).Style(
											s.SingleLine(true),
											theme.Style(func(tok *theme.Tokens) s.Attr {
												return s.Of(s.FontSize(tok.Type.Small), s.TextColor(tok.TextPrimary))
											}),
										)
									})
									if item.Shortcut != "" {
										Kbd(item.Shortcut)
									}
								})
							}
						})
					})
				}).Style(s.MaxHeight(340))
			})

			panel.OnPressOutside(func() { open.Set(false) })
		})
	})
}

// ToastAction 定义 Toast 胶囊右侧的轻量操作按钮。
type ToastAction struct {
	Label   string
	Primary bool // true 使用柔和填充胶囊，false 使用透明幽灵胶囊
	OnClick func()
}

// ToastOverlay 在窗口顶层 Overlay 底部居中展示 Satin 液态轻提示胶囊：
// 始终浮于抽屉/弹窗之上，0px 布局位移，100% 触发 380ms EaseOvershoot 弹性浮入与 200ms EaseIn 缩隐退场。
func ToastOverlay(visible *ui.Signal[bool], tone Tone, message string, actions ...ToastAction) {
	if visible == nil {
		return
	}
	ui.Show(visible, func() {
		ui.Overlay(func() {
			ui.Row().Key("sn-toast-overlay").Style(
				s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(20), s.Justify(s.Center),
				motion.Toast(),
			).Children(func() {
				ToastCardActions(tone, message, actions...)
			})
		})
	})
}

// ToastCard 渲染独立轻提示胶囊（对齐 Web feedback.css .sn-toast-in + feedback.js 380ms 弹性浮入与 200ms 缩隐退场）。
func ToastCard(tone Tone, message string, actionLabel string, onAction func()) ui.Element {
	var actions []ToastAction
	if actionLabel != "" {
		actions = []ToastAction{{Label: actionLabel, Primary: true, OnClick: onAction}}
	}
	return ToastCardActions(tone, message, actions...)
}

func toastIconStyle(tok *theme.Tokens, tone Tone) (ic icons.Def, icCol, icBg s.Color) {
	ic = icons.Info
	icCol = tok.TextSecondary
	icBg = tok.FillSubtle
	switch tone {
	case ToneSuccess:
		ic = icons.CircleCheck
		if tok.Dark {
			return ic, s.Hex("#30d158"), s.RGBA(48, 209, 88, 0.18)
		}
		return ic, s.Hex("#16a34a"), s.RGBA(22, 163, 74, 0.13)
	case ToneWarning:
		return icons.TriangleAlert, tok.Warning, tok.Warning.Alpha(0.14)
	case ToneDanger:
		ic = icons.CircleAlert
		if tok.Dark {
			return ic, s.Hex("#ff6961"), s.RGBA(255, 105, 97, 0.18)
		}
		return ic, s.Hex("#dc2626"), s.RGBA(239, 68, 68, 0.13)
	case ToneAccent:
		ic = icons.Info
		if tok.Dark {
			return ic, s.Hex("#60a5fa"), s.RGBA(96, 165, 250, 0.18)
		}
		return ic, s.Hex("#2563eb"), s.RGBA(59, 130, 246, 0.13)
	default:
		if tok.Dark {
			icBg = s.RGBA(255, 255, 255, 0.09)
		}
		return ic, icCol, icBg
	}
}

// ToastCardActions 渲染支持主/次双动作的 Satin 液态轻提示胶囊（对齐 feedback.css .sn-toast-in + feedback.js 380ms 过冲弹入）。
func ToastCardActions(tone Tone, message string, actions ...ToastAction) ui.Element {
	padR := float32(16)
	if len(actions) > 0 {
		padR = 7
	}
	ic, _, _ := toastIconStyle(theme.Of(), tone)

	el := ui.Row().Style(
		s.Height(42), s.Align(s.Center), s.Gap(10), s.Padding(0, padR, 0, 9),
		s.BorderWidth(1), s.NoShrink(true),
		motion.Toast(),
		theme.Style(func(tok *theme.Tokens) s.Attr {
			if tok.Dark {
				return s.Of(
					s.Radius(tok.Radii.Full),
					s.Background(s.RGBA(28, 29, 36, 0.92)),
					s.BorderColor(s.RGBA(255, 255, 255, 0.10)),
					s.Shadow(
						s.BoxShadow{Y: 1, Color: s.RGBA(255, 255, 255, 0.14), Inset: true},
						s.BoxShadow{Y: 16, Blur: 38, Spread: -10, Color: s.RGBA(0, 0, 0, 0.72)},
					),
				)
			}
			return s.Of(
				s.Radius(tok.Radii.Full),
				s.Background(s.RGBA(255, 255, 255, 0.94)),
				s.BorderColor(s.RGBA(15, 23, 42, 0.07)),
				s.Shadow(
					s.BoxShadow{Y: 1, Color: s.RGBA(255, 255, 255, 0.96), Inset: true},
					s.BoxShadow{Y: 12, Blur: 32, Spread: -10, Color: s.RGBA(15, 23, 42, 0.16)},
					s.BoxShadow{Y: 2, Blur: 6, Color: s.RGBA(15, 23, 42, 0.05)},
				),
			)
		}),
	)

	el.Children(func() {
		ui.Box().Style(
			s.Width(24), s.Height(24), s.Radius(12),
			s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
			theme.Style(func(tok *theme.Tokens) s.Attr {
				_, icCol, icBg := toastIconStyle(tok, tone)
				return s.Of(s.Background(icBg), s.TextColor(icCol))
			}),
		).Children(func() {
			icons.View(ic, 14)
		})
		ui.Text(message).Style(
			s.FontWeight(500), s.SingleLine(true),
			theme.Style(func(tok *theme.Tokens) s.Attr {
				return s.Of(s.FontSize(tok.Type.Small), s.TextColor(tok.TextPrimary))
			}),
		)

		if len(actions) > 0 {
			ui.Row().Style(s.Align(s.Center), s.Gap(4), s.Margin(0, 0, 0, 2), s.NoShrink(true)).Children(func() {
				for _, act := range actions {
					if act.Label == "" {
						continue
					}
					a := act
					b := ui.ButtonBase().Style(
						s.Height(28), s.Padding(0, 11),
						s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
						motion.ButtonTransition(),
						motion.PressScaleState(theme.PressScaleText),
						theme.Style(func(tok *theme.Tokens) s.Attr {
							bg := s.Transparent
							fg := tok.TextSecondary
							hoverBg := tok.FillActive
							if tok.Dark {
								hoverBg = s.RGBA(255, 255, 255, 0.20)
							}
							if a.Primary {
								fg = tok.TextPrimary
								if tok.Dark {
									bg = s.RGBA(255, 255, 255, 0.12)
								} else {
									bg = tok.FillSubtle
								}
							}
							return s.Of(
								s.Radius(tok.Radii.Full),
								s.Background(bg),
								s.TextColor(fg),
								s.Hover(s.Background(hoverBg), s.TextColor(tok.TextPrimary)),
							)
						}),
					)
					if a.OnClick != nil {
						b.OnClick(a.OnClick)
					}
					b.Children(func() {
						ui.Text(a.Label).Style(
							s.FontWeight(600), s.SingleLine(true),
							theme.Style(func(tok *theme.Tokens) s.Attr { return s.FontSize(tok.Type.Caption) }),
						)
					})
				}
			})
		}
	})
	return el
}

// NotifyCard 渲染右上角通知卡片（对齐 Web feedback.css .sn-notif：360px 宽、32×32 图标底块、整齐标题时间行）。
func NotifyCard(tone Tone, title, message, timeText string, onClose func()) ui.Element {
	ic := icons.Bell
	switch tone {
	case ToneSuccess:
		ic = icons.CircleCheck
	case ToneWarning:
		ic = icons.TriangleAlert
	case ToneDanger:
		ic = icons.CircleAlert
	}
	el := ui.Row().Style(
		s.Width(360), s.Align(s.Start), s.Gap(12), s.Padding(12, 14, 12, 12), s.BorderWidth(1),
		s.Shadow(s.BoxShadow{Y: 8, Blur: 24, Color: s.RGBA(0, 0, 0, 0.10)}),
		motion.SmallFade(),
		theme.Style(func(tok *theme.Tokens) s.Attr {
			return s.Of(s.Radius(tok.Radii.LG), s.Background(tok.Overlay), s.BorderColor(tok.CardLine))
		}),
	)
	el.Children(func() {
		ui.Box().Style(
			s.Width(32), s.Height(32), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
			theme.Style(func(tok *theme.Tokens) s.Attr {
				icCol := tok.TextSecondary
				switch tone {
				case ToneSuccess:
					icCol = tok.SuccessText()
				case ToneWarning:
					icCol = tok.Warning
				case ToneDanger:
					icCol = tok.DangerText()
				}
				return s.Of(s.Radius(tok.Radii.MD), s.Background(tok.FillSubtle), s.TextColor(icCol))
			}),
		).Children(func() {
			icons.View(ic, 16)
		})
		ui.Column().Style(s.Gap(2), s.Grow(1), s.Shrink(1)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
				ui.Text(title).Style(
					s.FontWeight(600), s.SingleLine(true), s.Grow(1), s.Shrink(1),
					theme.Style(func(tok *theme.Tokens) s.Attr {
						return s.Of(s.FontSize(tok.Type.Small), s.TextColor(tok.TextPrimary))
					}),
				)
				ui.Row().Style(s.Align(s.Center), s.Gap(4), s.NoShrink(true)).Children(func() {
					if timeText != "" {
						Caption(timeText).Style(s.SingleLine(true))
					}
					if onClose != nil {
						IconButton(icons.X, "关闭通知", IconButtonOptions{Size: SizeSM, OnClick: onClose})
					}
				})
			})
			if message != "" {
				Secondary(message)
			}
		})
	})
	return el
}
