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

// SelectOption 下拉选项定义。
type SelectOption[T comparable] struct {
	Value    T
	Label    string
	Disabled bool
}

// Select 下拉选择框（严格对齐 Satin form.css .sn-select：
// 3px 聚焦/展开外光环 180ms 平滑生长、右侧箭头 200ms EaseOutStrong 180° 旋转、220ms 展开 / 160ms 收起浮层菜单）。
func Select[T comparable](c *ui.Context, selected *T, options []SelectOption[T], placeholder string) ui.Element {
	tok := theme.Of(c)
	parts := ui.SelectBase(c, selected)

	currentLabel := placeholder
	if currentLabel == "" {
		currentLabel = "请选择"
	}
	hasValue := false
	if selected != nil {
		for _, opt := range options {
			if opt.Value == *selected {
				currentLabel = opt.Label
				hasValue = true
				break
			}
		}
	}

	open := parts.Open()
	focusedOrOpen := open || parts.Trigger.Focused()
	border := tok.LineControl
	ringSpread := float32(0)
	ringColor := tok.Ring.Alpha(0)
	if focusedOrOpen {
		border = tok.LineFocus
		ringSpread = 3
		ringColor = tok.Ring
	} else if parts.Trigger.Hovered() {
		border = tok.LineControlHover
	}

	padX := float32(11)
	if tok.Radii.Button >= theme.RadiusFull/2 {
		padX = 14
	}
	trig := parts.Trigger.
		Height(32).
		MinWidth(148).
		Padding(0, 10, 0, padX).
		Gap(8).
		Radius(tok.Radii.Button).
		Background(tok.FieldBg).
		Border(1, border).
		Shadow(0, 0, 0, ringSpread, ringColor).
		AlignItems(ui.Center).
		Justify(ui.SpaceBetween).
		Cursor(ui.CursorPointer).
		Transition(motion.FieldFocus())
	trig.Children(func() {
		fg := tok.TextPrimary
		if !hasValue {
			fg = tok.TextDisabled
		}
		ui.Text(c, currentLabel).FontSize(tok.Type.Small).TextColor(fg).SingleLine()
		rot := parts.Trigger.AnimateWith("sn-sel-chev", boolF(open)*180, 200*time.Millisecond, motion.EaseOutStrong)
		if motion.Reduced(c) {
			rot = boolF(open) * 180
		}
		ui.Box(c).Size(14, 14).Rotate(rot).TransformOrigin(0.5, 0.5).Shrink(0).Children(func() {
			icons.View(c, icons.ChevronDown, 14, tok.TextTertiary)
		})
	})

	parts.Popup(func(panel ui.Element) {
		panel = panel.
			MinWidth(160).
			Padding(4).
			Gap(2).
			Radius(tok.Radii.LG).
			Background(tok.MenuBg).
			Border(1, tok.CardLine).
			Transition(motion.Popover())
		theme.ApplyShadows(panel, tok.Shadow.Menu)
		panel.Children(func() {
			for _, opt := range options {
				isSel := selected != nil && *selected == opt.Value
				it := parts.Item(opt.Value).
					Disabled(opt.Disabled).
					Padding(6, 10).
					Gap(8).
					Radius(tok.Radii.SM).
					AlignItems(ui.Center).
					Justify(ui.SpaceBetween).
					Cursor(ui.CursorPointer).
					Transition(motion.HoverColors())
				if it.Hovered() && !opt.Disabled {
					it = it.Background(tok.FillHover)
				} else if isSel {
					it = it.Background(tok.FillSubtle)
				}
				if opt.Disabled {
					it = it.Opacity(0.45).Cursor(ui.CursorNotAllowed)
				}
				it.Children(func() {
					ui.Text(c, opt.Label).FontSize(tok.Type.Small).TextColor(tok.TextPrimary).SingleLine()
					if isSel {
						icons.View(c, icons.Check, 14, tok.TextPrimary)
					} else {
						ui.Box(c).Size(14, 14).Shrink(0)
					}
				})
			}
		})
	})

	return parts.Trigger
}

type tagInputState struct {
	dupTag string
	nudge  motion.ShakeTracker
}

