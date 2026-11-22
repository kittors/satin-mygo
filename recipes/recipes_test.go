package recipes_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/kittors/satin-mygo/internal/uitest"
	"github.com/kittors/satin-mygo/recipes"
	"github.com/kittors/satin-mygo/theme"
)

func TestAll8RecipesDesktopAndCompact(t *testing.T) {
	admin := recipes.NewAdminState()
	settings := recipes.NewSettingsState()
	auth := &recipes.AuthState{Email: "lin@jingxu.studio"}
	dash := &recipes.DashboardState{}
	chatSt := recipes.NewChatRecipeState()
	order := recipes.NewOrderState()
	wiz := recipes.NewWizardState()

	cases := []struct {
		name string
		view func(c *ui.Context)
	}{
		{"01-admin-table", func(c *ui.Context) { theme.Apply(c); recipes.AdminTableView(c, admin) }},
		{"02-settings", func(c *ui.Context) { theme.Apply(c); recipes.SettingsView(c, settings) }},
		{"03-auth", func(c *ui.Context) { theme.Apply(c); recipes.AuthView(c, auth) }},
		{"04-dashboard", func(c *ui.Context) { theme.Apply(c); recipes.DashboardView(c, dash) }},
		{"05-chat", func(c *ui.Context) { theme.Apply(c); recipes.ChatRecipeView(c, chatSt) }},
		{"06-landing", func(c *ui.Context) { theme.Apply(c); recipes.LandingView(c, func() {}) }},
		{"07-order", func(c *ui.Context) { theme.Apply(c); recipes.OrderView(c, order) }},
		{"08-wizard", func(c *ui.Context) { theme.Apply(c); recipes.WizardView(c, wiz) }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// 默认窗口 1280×800（浅色 + 深色）
			tt := uitest.New(1280, 800, tc.view)
			cam := uitest.NewCam(t, tt, 1)
			cam.LightDark("1280x800")

			// 最小桌面窗口 960×600（浅色校验防溢出与截断）
			tt.SetSize(960, 600)
			tt.Frame()
			cam.Shot("960x600-light")

			// 基础去 AI 味断言：绝不出现「在线」与调试耗时
			if tt.HasText("在线") || tt.HasText("服务端算了") {
				t.Errorf("%s 出现禁止的 AI 味文案", tc.name)
			}
		})
	}
}
