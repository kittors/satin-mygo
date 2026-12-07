package media_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kittors/satin-mygo/internal/uitest"
	"github.com/kittors/satin-mygo/media"
	"github.com/kittors/satin-mygo/theme"
)

func TestAudioPlayerPlayMuteAndLeftVolume(t *testing.T) {
	st := media.NewPlayerState(185)
	st.Volume.Set(0.75)
	st.CurrentSec.Set(42)
	st.ShowVolume.Set(true)

	tt := uitest.New(560, 140, func() {
		theme.Apply()
		ui.Box().Style(
			s.Width(s.Fill), s.Height(s.Fill), s.Padding(20),
			theme.Style(func(tok *theme.Tokens) s.Attr { return s.Background(tok.Canvas) }),
		).Children(func() {
			media.AudioPlayer("雨夜站台环境音 · 第 2 轨", st)
		})
	})

	cam := uitest.NewCam(t, tt, 2)
	cam.LightDark("audio-player")

	if err := tt.Click("播放"); err != nil {
		t.Fatalf("点击播放失败: %v", err)
	}
	tt.Frame()
	if !st.Playing.Peek() {
		t.Errorf("点击播放后 Playing 应为 true")
	}
	if err := tt.Click("静音"); err != nil {
		t.Fatalf("点击静音失败: %v", err)
	}
	tt.Frame()
	if !st.Muted.Peek() {
		t.Errorf("点击静音后 Muted 应为 true")
	}
	uitest.AssertClean(t, tt)
}
