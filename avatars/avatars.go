// Package avatars 提供 Satin 预设头像（C 方向 12 张圆润头肩像）与头像组件。
//
// 硬性规范（AI 味根源「假」）：严禁文字头像！
// 有照片显示照片，无照片按 seed/name 用 FNV-1a 稳定映射到 a1..a12 预设之一；
// 24px 及以下自动切换简化线条版；深色主题不反色、沿用压暗调色板。
package avatars

import (
	"fmt"
	"strings"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kittors/satin-mygo/theme"
)

// Count 为预设头像总数（a1..a12）。
const Count = 12

// IDs 返回全部 12 张预设头像编号。
func IDs() []string {
	out := make([]string, len(presets))
	for i, p := range presets {
		out[i] = p.ID
	}
	return out
}

// PresetID 使用与 Web 端完全一致的 FNV-1a 算法（逐码点哈希）将任意种子稳定映射到 a1..a12。
func PresetID(seed string) string {
	var h uint32 = 0x811c9dc5
	for _, r := range seed {
		h ^= uint32(r)
		h *= 0x01000193
	}
	return presets[h%uint32(len(presets))].ID
}

func colorHex(c s.Color) string {
	return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
}

func resolveColor(name string, ap theme.AvatarPalette) string {
	switch name {
	case "bg":
		return colorHex(ap.Bg)
	case "ink":
		return colorHex(ap.Ink)
	case "face":
		return colorHex(ap.Face)
	case "black":
		return colorHex(ap.Black)
	case "brown":
		return colorHex(ap.Brown)
	case "gray":
		return colorHex(ap.Gray)
	case "blue":
		return colorHex(ap.Blue)
	case "green":
		return colorHex(ap.Green)
	case "pink":
		return colorHex(ap.Pink)
	case "violet":
		return colorHex(ap.Violet)
	case "beard":
		return colorHex(ap.Beard)
	default:
		return colorHex(ap.Face)
	}
}

func expandPath(d string) string {
	if strings.HasPrefix(d, "#") {
		if v, ok := sharedPaths[d[1:]]; ok {
			return v
		}
	}
	return d
}

// Document 生成指定编号、尺寸与调色板的预设头像完整 SVG 字符串。
// size <= 24 自动启用简化版（去掉脖子、耳朵、嘴和眼镜，线条加粗至 1.2）。
func Document(id string, size float32, ap theme.AvatarPalette) string {
	p := presets[0]
	for _, item := range presets {
		if item.ID == id {
			p = item
			break
		}
	}
	small := size <= 24
	inkHex := colorHex(ap.Ink)
	faceHex := colorHex(ap.Face)
	bgHex := colorHex(ap.Bg)
	shirtHex := resolveColor(p.Shirt, ap)

	sw := "0.7"
	if small {
		sw = "1.2"
	}

	var b strings.Builder
	fmt.Fprintf(&b,
		`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="2.6 2 18.8 18.8" fill="none" stroke="%s" stroke-width="%s" stroke-linecap="round" stroke-linejoin="round">`,
		inkHex, sw,
	)
	fmt.Fprintf(&b, `<rect width="24" height="24" fill="%s" stroke="none"/>`, bgHex)

	bodyPath := sharedPaths["B"]
	if small {
		bodyPath = sharedPaths["b"]
	}
	bodyTag := fmt.Sprintf(`<path d="%s" fill="%s"/>`, bodyPath, shirtHex)

	var layersBuf strings.Builder
	for _, l := range p.Layers {
		if small && l.Mode == 1 {
			continue
		}
		if !small && l.Mode == 2 {
			continue
		}
		fill := faceHex
		switch l.Fill {
		case "":
			fill = faceHex
		case "none":
			fill = "none"
		case "ink":
			fill = inkHex
		default:
			fill = resolveColor(l.Fill, ap)
		}
		strokeAttr := ""
		if l.NoStroke || l.Fill == "ink" {
			strokeAttr = ` stroke="none"`
		} else if l.Stroke != "" {
			strokeAttr = fmt.Sprintf(` stroke="%s"`, resolveColor(l.Stroke, ap))
		}
		swAttr := ""
		if l.StrokeWidth > 0 {
			swAttr = fmt.Sprintf(` stroke-width="%g"`, l.StrokeWidth)
		}
		fmt.Fprintf(&layersBuf, `<path d="%s" fill="%s"%s%s/>`, expandPath(l.D), fill, strokeAttr, swAttr)
	}

	if small {
		b.WriteString(bodyTag)
		b.WriteString(layersBuf.String())
	} else {
		b.WriteString(layersBuf.String())
		b.WriteString(bodyTag)
		fmt.Fprintf(&b, `<path d="%s" fill="none"/>`, sharedPaths["M"])
	}
	eyePath := sharedPaths["Y"]
	if small {
		eyePath = sharedPaths["y"]
	}
	fmt.Fprintf(&b, `<path d="%s" fill="%s" stroke="none"/></svg>`, eyePath, inkHex)
	return b.String()
}

type cacheKey struct {
	id    string
	small bool
	ap    theme.AvatarPalette
}

var svgCache sync.Map // cacheKey -> *ui.SVG