// TagInput 多标签输入框（严格对齐 Satin input.css + input.js：
// 3px 聚焦光环平滑生长、新增标签 260ms 过冲弹入、移除缩隐退场、重复标签原地左右轻晃 .sn-nudge）。
func TagInput(c *ui.Context, tags *[]string, draft *string, placeholder string) ui.Element {
	tok := theme.Of(c)
	if placeholder == "" {
		placeholder = "输入标签后回车"
	}

	wrap := ui.Row(c).
		Wrap().
		AlignItems(ui.Center).
		Gap(6).
		MinHeight(36).
		Padding(5, 8).
		Radius(min(tok.Radii.Button, float32(14))).
		Background(tok.FieldBg).
		Transition(motion.FieldFocus())

	st := ui.Local(wrap, "sn-tagin-st", func() tagInputState {
		return tagInputState{}
	})
	now := c.Now()
	nudgeX, nudging := st.nudge.Sample(now)
	if nudging && !motion.Reduced(c) {
		c.AnimationFrame()
	} else {
		nudgeX = 0
	}

	var inp ui.Element
	wrap.Children(func() {
		if tags != nil {
			for i, tg := range *tags {
				idx := i
				tagVal := tg
				el := Tag(c, tagVal, TagOptions{
					Removable: true,
					OnRemove: func() {
						*tags = append((*tags)[:idx], (*tags)[idx+1:]...)
					},
				}).Key("sn-tg-" + tagVal).Transition(motion.TagPop())
				if nudging && st.dupTag == tagVal {
					el.Translate(nudgeX, 0)
				}
			}
		}
		phColor := tok.TextDisabled
		if wrap.FocusWithin() {
			phColor = tok.TextDisabled.Alpha(0.60)
		}
		inp = ui.TextInputBase(c, draft).
			MinWidth(100).
			Grow(1).
			Height(24).
			FontSize(tok.Type.Small).
			TextColor(tok.TextPrimary).
			Placeholder(placeholder).
			PlaceholderColor(phColor).
			FocusRing(false)
	})

	border := tok.LineControl
	ringSpread := float32(0)
	ringColor := tok.Ring.Alpha(0)
	if inp.Focused() || wrap.FocusWithin() {
		border = tok.LineFocus
		ringSpread = 3
		ringColor = tok.Ring
	} else if wrap.Hovered() {
		border = tok.LineControlHover
	}
	wrap = wrap.Border(1, border).Shadow(0, 0, 0, ringSpread, ringColor)

	if inp.Submitted() && draft != nil && tags != nil {
		s := strings.TrimSpace(*draft)
		if s != "" {
			exists := false
			for _, cur := range *tags {
				if cur == s {
					exists = true
					break
				}
			}
			if !exists {
				*tags = append(*tags, s)
			} else {
				st.dupTag = s
				st.nudge.Trigger(now, true)
				c.AnimationFrame()
			}
			*draft = ""
		}
	}
	return wrap
}

// DatePicker 日期选择触发器 + 弹出日历（基于 MyGo PopoverBase + ui.Calendar，带平滑聚焦光环与双向弹出动效）。
func DatePicker(c *ui.Context, date *time.Time, open *bool) ui.Element {
	tok := theme.Of(c)
	label := "选择日期"
	if date != nil && !date.IsZero() {
		label = date.Format("2006-01-02")
	}
	padX := float32(11)
	if tok.Radii.Button >= theme.RadiusFull/2 {
		padX = 14
	}
	isOpen := open != nil && *open
	trigger := ui.ButtonBase(c).
		Height(32).
		MinWidth(148).
		Padding(0, 10, 0, padX).
		Gap(8).
		Radius(tok.Radii.Button).
		Background(tok.FieldBg).
		AlignItems(ui.Center).
		Justify(ui.SpaceBetween).
		Cursor(ui.CursorPointer).
		Transition(motion.FieldFocus())
	border := tok.LineControl
	ringSpread := float32(0)
	ringColor := tok.Ring.Alpha(0)
	if isOpen || trigger.Focused() {
		border = tok.LineFocus
		ringSpread = 3
		ringColor = tok.Ring
	} else if trigger.Hovered() {
		border = tok.LineControlHover
	}
	trigger = trigger.Border(1, border).Shadow(0, 0, 0, ringSpread, ringColor)
	trigger.Children(func() {
		ui.Text(c, label).FontSize(tok.Type.Small).FontFeatures("tnum").TextColor(tok.TextPrimary).SingleLine()
		icons.View(c, icons.Calendar, 14, tok.TextTertiary)
	})
	if trigger.Clicked() && open != nil {
		*open = !*open
	}

	if open != nil {
		ui.PopoverBase(c, trigger, open, func(panel ui.Element) {
			panel = panel.
				Padding(10).
				Radius(tok.Radii.LG).
				Background(tok.Overlay).
				Border(1, tok.CardLine).
				Transition(motion.Popover())
			theme.ApplyShadows(panel, tok.Shadow.E1)
			panel.Children(func() {
				cal := ui.Calendar(c, date)
				if cal.Changed() {
					*open = false
				}
			})
		})
	}
	return trigger
}

