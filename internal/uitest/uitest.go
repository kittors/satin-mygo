// Package uitest 提供 Satin MyGo 离屏渲染验收工具：
//   - 1×/2× 浅深双色截图（Shot / LightDark / Zoom）
//   - 17ms 步进逐帧联系表（Film）
//   - 像素差异比对、WCAG 对比度断言与 1.0 响应式健康断言
//
// 仅在设置环境变量 SATIN_SNAPSHOT=<目录> 时写 PNG 到磁盘，平时照常推进帧与断言。
package uitest

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kittors/satin-mygo/theme"
)

// FrameStep 为 60Hz 离屏推进的固定步长（17ms 确保每步必出一帧）。
const FrameStep = 17 * time.Millisecond

// New 创建离屏测试器并渲染首帧。
func New(w, h float32, view func()) *ui.Tester {
	tt := ui.NewTester(view, w, h)
	tt.Frame()
	return tt
}

// AssertClean 断言本次测试中不存在未追踪的信号读取、静态永不重跑 Effect 或构建期非法写信号。
func AssertClean(t testing.TB, tt *ui.Tester) {
	t.Helper()
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("存在未追踪信号读取 (Untracked): %v", u)
	}
	if se := tt.StaticEffects(); len(se) > 0 {
		t.Errorf("存在静态无依赖 Effect/Watch (StaticEffects): %v", se)
	}
	if ow := tt.OwnedWrites(); len(ow) > 0 {
		t.Errorf("存在构建期或 Effect 内非法写信号 (OwnedWrites): %v", ow)
	}
}

// Find 查找包含指定文字的元素区域，找不到时令测试失败。
func Find(t testing.TB, tt *ui.Tester, text string) ui.Rect {
	t.Helper()
	r, ok := tt.Find(text)
	if !ok {
		t.Fatalf("找不到文字 %q，当前画面文字：%q", text, tt.Texts())
	}
	return r
}

// Center 返回矩形中心点（ui.Point，DIP 坐标）。
func Center(r ui.Rect) ui.Point {
	return ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
}

// Around 把矩形四周向外扩 pad DIP。
func Around(r ui.Rect, pad float32) ui.Rect {
	return ui.Rect{X: r.X - pad, Y: r.Y - pad, W: r.W + 2*pad, H: r.H + 2*pad}
}

// Cam 离屏截图与逐帧联系表记录器。
type Cam struct {
	t      testing.TB
	tt     *ui.Tester
	dir    string
	scale  float32
	prefix string
}

// NewCam 创建截图器（scale=1 看整页，scale=2 看 Retina 细节）。
func NewCam(t testing.TB, tt *ui.Tester, scale float32) *Cam {
	t.Helper()
	if scale <= 0 {
		scale = 1
	}
	tt.SetScale(scale)
	dir := os.Getenv("SATIN_SNAPSHOT")
	if dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	name := strings.NewReplacer("/", "-", " ", "_").Replace(t.Name())
	return &Cam{t: t, tt: tt, dir: dir, scale: scale, prefix: name}
}

// Enabled 返回当前是否开启了磁盘截图落盘。
func (c *Cam) Enabled() bool { return c.dir != "" }

// Shot 保存整屏截图为 <TestName>-<name>.png。
func (c *Cam) Shot(name string) {
	c.t.Helper()
	c.tt.SetScale(c.scale)
	c.tt.Frame()
	if c.dir == "" {
		return
	}
	c.save(name, c.tt.Image())
}

// LightDark 分别以浅色与深色系统外观各渲染并保存一张整屏截图。
func (c *Cam) LightDark(name string) {
	c.t.Helper()
	c.tt.SetDark(false)
	c.Shot(name + "-light")
	c.tt.SetDark(true)
	c.Shot(name + "-dark")
	c.tt.SetDark(false)
	c.tt.Frame()
}

// Zoom 裁剪并保存 r（DIP 坐标）局部区域截图。
func (c *Cam) Zoom(name string, r ui.Rect) {
	c.t.Helper()
	c.tt.SetScale(c.scale)
	c.tt.Frame()
	if c.dir == "" {
		return
	}
	img := cropDIP(c.tt.Image(), r, c.scale)
	c.save(name, img)
}

// FilmFrame 表示联系表中的单帧画面。
type FilmFrame struct {
	Label string
	Img   *image.RGBA
}

