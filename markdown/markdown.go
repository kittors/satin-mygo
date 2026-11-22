// Package markdown 提供 Satin 风格的静态与流式 Markdown 渲染组件（基于 MyGo ui/markdown）。
//
// 自动应用 Satin 浅深主题令牌、代码块凹槽与细边、以及严格的链接协议白名单过滤（防 javascript:/data: 等注入）。
package markdown

import (
	"net/url"
	"strings"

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

func buildOptions(c *ui.Context, o *Options) *mymd.Options {
	tok := theme.Of(c)
	mt := mymd.DefaultTheme(tok.UI)
	mt.Text = tok.TextPrimary
	mt.Muted = tok.TextTertiary
	mt.Link = tok.TextPrimary
	mt.Code = tok.TextPrimary
	mt.CodeBackground = tok.Sunken
	mt.QuoteBar = tok.LineControlHover
	mt.QuoteText = tok.TextSecondary
	mt.Rule = tok.LineSubtle
	mt.TableBorder = tok.LineSubtle
	mt.TableHeader = tok.Sunken.Alpha(0.55)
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

// View 渲染静态 Markdown 文档。
func View(c *ui.Context, src string, opts ...*Options) ui.Element {
	var o *Options
	if len(opts) > 0 {
		o = opts[0]
	}
	return mymd.View(c, src, buildOptions(c, o))
}

// Stream 渲染流式增量 Markdown（AI 回答逐字吐出不抖动、不回跳）。
func Stream(c *ui.Context, src string, opts ...*Options) ui.Element {
	var o *Options
	if len(opts) > 0 {
		o = opts[0]
	}
	return mymd.Stream(c, src, buildOptions(c, o))
}
