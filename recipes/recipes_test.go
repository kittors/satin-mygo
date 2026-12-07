package recipes_test

import (
	"testing"

	"github.com/kittors/satin-mygo/internal/uitest"
	"github.com/kittors/satin-mygo/recipes"
	"github.com/kittors/satin-mygo/theme"
)

func TestAll8RecipesDesktopAndCompact(t *testing.T) {
	admin := recipes.NewAdminState()
	settings := recipes.NewSettingsState()
	auth := recipes.NewAuthState("lin@jingxu.studio")
	dash := recipes.NewDashboardState()
	chatSt := recipes.NewChatRecipeState()
	order := recipes.NewOrderState()
	wiz := recipes.NewWizardState()

	cases := []struct {
		name string
		view func()
	}{
		{"01-admin-table", func() { theme.Apply(); recipes.AdminTableView(admin) }},
		{"02-settings", func() { theme.Apply(); recipes.SettingsView(settings) }},
		{"03-auth", func() { theme.Apply(); recipes.AuthView(auth) }},
		{"04-dashboard", func() { theme.Apply(); recipes.DashboardView(dash) }},
		{"05-chat", func() { theme.Apply(); recipes.ChatRecipeView(chatSt) }},
		{"06-landing", func() { theme.Apply(); recipes.LandingView(func() {}) }},
		{"07-order", func() { theme.Apply(); recipes.OrderView(order) }},
		{"08-wizard", func() { theme.Apply(); recipes.WizardView(wiz) }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// 默认窗口 1280×800（浅色 + 深色）
			tt := uitest.New(1280, 800, tc.view)
			cam := uitest.NewCam(t, tt, 1)
			cam.LightDark("1280x800")

			// 最小桌面窗口 960×600（浅色校验防溢出与截断）
			tt.Resize(960, 600)
			tt.Frame()
			cam.Shot("960x600-light")

			// 基础去 AI 味断言：绝不出现「在线」与调试耗时
			if tt.HasText("在线") || tt.HasText("服务端算了") {
				t.Errorf("%s 出现禁止的 AI 味文案", tc.name)
			}
			uitest.AssertClean(t, tt)
		})
	}
}