// Film 按 step（默认 17ms）连续推进 n 帧，将每帧裁剪 r 拼成横向联系表保存。
func (c *Cam) Film(name string, r ui.Rect, frames int, step time.Duration, onStep func(i int)) []FilmFrame {
	c.t.Helper()
	if step <= 0 {
		step = FrameStep
	}
	c.tt.SetScale(c.scale)
	out := make([]FilmFrame, 0, frames)
	for i := 0; i < frames; i++ {
		if onStep != nil {
			onStep(i)
		}
		if i > 0 {
			c.tt.Advance(step)
		}
		c.tt.Frame()
		var sub *image.RGBA
		if r.W > 0 && r.H > 0 {
			sub = cropDIP(c.tt.Image(), r, c.scale)
		} else {
			sub = cloneRGBA(c.tt.Image())
		}
		out = append(out, FilmFrame{
			Label: fmt.Sprintf("f%02d", i),
			Img:   sub,
		})
	}
	if c.dir != "" && len(out) > 0 {
		c.save(name+"-film", stitchHorizontal(out, 8))
	}
	return out
}

// PixelDiffRatio 返回两张同尺寸图像的差异像素占比（0..1）。
func PixelDiffRatio(a, b image.Image) float64 {
	ab, bb := a.Bounds(), b.Bounds()
	if ab.Dx() != bb.Dx() || ab.Dy() != bb.Dy() || ab.Dx() == 0 || ab.Dy() == 0 {
		return 1
	}
	diff := 0
	total := ab.Dx() * ab.Dy()
	for y := 0; y < ab.Dy(); y++ {
		for x := 0; x < ab.Dx(); x++ {
			r1, g1, b1, a1 := a.At(ab.Min.X+x, ab.Min.Y+y).RGBA()
			r2, g2, b2, a2 := b.At(bb.Min.X+x, bb.Min.Y+y).RGBA()
			if r1 != r2 || g1 != g2 || b1 != b2 || a1 != a2 {
				diff++
			}
		}
	}
	return float64(diff) / float64(total)
}

// AssertMinContrast 断言 fg 在 bg 上的 WCAG 2.1 对比度不低于 minRatio。
func AssertMinContrast(t testing.TB, name string, fg, bg s.Color, minRatio float64) {
	t.Helper()
	r := theme.ContrastRatio(fg, bg)
	if r < minRatio {
		t.Errorf("%s 对比度 %.2f < %.2f (fg=%v bg=%v)", name, r, minRatio, fg, bg)
	}
}

func (c *Cam) save(name string, img image.Image) {
	c.t.Helper()
	p := filepath.Join(c.dir, c.prefix+"-"+name+".png")
	f, err := os.Create(p)
	if err != nil {
		c.t.Fatalf("写入截图 %s 失败: %v", p, err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		c.t.Fatalf("编码 PNG %s 失败: %v", p, err)
	}
}

func cropDIP(src image.Image, r ui.Rect, scale float32) *image.RGBA {
	sb := src.Bounds()
	x0 := max(sb.Min.X, int(r.X*scale))
	y0 := max(sb.Min.Y, int(r.Y*scale))
	x1 := min(sb.Max.X, int((r.X+r.W)*scale))
	y1 := min(sb.Max.Y, int((r.Y+r.H)*scale))
	if x1 <= x0 || y1 <= y0 {
		return image.NewRGBA(image.Rect(0, 0, 1, 1))
	}
	dst := image.NewRGBA(image.Rect(0, 0, x1-x0, y1-y0))
	draw.Draw(dst, dst.Bounds(), src, image.Point{X: x0, Y: y0}, draw.Src)
	return dst
}

func cloneRGBA(src image.Image) *image.RGBA {
	b := src.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(dst, dst.Bounds(), src, b.Min, draw.Src)
	return dst
}

func stitchHorizontal(frames []FilmFrame, gap int) *image.RGBA {
	totalW := gap
	maxH := 0
	for _, f := range frames {
		b := f.Img.Bounds()
		totalW += b.Dx() + gap
		if b.Dy() > maxH {
			maxH = b.Dy()
		}
	}
	canvas := image.NewRGBA(image.Rect(0, 0, totalW, maxH+2*gap))
	draw.Draw(canvas, canvas.Bounds(), &image.Uniform{color.RGBA{128, 128, 128, 255}}, image.Point{}, draw.Src)
	x := gap
	for _, f := range frames {
		b := f.Img.Bounds()
		draw.Draw(canvas, image.Rect(x, gap, x+b.Dx(), gap+b.Dy()), f.Img, b.Min, draw.Src)
		x += b.Dx() + gap
	}
	return canvas
}
