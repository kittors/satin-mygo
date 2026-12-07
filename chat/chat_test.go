package chat_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/kittors/satin-mygo/chat"
	"github.com/kittors/satin-mygo/internal/uitest"
	"github.com/kittors/satin-mygo/theme"
)

func TestChatEmptySendStopAndGroupAvatars(t *testing.T) {
	st := chat.NewState()
	st.ModelID.Set("fine")
	st.Attachments.Set([]chat.Attachment{
		{ID: "att1", Name: "station-night.jpg", Kind: "image"},
	})
	msgs := ui.NewSignalFunc([]chat.Message(nil), nil)
	sentCount := 0
	stopped := false

	models := []chat.ModelOption{
		{ID: "fast", Label: "分镜模型 · 快速", Short: "快速"},
		{ID: "fine", Label: "分镜模型 · 精细", Short: "精细"},
	}

	tt := uitest.New(760, 560, func() {
		theme.Apply()
		chat.View(st, msgs, chat.Options{
			Title:        "分镜助手",
			ContextLabel: "候车厅 · 第 1 集",
			Permission:   "只读",
			Models:       models,
			EmptyTitle:   "候车厅 · 第 1 集",
			EmptyContext: "上次停在雨夜站台镜头",
			Suggestions: []chat.Suggestion{
				{Title: "拆解雨夜站台分镜", Prompt: "把雨夜站台拆成 4 个镜头，标注景别与时长"},
				{Title: "检查对白节奏", Prompt: "核对第一幕对白是否偏长"},
			},
			OnAttach:  func() {},
			OnNewChat: func() { msgs.Set(nil) },
			OnSend: func(text string, atts []chat.Attachment) {
				sentCount++
				cur := msgs.Peek()
				next := append(append([]chat.Message(nil), cur...),
					chat.Message{ID: "u1", Role: chat.RoleUser, Content: text, Attachments: atts},
					chat.Message{ID: "a1", Role: chat.RoleAssistant, Thinking: true},
				)
				msgs.Set(next)
				st.Generating.Set(true)
			},
			OnStop: func() {
				stopped = true
				st.Generating.Set(false)
			},
		})
	})

	cam := uitest.NewCam(t, tt, 2)
	cam.LightDark("chat-empty")

	// 严禁 AI 对话出现「在线」废话
	if tt.HasText("在线") {
		t.Errorf("AI 对话顶栏不应显示「在线」")
	}

	// 点击建议填入输入框并发送
	if err := tt.Click("拆解雨夜站台分镜"); err != nil {
		t.Fatalf("点击建议失败: %v", err)
	}
	tt.Frame()
	if st.Input.Peek() == "" {
		t.Fatalf("点击建议后输入框应自动填入文案")
	}

	// 发送消息 → 进入「正在思考」+ 停止按钮交叉淡入缩放
	if err := tt.Click("发送"); err != nil {
		t.Fatalf("点击发送失败: %v", err)
	}
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	if sentCount != 1 || !st.Generating.Peek() {
		t.Fatalf("发送失败: sentCount=%d generating=%v", sentCount, st.Generating.Peek())
	}
	if !tt.HasText("正在思考") {
		t.Errorf("等待首字应显示「正在思考」")
	}
	cam.Shot("chat-thinking")

	// 模拟流式回复到达并推进流式 reveal 帧
	cur := append([]chat.Message(nil), msgs.Peek()...)
	cur[1].Thinking = false
	cur[1].Streaming = true
	cur[1].Content = "雨夜站台可拆为 4 镜：\n\n1. **远景 4s**：列车进站灯光划过湿润站台。\n2. **中景 3s**：主角收伞抬头看时刻表。"
	msgs.Set(cur)
	for i := 0; i < 30; i++ {
		tt.Advance(uitest.FrameStep)
		tt.Frame()
	}
	cam.LightDark("chat-streaming")

	// 点停止按钮
	if err := tt.Click("停止"); err != nil {
		t.Fatalf("点击停止失败: %v", err)
	}
	tt.Frame()
	if !stopped || st.Generating.Peek() {
		t.Errorf("停止按钮未触发 OnStop")
	}
	uitest.AssertClean(t, tt)
}
