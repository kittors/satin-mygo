package main

import "testing"

func TestSatinCheckCatchesSevenRoots(t *testing.T) {
	bad := []byte(`package demo
import "github.com/egoist/mygo/ui"
func view(c *ui.Context) {
	ui.Avatar(c, "林", nil)
	ui.Box(c).MaxWidth(640).Background(ui.Hex("#7c3aed")).Border(1, ui.RGBA(0, 0, 0, 24)).Padding(13).LinearGradient(ui.LinearGradient{})
	ui.Text(c, "WORKSPACE / PROJECTS").FontSize(40)
	ui.Text(c, "这是对话的开始 ✨")
	ui.Text(c, "在这里实现页面")
	ui.PrimaryButton(c, "提交")
}
`)
	findings, err := CheckSource("bad.go", bad)
	if err != nil {
		t.Fatal(err)
	}
	wantRules := map[string]bool{
		"no-text-avatar":          false,
		"no-hardcoded-color":      false,
		"rgba-alpha-range":        false,
		"narrow-layout-center":    false,
		"no-gradient":             false,
		"no-eyebrow-en":           false,
		"copy-self-talk":          false,
		"no-decorative-emoji":     false,
		"use-satin-component":     false,
		"spacing-grid":            false,
		"require-theme-apply":     false,
		"no-placeholder-template": false,
		"type-scale":              false,
	}
	for _, f := range findings {
		if _, ok := wantRules[f.Rule]; ok {
			wantRules[f.Rule] = true
		}
	}
	for rule, hit := range wantRules {
		if !hit {
			t.Errorf("规则 %q 未检出违规代码，实际检出: %+v", rule, findings)
		}
	}
}

func TestSatinCheckCleanCodePasses(t *testing.T) {
	clean := []byte(`package demo
import (
	"github.com/egoist/mygo/ui"
	"github.com/kittors/satin-mygo/avatars"
	"github.com/kittors/satin-mygo/satin"
	"github.com/kittors/satin-mygo/theme"
)
func view(c *ui.Context) {
	tok := theme.Apply(c)
	ui.Column(c).Background(tok.Canvas).Padding(16).Gap(12).Children(func() {
		avatars.View(c, avatars.Options{Seed: "林知远", Size: 32})
		satin.Button(c, "保存更改", satin.ButtonOptions{Variant: satin.ButtonPrimary})
	})
}
`)
	findings, err := CheckSource("clean.go", clean)
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 0 {
		t.Errorf("干净规范代码不应报错或警告，实际: %+v", findings)
	}
}