// ColorPicker 颜色选择触发器 + 弹出面板（基于 MyGo PopoverBase + ui.ColorPicker，带平滑聚焦光环）。
func ColorPicker(c *ui.Context, col *ui.Color, open *bool) ui.Element {
	tok := theme.Of(c)
	cur := tok.Accent
	if col != nil {
		cur = *col
	}
	hex := fmt.Sprintf("#%02X%02X%02X", cur.R, cur.G, cur.B)
	padX := float32(10)
	if tok.Radii.Button >= theme.RadiusFull/2 {
		padX = 12
	}
	isOpen := open != nil && *open
	trigger := ui.ButtonBase(c).
		Height(32).
		Padding(0, padX).
		Gap(8).
		Radius(tok.Radii.Button).
		Background(tok.FieldBg).
		AlignItems(ui.Center).
		Cursor(ui.CursorPointer).
		Transition(motion.FieldFocus())
	border := tok.LineControl
	ringSpread := float32(0)
	ringColor := tok.Ring.Alpha(0)
	if isOpen || trigger.Focused() {
		border = tok.LineFocus
		ringSpread = 3
		ringColor = tok.Ring
	} else if trigger.Hovered() {
		border = tok.LineControlHover
	}
	trigger = trigger.Border(1, border).Shadow(0, 0, 0, ringSpread, ringColor)
	trigger.Children(func() {
		ui.Box(c).Size(15, 15).Radius(8).Background(cur).Border(1, tok.Ring).Shrink(0)
		ui.Text(c, hex).Font(tok.Mono).FontSize(tok.Type.Caption).TextColor(tok.TextPrimary).SingleLine()
	})
	if trigger.Clicked() && open != nil {
		*open = !*open
	}
	if open != nil {
		ui.PopoverBase(c, trigger, open, func(panel ui.Element) {
			panel = panel.
				Padding(12).
				Radius(tok.Radii.LG).
				Background(tok.Overlay).
				Border(1, tok.CardLine).
				Transition(motion.Popover())
			theme.ApplyShadows(panel, tok.Shadow.E1)
			panel.Children(func() {
				ui.ColorPicker(c, col)
			})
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
func Upload(c *ui.Context, files *[]UploadFile, onPick func()) ui.Element {
	tok := theme.Of(c)
	return ui.Column(c).Gap(8).Children(func() {
		zone := ui.ButtonBase(c).
			FillWidth().
			Padding(24, 20).
			Radius(tok.Radii.LG).
			Background(tok.FillHover).
			Border(1, tok.LineControlHover).
			BorderStyle(ui.BorderDashed).
			Center().
			Cursor(ui.CursorPointer).
			Transition(motion.HoverColors())
		if zone.Hovered() {
			zone.Border(1, tok.TextTertiary)
		}
		zone.Children(func() {
			ui.Column(c).Center().Gap(6).Children(func() {
				art := ui.Box(c).
					Size(40, 40).
					Margin(0, 0, 4, 0).
					Radius(tok.Radii.LG).
					Background(tok.Raised).
					Border(1, tok.LineSubtle).
					Center()
				theme.ApplyShadows(art, tok.Shadow.Card)
				art.Children(func() {
					icons.View(c, icons.CloudUpload, 20, tok.TextSecondary)
				})
				ui.Text(c, "点击选择或拖入文件").FontSize(tok.Type.Small).FontWeight(500).TextColor(tok.TextPrimary).SingleLine()
				Caption(c, "支持 PNG、JPG、PDF，单个不超过 20 MB")
			})
		})
		if zone.Clicked() && onPick != nil {
			onPick()
		}

		if files != nil && len(*files) > 0 {
			ui.Column(c).Gap(4).Children(func() {
				for i, f := range *files {
					idx := i
					ui.Row(c).
						AlignItems(ui.Center).
						Justify(ui.SpaceBetween).
						Padding(7, 10).
						Radius(tok.Radii.MD).
						Background(tok.Raised).
						Border(1, tok.LineSubtle).
						Children(func() {
							ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
								icons.View(c, icons.FileText, 15, tok.TextSecondary)
								ui.Text(c, f.Name).FontSize(tok.Type.Small).TextColor(tok.TextPrimary).SingleLine()
								if f.Size != "" {
									Caption(c, f.Size)
								}
							})
							IconButton(c, icons.Trash2, "移除 "+f.Name, IconButtonOptions{
								Size: SizeSM,
								OnClick: func() {
									*files = append((*files)[:idx], (*files)[idx+1:]...)
								},
							})
						})
				}
			})
		}
	})
}
