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

// Select 下拉选择框（基于 SelectBase，支持键盘导航、旋转箭头、平滑弹出菜单与选中对勾）。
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
	border := tok.LineControl
	if open || parts.Trigger.Focused() {
		border = tok.LineFocus
	} else if parts.Trigger.Hovered() {
		border = tok.LineControlHover
	}

	padX := float32(11)
	if tok.Radii.Button >= theme.RadiusFull/2 {
		padX = 14
	}
	parts.Trigger.
		Height(32).
		MinWidth(148).
		Padding(0, 10, 0, padX).
		Gap(8).
		Radius(tok.Radii.Button).
		Background(tok.FieldBg).
		Border(1, border).
		AlignItems(ui.Center).
		Justify(ui.SpaceBetween).
		Cursor(ui.CursorPointer).
		Transition(motion.HoverColors()).
		Children(func() {
			fg := tok.TextPrimary
			if !hasValue {
				fg = tok.TextDisabled
			}
			ui.Text(c, currentLabel).FontSize(tok.Type.Small).TextColor(fg).SingleLine()
			rot := parts.Trigger.AnimateWith("sn-sel-chev", boolF(open)*180, motion.DurationInstant, motion.EaseOut)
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

// TagInput 多标签输入框（回车新增、点 × 删除，自动去重）。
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
		Border(1, tok.LineControl).
		Transition(motion.HoverColors())

	var inp ui.Element
	wrap.Children(func() {
		if tags != nil {
			for i, tg := range *tags {
				idx := i
				Tag(c, tg, TagOptions{
					Removable: true,
					OnRemove: func() {
						*tags = append((*tags)[:idx], (*tags)[idx+1:]...)
					},
				})
			}
		}
		inp = ui.TextInputBase(c, draft).
			MinWidth(100).
			Grow(1).
			Height(24).
			FontSize(tok.Type.Small).
			TextColor(tok.TextPrimary).
			Placeholder(placeholder).
			PlaceholderColor(tok.TextDisabled).
			FocusRing(false)
	})

	if inp.Focused() || wrap.FocusWithin() {
		wrap.Border(1, tok.LineFocus)
	}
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
			}
			*draft = ""
		}
	}
	return wrap
}

// DatePicker 日期选择触发器 + 弹出日历（基于 MyGo PopoverBase + ui.Calendar）。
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
	trigger := ui.ButtonBase(c).
		Height(32).
		MinWidth(148).
		Padding(0, 10, 0, padX).
		Gap(8).
		Radius(tok.Radii.Button).
		Background(tok.FieldBg).
		Border(1, tok.LineControl).
		AlignItems(ui.Center).
		Justify(ui.SpaceBetween).
		Cursor(ui.CursorPointer).
		Transition(motion.HoverColors())
	if open != nil && *open {
		trigger.Border(1, tok.LineFocus)
	} else if trigger.Hovered() {
		trigger.Border(1, tok.LineControlHover)
	}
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

// ColorPicker 颜色选择触发器 + 弹出面板（基于 MyGo PopoverBase + ui.ColorPicker）。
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
	trigger := ui.ButtonBase(c).
		Height(32).
		Padding(0, padX).
		Gap(8).
		Radius(tok.Radii.Button).
		Background(tok.FieldBg).
		Border(1, tok.LineControl).
		AlignItems(ui.Center).
		Cursor(ui.CursorPointer).
		Transition(motion.HoverColors())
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
