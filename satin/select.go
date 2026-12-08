package satin

import (
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kittors/satin-mygo/icons"
	"github.com/kittors/satin-mygo/motion"
	"github.com/kittors/satin-mygo/theme"
)

// SelectOption 下拉选项定义。
type SelectOption[T comparable] struct {
	Value    T
	Label    string
	Disabled bool
}

// Select 下拉选择框（严格对齐 Satin form.css .sn-select：
// 3px 聚焦/展开外光环 180ms 平滑生长、右侧箭头 200ms EaseOutStrong 180° 旋转、220ms 展开 / 160ms 收起浮层菜单）。
func Select[T comparable](selected *ui.Signal[T], options []SelectOption[T], placeholder string) ui.Element {
	if placeholder == "" {
		placeholder = "请选择"
	}
	open := ui.NewSignal(false)
	parts := ui.SelectBaseOpen(selected, open)

	findSelected := func() (string, bool) {
		if selected == nil {
			return placeholder, false
		}
		cur := selected.Get()
		for _, opt := range options {
			if opt.Value == cur {
				return opt.Label, true
			}
		}
		return placeholder, false
	}

	chevRot := ui.AnimateTo(func() float32 {
		return boolF(open.Get()) * 180
	}, ui.Animation{Duration: 200 * time.Millisecond, Ease: motion.EaseOutStrong})

	trig := parts.Trigger.Style(
		s.Height(32), s.MinWidth(148), s.Gap(8), s.BorderWidth(1),
		s.Align(s.Center), s.Justify(s.SpaceBetween), s.Cursor(s.CursorPointer),
		motion.FieldFocus(),
		theme.Style(func(tok *theme.Tokens) s.Attr {
			padX := float32(11)
			if tok.Radii.Button >= theme.RadiusFull/2 {
				padX = 14
			}
			focusedOrOpen := open.Get() || parts.Trigger.Focused()
			border := tok.LineControl
			ringSpread := float32(0)
			ringColor := tok.Ring.Alpha(0)
			if focusedOrOpen {
				border = tok.LineFocus
				ringSpread = 3
				ringColor = tok.Ring
			}
			attrs := []s.Attr{
				s.Padding(0, 10, 0, padX),
				s.Radius(tok.Radii.Button),
				s.Background(tok.FieldBg),
				s.BorderColor(border),
				s.Shadow(s.BoxShadow{Spread: ringSpread, Color: ringColor}),
			}
			if !focusedOrOpen {
				attrs = append(attrs, s.Hover(s.BorderColor(tok.LineControlHover)))
			}
			return s.Of(attrs...)
		}),
	)

	trig.Children(func() {
		ui.Text(func() string {
			lbl, _ := findSelected()
			return lbl
		}).Style(
			s.SingleLine(true),
			theme.Style(func(tok *theme.Tokens) s.Attr {
				_, ok := findSelected()
				fg := tok.TextPrimary
				if !ok {
					fg = tok.TextDisabled
				}
				return s.Of(s.FontSize(tok.Type.Small), s.TextColor(fg))
			}),
		)
		ui.Box().Style(
			s.Width(14), s.Height(14), s.NoShrink(true),
			ui.LivePose(ui.AnimatedPose{Rotate: chevRot}),
			theme.Style(func(tok *theme.Tokens) s.Attr { return s.TextColor(tok.TextTertiary) }),
		).Children(func() {
			icons.View(icons.ChevronDown, 14)
		})
	})

	parts.Popup(func(panel ui.Element) {
		panel.Style(
			s.MinWidth(160), s.Padding(4), s.Gap(2), s.BorderWidth(1),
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
		for _, item := range options {
			opt := item
			isSel := func() bool {
				return selected != nil && selected.Get() == opt.Value
			}
			itAttrs := []s.Attr{
				s.Padding(6, 10), s.Gap(8),
				s.Align(s.Center), s.Justify(s.SpaceBetween),
				motion.HoverColors(),
				theme.Style(func(tok *theme.Tokens) s.Attr {
					attrs := []s.Attr{
						s.Radius(tok.Radii.SM),
						s.TextColor(tok.TextPrimary),
					}
					if isSel() {
						attrs = append(attrs, s.Background(tok.FillSubtle))
					} else {
						attrs = append(attrs, s.Background(s.Transparent))
					}
					if !opt.Disabled {
						attrs = append(attrs,
							s.Hover(s.Background(tok.FillHover)),
							s.Focused(s.Background(tok.FillHover)),
						)
					}
					return s.Of(attrs...)
				}),
			}
			if opt.Disabled {
				itAttrs = append(itAttrs, s.Opacity(0.45), s.Cursor(s.CursorNotAllowed))
			} else {
				itAttrs = append(itAttrs, s.Cursor(s.CursorPointer))
			}
			parts.Item(opt.Value).Label(opt.Label).Disabled(opt.Disabled).Style(itAttrs...).Children(func() {
				ui.Text(opt.Label).Style(
					s.SingleLine(true),
					theme.Style(func(tok *theme.Tokens) s.Attr { return s.FontSize(tok.Type.Small) }),
				)
				ui.Show(isSel, func() {
					icons.View(icons.Check, 14)
				}, func() {
					ui.Box().Style(s.Width(14), s.Height(14), s.NoShrink(true))
				})
			})
		}
	})

	return parts.Trigger
}

// TagInput 多标签输入框（严格对齐 Satin input.css + input.js：
// 3px 聚焦光环平滑生长、新增标签 260ms 过冲弹入、移除缩隐退场、重复标签原地左右轻晃 .sn-nudge）。
func TagInput(tags *ui.Signal[[]string], draft *ui.Signal[string], placeholder string) ui.Element {
	if placeholder == "" {
		placeholder = "输入标签后回车"
	}
	dupTag := ui.NewSignal("")
	nudgeX, triggerNudge := makeShakeDriver(true)

	var wrap ui.Element
	var inpEl ui.Element

	wrap = ui.Row().Style(
		s.Wrap(true), s.Align(s.Center), s.Gap(6), s.MinHeight(36), s.Padding(5, 8), s.BorderWidth(1),
		motion.FieldFocus(),
	)

	wrap.Children(func() {
		if tags != nil {
			ui.For(tags, func(tg string) string { return tg }, func(tg string) {
				tagVal := tg
				Tag(tagVal, TagOptions{
					Removable: true,
					OnRemove: func() {
						cur := tags.Peek()
						next := make([]string, 0, len(cur))
						for _, item := range cur {
							if item != tagVal {
								next = append(next, item)
							}
						}
						tags.Set(next)
					},
				}).Style(
					motion.TagPop(),
					ui.LivePose(func() s.Transform {
						if dupTag.Get() == tagVal {
							return s.Transform{X: nudgeX.Get()}
						}
						return s.Transform{}
					}),
				)
			})
		}

		ti := ui.TextInputBase(draft).Placeholder(placeholder).OnSubmit(func() {
			if draft == nil || tags == nil {
				return
			}
			val := strings.TrimSpace(draft.Peek())
			if val == "" {
				return
			}
			cur := tags.Peek()
			exists := false
			for _, item := range cur {
				if item == val {
					exists = true
					break
				}
			}
			if !exists {
				next := make([]string, len(cur)+1)
				copy(next, cur)
				next[len(cur)] = val
				tags.Set(next)
			} else {
				dupTag.Set(val)
				triggerNudge()
			}
			draft.Set("")
		})
		inpEl = ti.FocusRing(false).Style(
			s.MinWidth(100), s.Grow(1), s.Height(24),
			theme.Style(func(tok *theme.Tokens) s.Attr {
				phColor := tok.TextDisabled
				if wrap.FocusWithin() {
					phColor = tok.TextDisabled.Alpha(0.60)
				}
				return s.Of(s.FontSize(tok.Type.Small), s.TextColor(tok.TextPrimary), s.PlaceholderColor(phColor))
			}),
		)
	})

	wrap.Style(theme.Style(func(tok *theme.Tokens) s.Attr {
		focused := inpEl.Focused() || wrap.FocusWithin()
		border := tok.LineControl
		ringSpread := float32(0)
		ringColor := tok.Ring.Alpha(0)
		if focused {
			border = tok.LineFocus
			ringSpread = 3
			ringColor = tok.Ring
		}
		attrs := []s.Attr{
			s.Radius(min(tok.Radii.Button, float32(14))),
			s.Background(tok.FieldBg),
			s.BorderColor(border),
			s.Shadow(s.BoxShadow{Spread: ringSpread, Color: ringColor}),
		}
		if !focused {
			attrs = append(attrs, s.Hover(s.BorderColor(tok.LineControlHover)))
		}
		return s.Of(attrs...)
	}))
	return wrap
}

// DatePicker 日期选择触发器 + 弹出日历（基于 MyGo PopoverBase + ui.Calendar，带平滑聚焦光环与双向弹出动效）。
func DatePicker(date *ui.Signal[time.Time], open *ui.Signal[bool]) ui.Element {
	var trigger ui.Element
	trigger = ui.ButtonBase().Style(
		s.Height(32), s.MinWidth(148), s.Gap(8), s.BorderWidth(1),
		s.Align(s.Center), s.Justify(s.SpaceBetween), s.Cursor(s.CursorPointer),
		motion.FieldFocus(),
	)
	trigger.Style(theme.Style(func(tok *theme.Tokens) s.Attr {
		padX := float32(11)
		if tok.Radii.Button >= theme.RadiusFull/2 {
			padX = 14
		}
		active := (open != nil && open.Get()) || trigger.Focused()
		border := tok.LineControl
		ringSpread := float32(0)
		ringColor := tok.Ring.Alpha(0)
		if active {
			border = tok.LineFocus
			ringSpread = 3
			ringColor = tok.Ring
		}
		attrs := []s.Attr{
			s.Padding(0, 10, 0, padX),
			s.Radius(tok.Radii.Button),
			s.Background(tok.FieldBg),
			s.BorderColor(border),
			s.Shadow(s.BoxShadow{Spread: ringSpread, Color: ringColor}),
		}
		if !active {
			attrs = append(attrs, s.Hover(s.BorderColor(tok.LineControlHover)))
		}
		return s.Of(attrs...)
	}))

	trigger.Children(func() {
		ui.Text(func() string {
			if date != nil {
				if d := date.Get(); !d.IsZero() {
					return d.Format("2006-01-02")
				}
			}
			return "选择日期"
		}).Style(
			s.FontFeatures("tnum"), s.SingleLine(true),
			theme.Style(func(tok *theme.Tokens) s.Attr {
				return s.Of(s.FontSize(tok.Type.Small), s.TextColor(tok.TextPrimary))
			}),
		)
		icons.View(icons.Calendar, 14).Style(theme.Style(func(tok *theme.Tokens) s.Attr {
			return s.TextColor(tok.TextTertiary)
		}))
	})
	if open != nil {
		trigger.OnClick(func() { open.Set(!open.Peek()) })
		ui.PopoverBase(trigger, open, func(panel ui.Element) {
			panel.Style(
				s.Padding(10), s.BorderWidth(1),
				motion.Popover(),
				theme.Style(func(tok *theme.Tokens) s.Attr {
					return s.Of(
						s.Radius(tok.Radii.LG),
						s.Background(tok.Overlay),
						s.BorderColor(tok.CardLine),
						theme.ShadowAttr(tok.Shadow.E1),
					)
				}),
			)
			ui.Calendar(date).OnChange(func() { open.Set(false) })
		})
	}
	return trigger
}

// ColorPicker 颜色选择触发器 + 弹出面板（基于 MyGo PopoverBase + ui.ColorPicker，带平滑聚焦光环）。
func ColorPicker(col *ui.Signal[s.Color], open *ui.Signal[bool]) ui.Element {
	curColor := func(tok *theme.Tokens) s.Color {
		if col != nil {
			if c := col.Get(); c.IsSet() {
				return c
			}
		}
		return tok.Accent
	}

	var trigger ui.Element
	trigger = ui.ButtonBase().Style(
		s.Height(32), s.Gap(8), s.BorderWidth(1), s.Align(s.Center), s.Cursor(s.CursorPointer),
		motion.FieldFocus(),
	)
	trigger.Style(theme.Style(func(tok *theme.Tokens) s.Attr {
		padX := float32(10)
		if tok.Radii.Button >= theme.RadiusFull/2 {
			padX = 12
		}
		active := (open != nil && open.Get()) || trigger.Focused()
		border := tok.LineControl
		ringSpread := float32(0)
		ringColor := tok.Ring.Alpha(0)
		if active {
			border = tok.LineFocus
			ringSpread = 3
			ringColor = tok.Ring
		}
		attrs := []s.Attr{
			s.Padding(0, padX),
			s.Radius(tok.Radii.Button),
			s.Background(tok.FieldBg),
			s.BorderColor(border),
			s.Shadow(s.BoxShadow{Spread: ringSpread, Color: ringColor}),
		}
		if !active {
			attrs = append(attrs, s.Hover(s.BorderColor(tok.LineControlHover)))
		}
		return s.Of(attrs...)
	}))

	trigger.Children(func() {
		ui.Box().Style(
			s.Width(15), s.Height(15), s.Radius(8), s.BorderWidth(1), s.NoShrink(true),
			theme.Style(func(tok *theme.Tokens) s.Attr {
				return s.Of(s.Background(curColor(tok)), s.BorderColor(tok.Ring))
			}),
		)
		readTok := theme.Reader()
		ui.Text(func() string {
			c := curColor(readTok())
			return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)
		}).Style(
			s.SingleLine(true),
			theme.Style(func(tok *theme.Tokens) s.Attr {
				return s.Of(s.Font(tok.Mono), s.FontSize(tok.Type.Caption), s.TextColor(tok.TextPrimary))
			}),
		)
	})
	if open != nil {
		trigger.OnClick(func() { open.Set(!open.Peek()) })
		ui.PopoverBase(trigger, open, func(panel ui.Element) {
			panel.Style(
				s.Padding(12), s.BorderWidth(1),
				motion.Popover(),
				theme.Style(func(tok *theme.Tokens) s.Attr {
					return s.Of(
						s.Radius(tok.Radii.LG),
						s.Background(tok.Overlay),
						s.BorderColor(tok.CardLine),
						theme.ShadowAttr(tok.Shadow.E1),
					)
				}),
			)
			ui.ColorPicker(col)
		})
	}
	return trigger
}

