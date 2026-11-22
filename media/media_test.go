package media_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/kittors/satin-mygo/internal/uitest"
	"github.com/kittors/satin-mygo/media"
	"github.com/kittors/satin-mygo/theme"
)

func TestAudioPlayerPlayMuteAndLeftVolume(t *testing.T) {
	st := media.PlayerState{
		Volume:     0.75,
		CurrentSec: 42,
		TotalSec:   185,
		ShowVolume: true,
	}

	tt := uitest.New(560, 140, func(c *ui.Context) {
		tok := theme.Apply(c)
		ui.Box(c).Fill().Background(tok.Canvas).Padding(20).Children(func() {
			media.AudioPlayer(c, "雨夜站台环境音 · 第 2 轨", &st)
		})
	})

	cam := uitest.NewCam(t, tt, 2)
	cam.LightDark("audio-player")

	if err := tt.Click("播放"); err != nil {
		t.Fatalf("点击播放失败: %v", err)
	}
	tt.Frame()
	if !st.Playing {
		t.Errorf("点击播放后 Playing 应为 true")
	}
	if err := tt.Click("静音"); err != nil {
		t.Fatalf("点击静音失败: %v", err)
	}
	tt.Frame()
	if !st.Muted {
		t.Errorf("点击静音后 Muted 应为 true")
	}
}
