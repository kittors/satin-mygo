// Package icons 提供 Satin 146 个单色线性图标（Lucide ISC 许可，1.5px 线宽，圆角端点）。
//
// 每个图标作为独立常量导出，Go 链接器会自动裁剪未引用的图标；
// 如需按字符串名动态查表（例如设计稿总览），请单独导入子包 icons/registry。
package icons

import (
	"fmt"
	"sync"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Def 为单个 24×24 viewBox 图标的内部 SVG 图形定义。
type Def string

var svgCache sync.Map // Def -> *ui.SVG

// Document 将单个图标定义组装为标准 SVG 文档字符串（线宽 1.5、圆角端点、currentColor）。
func Document(d Def) string {
	return fmt.Sprintf(
		`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round">%s</svg>`,
		string(d),
	)
}

// SVG 按需解析并缓存 *ui.SVG（同一图标仅解析一次）。
func SVG(d Def) *ui.SVG {
	if d == "" {
		return nil
	}
	if v, ok := svgCache.Load(d); ok {
		return v.(*ui.SVG)
	}
	s := ui.MustParseSVG([]byte(Document(d)))
	actual, _ := svgCache.LoadOrStore(d, s)
	return actual.(*ui.SVG)
}

// View 绘制一个单色线性图标；size<=0 默认 16；不传 color 时自动继承上下文文字颜色。
func View(d Def, size float32, color ...style.Color) ui.Element {
	if size <= 0 {
		size = 16
	}
	attrs := []style.Attr{
		style.Width(size),
		style.Height(size),
		style.NoShrink(true),
	}
	if len(color) > 0 && color[0].A > 0 {
		attrs = append(attrs, style.TextColor(color[0]))
	}
	return ui.Icon(SVG(d)).Style(attrs...)
}
