package main

import "testing"

func TestSatinCheckCatchesSevenRoots(t *testing.T) {
	bad := []byte(`package demo
import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)
func view() {
	ui.Avatar("林", nil)
	ui.Box().Style(
		s.MaxWidth(640),
		s.Background(s.Hex("#7c3aed")),
		s.Border(1, s.RGBA(0, 0, 0, 24)),
		s.Padding(13),
		ui.GradientFill(ui.LinearGradient{}),
		ui.Animate(&ui.Transition{Duration: 180 * time.Millisecond}),
	)
	ui.Text("WORKSPACE / PROJECTS").Style(s.FontSize(40))
	ui.Text("这是对话的开始 ✨")
	ui.Text("在这里实现页面")
	ui.PrimaryButton("提交")
}
`)
	findings, err := CheckSource("bad.go", bad)
	if err != nil {
		t.Fatal(err)
	}
	wantRules := map[string]bool{
		"no-text-avatar":             false,
		"no-hardcoded-color":         false,
		"rgba-alpha-range":           false,
		"narrow-layout-center":       false,
		"no-gradient":                false,
		"no-eyebrow-en":              false,
		"copy-self-talk":             false,
		"no-decorative-emoji":        false,
		"use-satin-component":        false,
		"spacing-grid":               false,
		"require-theme-apply":        false,
		"no-placeholder-template":    false,
		"type-scale":                 false,
		"transition-explicit-colors": false,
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
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kittors/satin-mygo/avatars"
	"github.com/kittors/satin-mygo/satin"
	"github.com/kittors/satin-mygo/theme"
)
func view() {
	theme.Apply()
	ui.Column().Style(
		s.Padding(16), s.Gap(12),
		theme.Style(func(tok *theme.Tokens) s.Attr {
			return s.Background(tok.Canvas)
		}),
	).Children(func() {
		avatars.View(avatars.Options{Seed: "林知远", Size: 32})
		satin.Button("保存更改", satin.ButtonOptions{Variant: satin.ButtonPrimary})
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

func TestSatinCheckRejectsLegacyMyGo0x(t *testing.T) {
	legacy := []byte(`package demo
import "github.com/egoist/mygo/ui"
func view(c *ui.Context) {
	ui.Column().AlignItems(ui.Center)
	_ = ui.Hex("#111111")
}
`)
	findings, err := CheckSource("legacy.go", legacy)
	if err != nil {
		t.Fatal(err)
	}
	legacyHits := 0
	for _, f := range findings {
		if f.Rule == "no-legacy-mygo-0x" && f.Severity == "error" {
			legacyHits++
		}
	}
	if legacyHits != 3 {
		t.Fatalf("应检出 3 处 MyGo 0.x 废弃 API 违规，实际 %d: %+v", legacyHits, findings)
	}
}
