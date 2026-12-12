package http

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func readThemeFile(t *testing.T, elements ...string) string {
	t.Helper()
	pathElements := append([]string{"..", "..", "statics", "css"}, elements...)
	content, err := os.ReadFile(filepath.Join(pathElements...))
	if err != nil {
		t.Fatalf("读取主题样式 %s 失败: %v", filepath.Join(elements...), err)
	}
	return string(content)
}

func readThemeStyles(t *testing.T) string {
	t.Helper()
	files := []string{"base.css", "classic.css", "terminal.css", "watercolor.css", "atlas-celadon.css", "atlas-dunhuang.css"}
	var styles strings.Builder
	for _, name := range files {
		styles.WriteString(readThemeFile(t, "themes", name))
		styles.WriteByte('\n')
	}
	return styles.String()
}

func readThemeScript(t *testing.T) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join("..", "..", "statics", "js", "theme.js"))
	if err != nil {
		t.Fatalf("读取主题脚本失败: %v", err)
	}
	return string(content)
}

func TestThemeManifestLoadsIsolatedImplementations(t *testing.T) {
	manifest := readThemeFile(t, "theme.css")
	for _, expected := range []string{
		`/css/themes/base.css?v=1`,
		`/css/themes/classic.css?v=1`,
		`/css/themes/terminal.css?v=1`,
		`/css/themes/watercolor.css?v=1`,
		`/css/themes/atlas-celadon.css?v=3`,
		`/css/themes/atlas-dunhuang.css?v=2`,
	} {
		if !strings.Contains(manifest, expected) {
			t.Errorf("主题清单缺少 %q", expected)
		}
	}
	for _, forbidden := range []string{"data-theme=", "atlas-swiss", "atlas-chrome"} {
		if strings.Contains(manifest, forbidden) {
			t.Errorf("主题清单不应包含具体实现 %q", forbidden)
		}
	}
}

func TestThemeImplementationsStayIsolated(t *testing.T) {
	base := readThemeFile(t, "themes", "base.css")
	main := readThemeFile(t, "main.css")
	for _, forbidden := range []string{
		`data-theme="classic"`, `data-theme="terminal"`, `data-theme="watercolor"`, `atlas-celadon`, `atlas-dunhuang`,
	} {
		if strings.Contains(base, forbidden) {
			t.Errorf("共享主题基座混入具体主题 %q", forbidden)
		}
	}
	for _, forbidden := range []string{"celadon", "dunhuang"} {
		if strings.Contains(strings.ToLower(main), forbidden) {
			t.Errorf("main.css 混入主题实现 %q", forbidden)
		}
	}

	cases := []struct {
		file      string
		required  string
		forbidden []string
	}{
		{file: "classic.css", required: `data-theme="classic"`, forbidden: []string{"terminal", "watercolor", "atlas-celadon", "atlas-dunhuang"}},
		{file: "terminal.css", required: `data-theme="terminal"`, forbidden: []string{"watercolor", "atlas-celadon", "atlas-dunhuang"}},
		{file: "watercolor.css", required: `data-theme="watercolor"`, forbidden: []string{"terminal", "atlas-celadon", "atlas-dunhuang"}},
		{file: "atlas-celadon.css", required: `data-theme="atlas-celadon"`, forbidden: []string{"atlas-dunhuang", "main-dunhuang", "data-dunhuang"}},
		{file: "atlas-dunhuang.css", required: `data-theme="atlas-dunhuang"`, forbidden: []string{"atlas-celadon", "main-celadon", "data-celadon"}},
	}
	for _, c := range cases {
		styles := readThemeFile(t, "themes", c.file)
		if !strings.Contains(styles, c.required) {
			t.Errorf("%s 缺少自己的主题选择器 %q", c.file, c.required)
		}
		for _, forbidden := range c.forbidden {
			if strings.Contains(styles, forbidden) {
				t.Errorf("%s 混入其他主题实现 %q", c.file, forbidden)
			}
		}
	}
}

func TestAtlasThemeBackgroundLayerVisible(t *testing.T) {
	base := readThemeFile(t, "themes", "base.css")
	if !strings.Contains(base, `html[data-theme^="atlas-"] body { background: transparent; }`) {
		t.Error("atlas 主题 body 背景应为透明，否则纹理层会被不透明背景覆盖")
	}
}

func TestAtlasThemeDynamics(t *testing.T) {
	styles := readThemeStyles(t)
	for _, expected := range []string{
		`html[data-theme="atlas-celadon"][data-page="main"] :where(.quick-item, .recent-card):hover`,
		`html[data-theme="atlas-dunhuang"][data-page="main"] :where(.quick-item, .recent-card):hover`,
	} {
		if !strings.Contains(styles, expected) {
			t.Errorf("atlas 主题动态效果缺少 %q", expected)
		}
	}
	for _, forbidden := range []string{
		`html[data-theme="atlas-celadon"] body::before`,
		"@keyframes atlas-celadon-rain", "animation: atlas-celadon-rain",
		"atlas-swiss", "atlas-chrome",
	} {
		if strings.Contains(styles, forbidden) {
			t.Errorf("活动主题样式不应包含 %q", forbidden)
		}
	}
}

func TestAtlasThemePalettes(t *testing.T) {
	styles := strings.ToLower(readThemeStyles(t))
	script := readThemeScript(t)
	cases := []struct {
		key    string
		colors []string
	}{
		{key: "atlas-celadon", colors: []string{"#e7efea", "#b8d2c7", "#7fa99a", "#3f6f66", "#283c39"}},
		{key: "atlas-dunhuang", colors: []string{"#2b2533", "#66506b", "#b56a4c", "#d9a441", "#e7d2a1"}},
	}
	for _, c := range cases {
		if !strings.Contains(styles, `data-theme="`+c.key+`"`) {
			t.Errorf("主题样式缺少主题块 %q", c.key)
		}
		for _, color := range c.colors {
			if !strings.Contains(styles, color) {
				t.Errorf("主题 %s 缺少色值 %s", c.key, color)
			}
		}
		if !strings.Contains(script, `'`+c.key+`':`) {
			t.Errorf("theme.js 未注册主题 %q", c.key)
		}
	}
	for _, removed := range []string{"atlas-swiss", "atlas-chrome", "瑞士网格", "液态铬"} {
		if strings.Contains(script, removed) {
			t.Errorf("theme.js 仍注册已移除主题 %q", removed)
		}
	}
}

func TestAtlasThemeBaseDerivesTokens(t *testing.T) {
	styles := readThemeFile(t, "themes", "base.css")
	for _, expected := range []string{
		`:root[data-theme^="atlas-"]`,
		`--ui-canvas: var(--c1)`,
		`--ui-text: var(--ink, var(--c5))`,
		`--ui-coral: var(--accent, var(--c4))`,
		`var(--ui-card-shadow, 4px 4px 0 var(--ui-shadow-soft))`,
	} {
		if !strings.Contains(styles, expected) {
			t.Errorf("图鉴基座缺少 %q", expected)
		}
	}
}
