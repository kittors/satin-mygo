// scripts/eval/stitch.go：将 /tmp/satin-mygo-eval/<batch>/ 下每个 (model, task) 的
// [without-light | without-dark | with-light | with-dark] 四张 1280×800 截图缩放拼成 2×2 对比图，方便人工按七根源打分。
//go:build ignore

package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	batch := "m1"
	if len(os.Args) > 1 {
		batch = os.Args[1]
	}
	base := filepath.Join("/tmp/satin-mygo-eval", batch)
	outDir := filepath.Join(base, "_sheets")
	_ = os.MkdirAll(outDir, 0o755)

	models, _ := os.ReadDir(base)
	tasks := []string{"admin-table", "settings", "dashboard", "chat"}
	for _, m := range models {
		if !m.IsDir() || strings.HasPrefix(m.Name(), "_") {
			continue
		}
		for _, task := range tasks {
			paths := []string{
				filepath.Join(base, m.Name(), "without", task, "_shot_light.png"),
				filepath.Join(base, m.Name(), "without", task, "_shot_dark.png"),
				filepath.Join(base, m.Name(), "with", task, "_shot_light.png"),
				filepath.Join(base, m.Name(), "with", task, "_shot_dark.png"),
			}
			// 2×2 布局：上排 without（左浅右深），下排 with（左浅右深），每格缩半为 640×400
			const cw, ch, gap = 640, 400, 12
			canvas := image.NewRGBA(image.Rect(0, 0, cw*2+gap*3, ch*2+gap*3))
			draw.Draw(canvas, canvas.Bounds(), &image.Uniform{color.RGBA{120, 120, 124, 255}}, image.Point{}, draw.Src)
			coords := [4][2]int{{gap, gap}, {cw + gap*2, gap}, {gap, ch + gap*2}, {cw + gap*2, ch + gap*2}}
			for i, p := range paths {
				img := loadHalf(p, cw, ch)
				r := image.Rect(coords[i][0], coords[i][1], coords[i][0]+cw, coords[i][1]+ch)
				draw.Draw(canvas, r, img, image.Point{}, draw.Src)
			}
			out := filepath.Join(outDir, fmt.Sprintf("%s-%s.png", m.Name(), task))
			f, err := os.Create(out)
			if err != nil {
				panic(err)
			}
			_ = png.Encode(f, canvas)
			_ = f.Close()
			fmt.Println("wrote", out)
		}
	}
}

func loadHalf(p string, w, h int) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(dst, dst.Bounds(), &image.Uniform{color.RGBA{235, 220, 220, 255}}, image.Point{}, draw.Src)
	f, err := os.Open(p)
	if err != nil {
		return dst
	}
	defer f.Close()
	src, err := png.Decode(f)
	if err != nil {
		return dst
	}
	sb := src.Bounds()
	for y := 0; y < h; y++ {
		sy := sb.Min.Y + y*sb.Dy()/h
		for x := 0; x < w; x++ {
			sx := sb.Min.X + x*sb.Dx()/w
			dst.Set(x, y, src.At(sx, sy))
		}
	}
	return dst
}