// UploadFile 已添加的上传项。
type UploadFile struct {
	Name string
	Size string
}

// Upload 文件上传区（柔和虚线/细边落点 + 已选文件列表 + 单个移除）。
func Upload(files *ui.Signal[[]UploadFile], onPick func()) ui.Element {
	return ui.Column().Style(s.Gap(8)).Children(func() {
		zone := ui.ButtonBase().Style(
			s.Width(s.Fill), s.Padding(24, 20), s.BorderWidth(1), s.BorderStyle(s.Dashed),
			s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
			motion.HoverColors(),
			theme.Style(func(tok *theme.Tokens) s.Attr {
				return s.Of(
					s.Radius(tok.Radii.LG),
					s.Background(tok.FillHover),
					s.BorderColor(tok.LineControlHover),
					s.Hover(s.BorderColor(tok.TextTertiary)),
				)
			}),
		)
		if onPick != nil {
			zone.OnClick(onPick)
		}
		zone.Children(func() {
			ui.Column().Style(s.Align(s.Center), s.Justify(s.Center), s.Gap(6)).Children(func() {
				ui.Box().Style(
					s.Width(40), s.Height(40), s.Margin(0, 0, 4, 0), s.BorderWidth(1),
					s.Align(s.Center), s.Justify(s.Center),
					theme.Style(func(tok *theme.Tokens) s.Attr {
						return s.Of(
							s.Radius(tok.Radii.LG),
							s.Background(tok.Raised),
							s.BorderColor(tok.LineSubtle),
							s.TextColor(tok.TextSecondary),
							theme.ShadowAttr(tok.Shadow.Card),
						)
					}),
				).Children(func() {
					icons.View(icons.CloudUpload, 20)
				})
				ui.Text("点击选择或拖入文件").Style(
					s.FontWeight(500), s.SingleLine(true),
					theme.Style(func(tok *theme.Tokens) s.Attr {
						return s.Of(s.FontSize(tok.Type.Small), s.TextColor(tok.TextPrimary))
					}),
				)
				Caption("支持 PNG、JPG、PDF，单个不超过 20 MB")
			})
		})

		if files != nil {
			ui.Show(func() bool { return len(files.Get()) > 0 }, func() {
				ui.Column().Style(s.Gap(4)).Children(func() {
					ui.For(files, func(f UploadFile) string { return f.Name + "|" + f.Size }, func(f UploadFile) {
						file := f
						ui.Row().Style(
							s.Align(s.Center), s.Justify(s.SpaceBetween), s.Padding(7, 10), s.BorderWidth(1),
							theme.Style(func(tok *theme.Tokens) s.Attr {
								return s.Of(s.Radius(tok.Radii.MD), s.Background(tok.Raised), s.BorderColor(tok.LineSubtle))
							}),
						).Children(func() {
							ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
								icons.View(icons.FileText, 15).Style(theme.Style(func(tok *theme.Tokens) s.Attr {
									return s.TextColor(tok.TextSecondary)
								}))
								ui.Text(file.Name).Style(
									s.SingleLine(true),
									theme.Style(func(tok *theme.Tokens) s.Attr {
										return s.Of(s.FontSize(tok.Type.Small), s.TextColor(tok.TextPrimary))
									}),
								)
								if file.Size != "" {
									Caption(file.Size)
								}
							})
							IconButton(icons.Trash2, "移除 "+file.Name, IconButtonOptions{
								Size: SizeSM,
								OnClick: func() {
									cur := files.Peek()
									next := make([]UploadFile, 0, len(cur))
									removed := false
									for _, item := range cur {
										if !removed && item == file {
											removed = true
											continue
										}
										next = append(next, item)
									}
									files.Set(next)
								},
							})
						})
					})
				})
			})
		}
	})
}
