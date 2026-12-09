package router

import (
	"html/template"
	"io/fs"
	"strings"
	"testing"

	"github.com/v03413/bepusdt/static"
)

func TestOAIRouteCheckoutTemplateIsEmbedded(t *testing.T) {
	checkout, err := readCheckoutInfoFromFS(static.Checkout, "checkout/oairoute")
	if err != nil {
		t.Fatalf("read oairoute checkout info: %v", err)
	}

	if checkout.Name != "OAIRoute 收银台" {
		t.Fatalf("unexpected checkout name: %q", checkout.Name)
	}
	if checkout.Link != "https://oairoute.com" {
		t.Fatalf("unexpected checkout link: %q", checkout.Link)
	}

	view, err := fs.ReadFile(static.Checkout, "checkout/oairoute/views/checkout.html")
	if err != nil {
		t.Fatalf("read oairoute checkout template: %v", err)
	}
	if !strings.Contains(string(view), "{{ .trade_id }}") {
		t.Fatal("oairoute checkout template must only depend on trade_id server injection")
	}

	tmpl := template.New("default")
	if !registerTemplatesFromFS(tmpl, static.Checkout, "checkout/oairoute", "oairoute") {
		t.Fatal("oairoute checkout template was not registered")
	}
	if tmpl.Lookup("oairoute/checkout.html") == nil {
		t.Fatal("oairoute checkout template was not registered under expected name")
	}
}

// 品牌与手续费提示是本主题的核心差异，避免后续同步上游时被覆盖回去。
func TestOAIRouteCheckoutBranding(t *testing.T) {
	view, err := fs.ReadFile(static.Checkout, "checkout/oairoute/views/checkout.html")
	if err != nil {
		t.Fatalf("read oairoute checkout template: %v", err)
	}
	html := string(view)

	for _, banned := range []string{"BEpusdt", "LangGe", "Powered by BEpusdt"} {
		if strings.Contains(html, banned) {
			t.Fatalf("oairoute checkout template still contains %q", banned)
		}
	}

	for _, required := range []string{
		"OAIRoute 收银台",
		"https://oairoute.com",
		"https://github.com/OAI-Route",
		"/checkout/oairoute/assets/img/logo.svg",
		`data-i18n="fee.title"`,
		`data-i18n="fee.body"`,
		`data-i18n="footer.copyright"`,
		`data-i18n="footer.dev"`,
	} {
		if !strings.Contains(html, required) {
			t.Fatalf("oairoute checkout template is missing %q", required)
		}
	}

	// 两个步骤都要出现手续费提示：选择支付方式页与转账页。
	if got := strings.Count(html, `role="note"`); got != 2 {
		t.Fatalf("expected 2 fee alerts, got %d", got)
	}

	script, err := fs.ReadFile(static.Checkout, "checkout/oairoute/assets/js/checkout.js")
	if err != nil {
		t.Fatalf("read oairoute checkout script: %v", err)
	}
	js := string(script)

	if strings.Contains(js, "BEpusdt") {
		t.Fatal("oairoute checkout script still contains BEpusdt branding")
	}

	// 8 种语言都要有手续费提示文案，缺一个就会回落到中文。
	for _, key := range []string{"'fee.title':", "'fee.body':", "'footer.copyright':"} {
		if got := strings.Count(js, key); got != 8 {
			t.Fatalf("expected %s in 8 locales, got %d", key, got)
		}
	}
}

