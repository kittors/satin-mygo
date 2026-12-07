// Package markdown 提供 Satin 风格的静态与流式 Markdown 渲染组件（基于 MyGo 1.0 ui/markdown）。
//
// 自动应用 Satin 浅深主题令牌（支持深浅色实时切换）、代码块凹槽与细边、以及严格的链接协议白名单过滤。
package markdown

import (
	"net/url"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mymd "github.com/egoist/mygo/ui/markdown"
	"github.com/kittors/satin-mygo/theme"
)

// SafeURL 仅放行安全链接协议（http / https / mailto / 站内锚点与相对路径），
// 过滤包含控制字符、Tab、换行绕过的 javascript:/data:/vbscript: 协议（与 Web 端 #4 对齐）。
func SafeURL(raw string) bool {
	cleaned := strings.Map(func(r rune) rune {
		if r <= 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, raw)
	if cleaned == "" {
		return false
	}
	if strings.HasPrefix(cleaned, "#") || strings.HasPrefix(cleaned, "/") {
		return true
	}
	u, err := url.Parse(cleaned)
	if err != nil {
		return false
	}
	if u.Scheme == "" {
		return true
	}
	switch strings.ToLower(u.Scheme) {
	case "http", "https", "mailto":
		return true
	default:
		return false
	}
}

// Options Satin Markdown 渲染选项。
type Options struct {
	OnLink   func(url string)
	OnTask   func(line int, checked bool)
	WrapCode bool
}

var (
	lightTok = theme.Resolve(theme.Config{Mode: theme.ModeLight}, false)
	darkTok  = theme.Resolve(theme.Config{Mode: theme.ModeDark}, true)

	mdText        = s.LightDark(lightTok.TextPrimary, darkTok.TextPrimary)
	mdMuted       = s.LightDark(lightTok.TextTertiary, darkTok.TextTertiary)
	mdCodeBg      = s.LightDark(lightTok.Sunken, darkTok.Sunken)
	mdQuoteBar    = s.LightDark(lightTok.LineControlHover, darkTok.LineControlHover)
	mdQuoteText   = s.LightDark(lightTok.TextSecondary, darkTok.TextSecondary)
	mdRule        = s.LightDark(lightTok.LineSubtle, darkTok.LineSubtle)
	mdTableHeader = s.LightDark(lightTok.Sunken.Alpha(0.55), darkTok.Sunken.Alpha(0.55))
)

func buildOptions(o *Options) *mymd.Options {
	c := ui.Current()
	tok := theme.Of()
	mt := mymd.DefaultTheme(tok.UI)
	mt.Text = mdText
	mt.Muted = mdMuted
	mt.Link = mdText
	mt.Code = mdText
	mt.CodeBackground = mdCodeBg
	mt.QuoteBar = mdQuoteBar
	mt.QuoteText = mdQuoteText
	mt.Rule = mdRule
	mt.TableBorder = mdRule
	mt.TableHeader = mdTableHeader
	mt.FontSize = tok.Type.Body
	mt.CodeFont = tok.Mono

	out := &mymd.Options{
		Theme: mt,
		OnLink: func(dest string) {
			if !SafeURL(dest) {
				return
			}
			if o != nil && o.OnLink != nil {
				o.OnLink(dest)
				return
			}
			c.OpenURL(dest)
		},
	}
	if o != nil {
		out.OnTask = o.OnTask
		out.WrapCode = o.WrapCode
	}
	return out
}

// View 渲染静态或信号驱动的 Markdown 文档。
func View[V ui.StringValue](src V, opts ...*Options) *mymd.ViewElement {
	var o *Options
	if len(opts) > 0 {
		o = opts[0]
	}
	return mymd.View(src, buildOptions(o))
}

// Stream 渲染流式增量 Markdown（done 为 true 后自动转为终态，支持静态值或信号/函数）。
func Stream[V ui.StringValue, D ui.BoolValue](src V, done D, opts ...*Options) *mymd.ViewElement {
	var o *Options
	if len(opts) > 0 {
		o = opts[0]
	}
	return mymd.Stream(src, done, buildOptions(o))
}
