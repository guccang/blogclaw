package http

import (
	"os"
	"strings"
	"testing"
)

func TestAskTemplateUsesUnifiedVisualLanguage(t *testing.T) {
	content, err := os.ReadFile("../../templates/ask.template")
	if err != nil {
		t.Fatal(err)
	}
	template := string(content)
	for _, marker := range []string{
		`data-page="ask"`,
		`id="askChat"`,
		`data-viewer="{{.USER_ACCOUNT}}"`,
		`/js/ai_chat.js`,
		`/css/ai_chat.css`,
		`/js/ask.js`,
	} {
		if !strings.Contains(template, marker) {
			t.Fatalf("ask template missing %q", marker)
		}
	}
}

func TestAskStylesAreThemeScoped(t *testing.T) {
	content, err := os.ReadFile("../../statics/css/ai_chat.css")
	if err != nil {
		t.Fatal(err)
	}
	styles := string(content)
	for _, marker := range []string{
		`#askPage`,
		`.ai-input`,
		`var(--ui-surface)`,
		`var(--ui-text)`,
		`.ai-reader`,
	} {
		if !strings.Contains(styles, marker) {
			t.Fatalf("ask styles missing %q", marker)
		}
	}
}