// SVG 按 (id, small, palette) 缓存已解析的 *ui.SVG。
func SVG(id string, size float32, ap theme.AvatarPalette) *ui.SVG {
	k := cacheKey{id: id, small: size <= 24, ap: ap}
	if v, ok := svgCache.Load(k); ok {
		return v.(*ui.SVG)
	}
	sv := ui.MustParseSVG([]byte(Document(id, size, ap)))
	actual, _ := svgCache.LoadOrStore(k, sv)
	return actual.(*ui.SVG)
}

// Status 头像右下角状态指示点（语义色）。
type Status uint8

const (
	StatusNone Status = iota
	StatusOnline
	StatusBusy
	StatusAway
	StatusOffline
)

// Options 头像组件选项（不支持文字头像：无 Photo 时必走 Seed 或 ID 选预设）。
type Options struct {
	Seed   string     // 按名字/ID 稳定选预设（FNV-1a）
	ID     string     // 直接指定 a1..a12（优先于 Seed）
	Photo  *ui.Bitmap // 可选外部照片；有照片优先显示照片
	Size   float32    // 直径（DIP），默认 32
	Status Status     // 可选状态圆点
	Label  string     // 无障碍名称
}

// View 绘制一个 Satin 圆形头像。
func View(opts Options) ui.Element {
	sz := opts.Size
	if sz <= 0 {
		sz = 32
	}
	id := opts.ID
	if id == "" {
		id = PresetID(opts.Seed)
	}

	wrap := ui.Box().Style(
		s.Width(sz), s.Height(sz), s.NoShrink(true), s.Radius(sz/2),
		theme.Style(func(tok *theme.Tokens) s.Attr {
			return s.Background(tok.Avatar.Bg)
		}),
	)
	if opts.Label != "" {
		wrap = wrap.Label(opts.Label)
	}
	wrap.Children(func() {
		clip := ui.Box().Style(
			s.Width(s.Fill), s.Height(s.Fill), s.Radius(sz/2), s.Overflow(s.Clip), s.BorderWidth(1),
			theme.Style(func(tok *theme.Tokens) s.Attr {
				return s.BorderColor(tok.Ring)
			}),
		)
		clip.Children(func() {
			if opts.Photo != nil {
				ui.Image(opts.Photo).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
			} else {
				readTok := theme.Reader()
				ui.Image(func() ui.ImageSource {
					return SVG(id, sz, readTok().Avatar)
				}).Style(s.Width(s.Fill), s.Height(s.Fill))
			}
		})
		if opts.Status != StatusNone {
			dotSize := max(float32(7), sz*0.26)
			if dotSize > 11 {
				dotSize = 11
			}
			status := opts.Status
			ui.Box().Style(
				s.Width(dotSize), s.Height(dotSize),
				s.Radius(dotSize/2), s.BorderWidth(1.5),
				s.Position(s.Absolute), s.Right(0), s.Bottom(0),
				theme.Style(func(tok *theme.Tokens) s.Attr {
					var dotColor s.Color
					switch status {
					case StatusOnline:
						dotColor = tok.Success
					case StatusBusy:
						dotColor = tok.Danger
					case StatusAway:
						dotColor = tok.Warning
					default:
						dotColor = tok.TextTertiary
					}
					return s.Of(s.Background(dotColor), s.BorderColor(tok.Raised))
				}),
			)
		}
	})
	return wrap
}

// Group 绘制叠放头像组（超限自动显示 +N 计数圆标）。
func Group(items []Options, size float32, maxShow int) ui.Element {
	if size <= 0 {
		size = 28
	}
	if maxShow <= 0 {
		maxShow = 5
	}
	overlap := -size * 0.28
	shown := items
	extra := 0
	if len(items) > maxShow {
		shown = items[:maxShow]
		extra = len(items) - maxShow
	}
	row := ui.Row().Style(s.Align(s.Center), s.NoShrink(true))
	row.Children(func() {
		for i, it := range shown {
			it.Size = size
			slotAttrs := []s.Attr{
				s.Width(size + 2), s.Height(size + 2),
				s.Radius((size + 2) / 2), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
				theme.Style(func(tok *theme.Tokens) s.Attr { return s.Background(tok.Raised) }),
			}
			if i > 0 {
				slotAttrs = append(slotAttrs, s.MarginStart(overlap))
			}
			ui.Box().Style(slotAttrs...).Children(func() {
				View(it)
			})
		}
		if extra > 0 {
			badge := ui.Box().Style(
				s.Width(size+2), s.Height(size+2),
				s.Radius((size+2)/2), s.BorderWidth(1.5),
				s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true), s.MarginStart(overlap),
				theme.Style(func(tok *theme.Tokens) s.Attr {
					return s.Of(s.Background(tok.Sunken), s.BorderColor(tok.Raised))
				}),
			)
			badge.Children(func() {
				ui.Textf("+%d", extra).Style(
					s.FontSize(max(10, size*0.38)), s.SingleLine(true),
					theme.Style(func(tok *theme.Tokens) s.Attr { return s.TextColor(tok.TextSecondary) }),
				)
			})
		}
	})
	return row
}
