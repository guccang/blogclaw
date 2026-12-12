package http

import (
	"bytes"
	"html/template"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

func parseMainTemplateForTest(t *testing.T) *template.Template {
	t.Helper()
	templateDir := filepath.Join("..", "..", "templates")
	tmpl, err := template.ParseFiles(
		filepath.Join(templateDir, "main.template"),
		filepath.Join(templateDir, "main_celadon.template"),
		filepath.Join(templateDir, "main_dunhuang.template"),
	)
	if err != nil {
		t.Fatalf("parse main templates: %v", err)
	}
	return tmpl
}

func readMainThemeTemplateForTest(t *testing.T, name string) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join("..", "..", "templates", name))
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	return string(content)
}

func TestMainTemplateKeepsOnlyPrimaryJobs(t *testing.T) {
	tmpl := parseMainTemplateForTest(t)
	var output bytes.Buffer
	err := tmpl.Execute(&output, MainPageData{
		USER_ACCOUNT: "ztt",
		USER_AVATAR:  "Z",
		RECENT_LINKS: []LinkData{{
			URL: "/get?blogname=SQLite", DESC: "SQLite", ACCESS_TIME: "15:20",
			PREVIEW: "迁移过程与关键决定", IMAGE_URL: "/media/1234567890abcdef1234567890abcdef",
		}},
	})
	if err != nil {
		t.Fatalf("execute main.template: %v", err)
	}
	page := output.String()
	for _, expected := range []string{
		`id="workspaceQueryForm"`, `action="/search"`, `id="askPIButton"`, `id="workbenchSuggestions"`,
		`href="/link"`, `href="/products"`, "产品库", `href="/public?account=ztt"`, `href="/editor"`,
		`data-page="main"`, `data-main-nav`, `class="query-hero site-page-hero workbench-hero"`,
		`id="replayOrbit"`, `class="orbit-trace"`, `class="workbench-columns"`, `aria-labelledby="continueTitle"`,
		`class="recent-card has-media"`, `loading="lazy"`, "迁移过程与关键决定",
		`class="workbench-quote"`, `id="dailyQuote"`, "今日格言",
		`id="celadonStage"`, `id="celadonCanvas"`, `data-celadon-mode="ambient"`,
		`/js/celadon_rain_lab.js?v=11`, `/css/theme.css?v=12`, `/css/main.css?v=workbench-3`,
		`id="mainCeladonControls"`, `data-celadon-wind-direction`,
		`data-celadon-setting="wind"`, `data-celadon-setting="rain"`,
		`data-celadon-setting="lightPosition"`, `data-celadon-setting="lightVertical"`,
		`data-celadon-setting="lightAngle"`, `data-celadon-setting="lightRange"`,
		`data-celadon-light-source="point"`, `data-celadon-light-source="spot"`,
		`data-celadon-light-source="directional"`, `data-celadon-light-source="area"`,
		`data-celadon-toggle="breathingEnabled"`, `data-celadon-toggle="tyndallEnabled"`,
		`data-celadon-toggle="beamEnabled"`, `data-celadon-setting="beamCount"`,
		`data-celadon-action="impact"`, `data-celadon-action="pause"`, `data-celadon-action="reset"`,
		`main-celadon-controls__compact-label`, `main-celadon-controls__full-label`,
		`id="dunhuangStage"`, `id="dunhuangCanvas"`, `data-dunhuang-mode="ambient"`,
		`/js/dunhuang_motion_lab.js?v=4`, `id="mainDunhuangControls"`,
		`data-dunhuang-wind-direction`, `data-dunhuang-setting="ribbonAmplitude"`,
		`data-dunhuang-setting="lightX"`, `data-dunhuang-setting="lightAngle"`,
		`data-dunhuang-light-source="point"`, `data-dunhuang-light-source="spot"`,
		`data-dunhuang-light-source="directional"`, `data-dunhuang-light-source="area"`,
		`data-dunhuang-toggle="breathingEnabled"`,
		`data-dunhuang-toggle="tyndallEnabled"`, `data-dunhuang-action="gust"`,
		`main-dunhuang-controls__compact-label`, `main-dunhuang-controls__full-label`,
	} {
		if !strings.Contains(page, expected) {
			t.Fatalf("main page missing %q", expected)
		}
	}
	for _, removed := range []string{
		`class="sidebar"`, `id="blogContainer"`, "博客数量:", "search-command-select",
		"data-natural-motion", "natural_motion.js", "natural_motion.css", "main-theme-symbol--celadon",
		`class="quick-grid"`, `data-search>`, `class="daily-quote"`,
	} {
		if strings.Contains(page, removed) {
			t.Fatalf("main page still contains removed module %q", removed)
		}
	}
	if strings.Count(page, `href="/editor"`) != 1 || strings.Count(page, `type="search"`) != 1 {
		t.Fatal("首页应只有一个写博客入口和一个搜索字段")
	}
	queryIndex := strings.Index(page, `id="workspaceQueryForm"`)
	todayIndex := strings.Index(page, `data-today-tasks`)
	continueIndex := strings.Index(page, `id="continueTitle"`)
	if queryIndex < 0 || todayIndex < 0 || continueIndex < 0 || !(queryIndex < todayIndex && todayIndex < continueIndex) {
		t.Fatal("首页应按搜索、今日任务、最近博客排列")
	}
}

func TestBuildMainBlogPreviewUsesLocalImageAndReadableLines(t *testing.T) {
	content := "# SQLite\n\n![架构](/media/1234567890abcdef1234567890abcdef)\n\n第一行介绍。\n- 第二行重点\n[第三行链接](/get?blogname=other)"
	preview, imageURL := buildMainBlogPreview("SQLite", content)
	if imageURL != "/media/1234567890abcdef1234567890abcdef" {
		t.Fatalf("image URL = %q", imageURL)
	}
	if preview != "第一行介绍。 第二行重点 第三行链接" {
		t.Fatalf("preview = %q", preview)
	}
}

func TestBuildMainBlogPreviewIgnoresExternalImageAndTruncatesRunes(t *testing.T) {
	content := "![外链](https://example.com/a.png)\n" + strings.Repeat("中文", 80)
	preview, imageURL := buildMainBlogPreview("长文", content)
	if imageURL != "" {
		t.Fatalf("external image should be ignored, got %q", imageURL)
	}
	if len([]rune(preview)) != 141 || !strings.HasSuffix(preview, "…") {
		t.Fatalf("preview should contain 140 runes and ellipsis, got %d: %q", len([]rune(preview)), preview)
	}
}

func TestMainStylesUseResponsiveColumnsAndReducedMotion(t *testing.T) {
	content, err := os.ReadFile(filepath.Join("..", "..", "statics", "css", "main.css"))
	if err != nil {
		t.Fatalf("read main.css: %v", err)
	}
	styles := string(content)
	for _, expected := range []string{
		"--wb-paper:#f5f4ef", "--wb-ink:#16253a", "--wb-gold:#e2b778",
		"grid-template-columns:minmax(0,1fr) minmax(0,1.03fr)",
		".workbench-columns { grid-template-columns:minmax(0,1fr);",
		"@media (prefers-reduced-motion:reduce)",
		".workbench-replay { display:none; }",
	} {
		if !strings.Contains(styles, expected) {
			t.Fatalf("main.css missing %q", expected)
		}
	}

	language, err := os.ReadFile(filepath.Join("..", "..", "statics", "css", "visual_language.css"))
	if err != nil {
		t.Fatalf("read visual_language.css: %v", err)
	}
	if !strings.Contains(string(language), ".site-page-hero__exhibit") {
		t.Fatal("visual_language.css missing \".site-page-hero__exhibit\"")
	}
}

func TestMainThemeTemplatesStayIsolated(t *testing.T) {
	mainPage := readMainThemeTemplateForTest(t, "main.template")
	for _, expected := range []string{
		`{{template "main_celadon_stage" .}}`, `{{template "main_celadon_controls" .}}`,
		`{{template "main_dunhuang_stage" .}}`, `{{template "main_dunhuang_controls" .}}`,
	} {
		if !strings.Contains(mainPage, expected) {
			t.Errorf("main.template 缺少主题装配点 %q", expected)
		}
	}
	for _, forbidden := range []string{"main-celadon", "main-dunhuang", "data-celadon", "data-dunhuang", "celadon_rain_lab", "dunhuang_motion_lab"} {
		if strings.Contains(mainPage, forbidden) {
			t.Errorf("main.template 混入具体主题实现 %q", forbidden)
		}
	}

	celadonPage := readMainThemeTemplateForTest(t, "main_celadon.template")
	dunhuangPage := readMainThemeTemplateForTest(t, "main_dunhuang.template")
	for _, forbidden := range []string{"dunhuang", "data-dunhuang"} {
		if strings.Contains(strings.ToLower(celadonPage), forbidden) {
			t.Errorf("青瓷雨主页模板混入敦煌实现 %q", forbidden)
		}
	}
	for _, forbidden := range []string{"celadon", "data-celadon"} {
		if strings.Contains(strings.ToLower(dunhuangPage), forbidden) {
			t.Errorf("敦煌主页模板混入青瓷实现 %q", forbidden)
		}
	}
}

func TestMainCeladonRainUsesSharedWebGL2AmbientMode(t *testing.T) {
	scriptContent, err := os.ReadFile(filepath.Join("..", "..", "statics", "js", "celadon_rain_lab.js"))
	if err != nil {
		t.Fatalf("read celadon renderer: %v", err)
	}
	script := string(scriptContent)
	for _, expected := range []string{
		`getContext('webgl2'`, `ambientMode`, `stage.dataset.celadonMode`,
		`this.ambient = ambientMode`, `bindAmbientMode`, `setAmbientTheme`,
		`guccang:themechange`, `theme === 'atlas-celadon'`, `window.cancelAnimationFrame`,
		`document.addEventListener('pointermove'`, `document.addEventListener('pointerdown'`,
		`point.inside && point.y <= self.waterline + 0.1`,
		`u_vessel_position`, `u_vessel_scale`, `this.assetReady`,
		`celadonSettingsPreset`, `celadonNumericSchema`, `celadonBooleanSettings`,
		`wind: { min: 0, max: 2, step: 0.05, initial: 1`,
		`mediumDensity: { min: 0.15, max: 1.25`,
		`celadonStorageKey`, `guccang-celadon-rain-settings`, `legacyAmbientStorageKey`,
		`restoreCeladonPreferences`, `saveCeladonPreferences`, `clearCeladonPreferences`,
		`labNumericBindings`, `applyCeladonSchema`, `window.localStorage.setItem`,
		`bindAmbientControls`, `syncAmbientControls`, `setAmbientWindDirection`,
		`setAmbientPaused`, `resetAmbientSettings`, `window.localStorage.removeItem`,
		`setAmbientReady(true)`, `setAmbientReady(false)`, `ambientPaused`,
		`syncAmbientInspectorLayout`, `ambientControls.addEventListener('toggle'`,
		`sceneAspectRatio`, `captureAmbientSceneGeometry`, `syncAmbientSceneGeometry`,
		`--celadon-scene-height`,
		`ambientHero.dataset.celadonInspector`, `self.resize()`,
		`ambientControls.contains(event.target)`,
		`far_rain`, `middle_rain`, `near_rain`, `stepSimulation`, `refraction_shift`,
	} {
		if !strings.Contains(script, expected) {
			t.Errorf("celadon ambient renderer missing %q", expected)
		}
	}
	for _, forbidden := range []string{`getContext('2d')`, "Canvas2DRenderer", "fallback"} {
		if strings.Contains(script, forbidden) {
			t.Errorf("celadon ambient renderer must hard-stop instead of using %q", forbidden)
		}
	}

	page := readMainThemeTemplateForTest(t, "main_celadon.template")
	settings := regexp.MustCompile(`data-celadon-setting="([^"]+)"`).FindAllStringSubmatch(page, -1)
	if len(settings) != 15 {
		t.Errorf("main celadon controls should expose 15 numeric settings, got %d", len(settings))
	}
	for _, setting := range settings {
		if !strings.Contains(page, `data-celadon-output="`+setting[1]+`"`) {
			t.Errorf("main celadon setting %q is missing its output", setting[1])
		}
	}
	celadonStart := strings.Index(page, `id="mainCeladonControls"`)
	if celadonStart < 0 {
		t.Fatal("main celadon controls missing")
	}
	celadonPage := page[celadonStart:]
	if directions := len(regexp.MustCompile(`<option value="(?:north|northeast|east|southeast|south|southwest|west|northwest)"`).FindAllString(celadonPage, -1)); directions != 8 {
		t.Errorf("main celadon wind selector should expose 8 directions, got %d", directions)
	}
	if sources := len(regexp.MustCompile(`data-celadon-light-source="(?:point|spot|directional|area)"`).FindAllString(page, -1)); sources != 4 {
		t.Errorf("main celadon source picker should expose 4 light sources, got %d", sources)
	}
	if toggles := len(regexp.MustCompile(`data-celadon-toggle="(?:beamEnabled|breathingEnabled|tyndallEnabled)"`).FindAllString(page, -1)); toggles != 3 {
		t.Errorf("main celadon controls should expose 3 effect toggles, got %d", toggles)
	}

	labContent, err := os.ReadFile(filepath.Join("..", "..", "templates", "natural_motion_lab.template"))
	if err != nil {
		t.Fatalf("read natural motion lab template: %v", err)
	}
	inputPattern := regexp.MustCompile(`<input[^>]*data-celadon-setting="([^"]+)"[^>]*min="([^"]+)"[^>]*max="([^"]+)"[^>]*value="([^"]+)"[^>]*step="([^"]+)"`)
	parseInputs := func(content string) map[string]string {
		result := make(map[string]string)
		for _, match := range inputPattern.FindAllStringSubmatch(content, -1) {
			result[match[1]] = strings.Join(match[2:], "|")
		}
		return result
	}
	mainInputs := parseInputs(page)
	labInputs := parseInputs(string(labContent))
	if len(mainInputs) != 15 || len(labInputs) != 15 {
		t.Fatalf("main and lab should each define 15 numeric inputs, got main=%d lab=%d", len(mainInputs), len(labInputs))
	}
	for key, mainDefinition := range mainInputs {
		if labDefinition := labInputs[key]; labDefinition != mainDefinition {
			t.Errorf("celadon setting %q differs: main=%q lab=%q", key, mainDefinition, labDefinition)
		}
	}
	for _, forbidden := range []string{`id="windControl"`, `id="rainControl"`, `id="lightInstrument"`, `id="pauseButton"`} {
		if strings.Contains(page, forbidden) {
			t.Errorf("main page must not expose lab control %q", forbidden)
		}
	}

	stylesContent, err := os.ReadFile(filepath.Join("..", "..", "statics", "css", "themes", "atlas-celadon.css"))
	if err != nil {
		t.Fatalf("read main styles: %v", err)
	}
	styles := string(stylesContent)
	for _, expected := range []string{
		`html[data-theme="atlas-celadon"] .query-hero::after`,
		`linear-gradient(90deg`, `pointer-events: none`,
		`.query-hero[data-celadon-ready="true"] > .site-page-hero__exhibit`,
		`visibility: hidden`, `.main-celadon-controls`,
		`[data-celadon-inspector="open"]`, `--celadon-scene-height`,
		`grid-template-columns: repeat(4, minmax(0, 1fr))`,
		`grid-template-columns: repeat(2, minmax(0, 1fr))`,
		`grid-column: 1 / -1`, `grid-row: 2`,
		`max-height: min(42vh, 260px)`, `height: 220px`,
		`.main-celadon-controls:not([open])`, `width: 128px`,
		`.main-celadon-controls__compact-label`, `.main-celadon-source-picker`,
		`@media (prefers-reduced-motion: reduce)`,
	} {
		if !strings.Contains(styles, expected) {
			t.Errorf("main celadon presentation missing %q", expected)
		}
	}
	if regexp.MustCompile(`(?s)\.main-celadon-controls\s*\{\s*position:\s*fixed`).MatchString(styles) {
		t.Error("main celadon controls must not use the viewport-covering fixed drawer")
	}
	openHeroRule := regexp.MustCompile(`(?s)html\[data-theme="atlas-celadon"\] \.query-hero\[data-celadon-ready="true"\]\[data-celadon-inspector="open"\] \{([^}]*)\}`).FindStringSubmatch(styles)
	if len(openHeroRule) != 2 {
		t.Fatal("main celadon open inspector layout rule missing")
	}
	if strings.Contains(openHeroRule[1], "min-height: 520px") || strings.Contains(openHeroRule[1], "grid-template-columns: minmax(0, 1fr) 292px") {
		t.Error("main celadon inspector must preserve the closed main scene aspect instead of creating a tall side preview")
	}
	openStageRule := regexp.MustCompile(`(?s)html\[data-theme="atlas-celadon"\] \.query-hero\[data-celadon-ready="true"\]\[data-celadon-inspector="open"\] > \.main-celadon-stage,\s*html\[data-theme="atlas-celadon"\] \.query-hero\[data-celadon-ready="true"\]\[data-celadon-inspector="open"\]::after \{([^}]*)\}`).FindStringSubmatch(styles)
	if len(openStageRule) != 2 {
		t.Fatal("main celadon open scene sizing rule missing")
	}
	if strings.Contains(openStageRule[1], "right: 312px") || strings.Contains(openStageRule[1], "height: 280px") {
		t.Error("main celadon inspector must not shift or stretch the WebGL scene")
	}
	for _, forbidden := range []string{"ambientSettingsPreset", "ambientNumericLimits", "restoreAmbientPreferences", "saveAmbientPreferences"} {
		if strings.Contains(script, forbidden) {
			t.Errorf("celadon renderer still contains divergent ambient configuration %q", forbidden)
		}
	}
}

func TestMainDunhuangUsesSharedWebGL2AmbientMode(t *testing.T) {
	scriptContent, err := os.ReadFile(filepath.Join("..", "..", "statics", "js", "dunhuang_motion_lab.js"))
	if err != nil {
		t.Fatalf("read dunhuang renderer: %v", err)
	}
	script := string(scriptContent)
	for _, expected := range []string{
		`getContext('webgl2'`, `ambientMode`, `stage.dataset.dunhuangMode`,
		`this.ambient = ambientMode`, `bindAmbientMode`, `setAmbientTheme`,
		`guccang:themechange`, `theme === 'atlas-dunhuang'`, `window.cancelAnimationFrame`,
		`dunhuangSettingsPreset`, `dunhuangNumericSchema`, `dunhuangBooleanSettings`,
		`windStrength: { min: 0, max: 2, step: 0.05, initial: 0.9`,
		`beamSpread: { min: 0.08, max: 0.65`, `lightAngle: { min: -60, max: 60`,
		`lightSources`, `this.lightSourceKey = 'spot'`, `u_light_type`, `u_light_angle`,
		`direct_light_field`, `path_to_light`, `setLightSource`,
		`guccang-dunhuang-motion-settings`, `restoreDunhuangPreferences`,
		`saveDunhuangPreferences`, `clearDunhuangPreferences`, `labNumericBindings`,
		`bindAmbientControls`, `syncAmbientControls`, `setAmbientWindDirection`,
		`setAmbientPaused`, `resetAmbientSettings`, `syncAmbientInspectorLayout`,
		`sceneAspectRatio`, `captureAmbientSceneGeometry`, `syncAmbientSceneGeometry`,
		`--dunhuang-scene-height`,
		`ambientHero.dataset.dunhuangInspector`, `setAmbientReady(true)`, `setAmbientReady(false)`,
		`ambientControls.contains(event.target)`, `this.assetReady`,
		`dust_layer`, `far_dust`, `middle_dust`, `near_dust`, `ribbon_region`,
	} {
		if !strings.Contains(script, expected) {
			t.Errorf("dunhuang ambient renderer missing %q", expected)
		}
	}
	for _, forbidden := range []string{`getContext('2d')`, "Canvas2DRenderer", "fallback", `vec2 target_value = vec2(0.56, 0.12)`} {
		if strings.Contains(script, forbidden) {
			t.Errorf("dunhuang ambient renderer must hard-stop instead of using %q", forbidden)
		}
	}

	mainPage := readMainThemeTemplateForTest(t, "main_dunhuang.template")
	labContent, err := os.ReadFile(filepath.Join("..", "..", "templates", "dunhuang_motion_lab.template"))
	if err != nil {
		t.Fatalf("read dunhuang lab template: %v", err)
	}
	labPage := string(labContent)
	inputPattern := regexp.MustCompile(`<input[^>]*data-dunhuang-setting="([^"]+)"[^>]*min="([^"]+)"[^>]*max="([^"]+)"[^>]*value="([^"]+)"[^>]*step="([^"]+)"`)
	parseInputs := func(content string) map[string]string {
		result := make(map[string]string)
		for _, match := range inputPattern.FindAllStringSubmatch(content, -1) {
			result[match[1]] = strings.Join(match[2:], "|")
		}
		return result
	}
	mainInputs := parseInputs(mainPage)
	labInputs := parseInputs(labPage)
	if len(mainInputs) != 13 || len(labInputs) != 13 {
		t.Fatalf("main and dunhuang lab should each define 13 numeric inputs, got main=%d lab=%d", len(mainInputs), len(labInputs))
	}
	for key, mainDefinition := range mainInputs {
		if labDefinition := labInputs[key]; labDefinition != mainDefinition {
			t.Errorf("dunhuang setting %q differs: main=%q lab=%q", key, mainDefinition, labDefinition)
		}
		if !strings.Contains(mainPage, `data-dunhuang-output="`+key+`"`) {
			t.Errorf("main dunhuang setting %q is missing its output", key)
		}
	}
	dunhuangStart := strings.Index(mainPage, `id="mainDunhuangControls"`)
	if dunhuangStart < 0 {
		t.Fatal("main dunhuang controls missing")
	}
	dunhuangPage := mainPage[dunhuangStart:]
	if directions := len(regexp.MustCompile(`<option value="(?:north|northeast|east|southeast|south|southwest|west|northwest)"`).FindAllString(dunhuangPage, -1)); directions != 8 {
		t.Errorf("main dunhuang wind selector should expose 8 directions, got %d", directions)
	}
	if sources := len(regexp.MustCompile(`data-dunhuang-light-source="(?:point|spot|directional|area)"`).FindAllString(dunhuangPage, -1)); sources != 4 {
		t.Errorf("main dunhuang light selector should expose 4 source types, got %d", sources)
	}
	if toggles := len(regexp.MustCompile(`data-dunhuang-toggle="(?:breathingEnabled|tyndallEnabled)"`).FindAllString(mainPage, -1)); toggles != 2 {
		t.Errorf("main dunhuang controls should expose 2 effect toggles, got %d", toggles)
	}

	stylesContent, err := os.ReadFile(filepath.Join("..", "..", "statics", "css", "themes", "atlas-dunhuang.css"))
	if err != nil {
		t.Fatalf("read main styles: %v", err)
	}
	styles := string(stylesContent)
	for _, expected := range []string{
		`html[data-theme="atlas-dunhuang"] .query-hero[data-dunhuang-ready="true"]::after`,
		`.query-hero[data-dunhuang-ready="true"] > .site-page-hero__exhibit`,
		`[data-dunhuang-inspector="open"]`,
		`grid-template-rows: calc(var(--dunhuang-scene-height, 320px) + 24px) auto`,
		`height: var(--dunhuang-scene-height, 320px)`,
		`grid-template-columns: repeat(4, minmax(0, 1fr))`,
		`grid-template-columns: repeat(2, minmax(0, 1fr))`,
		`grid-column: 1 / -1`, `grid-row: 2`,
		`.main-dunhuang-controls:not([open])`, `width: 128px`,
		`.main-dunhuang-source-picker`,
		`.main-dunhuang-controls__compact-label`, `@media (prefers-reduced-motion: reduce)`,
	} {
		if !strings.Contains(styles, expected) {
			t.Errorf("main dunhuang presentation missing %q", expected)
		}
	}
	if regexp.MustCompile(`(?s)\.main-dunhuang-controls\s*\{\s*position:\s*fixed`).MatchString(styles) {
		t.Error("main dunhuang controls must not use the viewport-covering fixed drawer")
	}
	openHeroRule := regexp.MustCompile(`(?s)html\[data-theme="atlas-dunhuang"\] \.query-hero\[data-dunhuang-ready="true"\]\[data-dunhuang-inspector="open"\] \{([^}]*)\}`).FindStringSubmatch(styles)
	if len(openHeroRule) != 2 {
		t.Fatal("main dunhuang open inspector layout rule missing")
	}
	if strings.Contains(openHeroRule[1], "min-height: 520px") || strings.Contains(openHeroRule[1], "grid-template-columns: minmax(0, 1fr) 292px") {
		t.Error("main dunhuang inspector must preserve the closed main scene aspect instead of creating a tall side preview")
	}
	openStageRule := regexp.MustCompile(`(?s)html\[data-theme="atlas-dunhuang"\] \.query-hero\[data-dunhuang-ready="true"\]\[data-dunhuang-inspector="open"\] > \.main-dunhuang-stage,\s*html\[data-theme="atlas-dunhuang"\] \.query-hero\[data-dunhuang-ready="true"\]\[data-dunhuang-inspector="open"\]::after \{([^}]*)\}`).FindStringSubmatch(styles)
	if len(openStageRule) != 2 {
		t.Fatal("main dunhuang open scene sizing rule missing")
	}
	if strings.Contains(openStageRule[1], "right: 312px") || strings.Contains(openStageRule[1], "height: 280px") {
		t.Error("main dunhuang inspector must not shift or stretch the WebGL scene")
	}
}

func TestQueryTemplatesKeepResultsOnSecondaryPages(t *testing.T) {
	for _, name := range []string{"search_results.template", "ask.template"} {
		tmpl, err := template.ParseFiles(filepath.Join("..", "..", "templates", name))
		if err != nil {
			t.Fatalf("parse %s: %v", name, err)
		}
		var output bytes.Buffer
		if err := tmpl.Execute(&output, QueryPageData{QUERY: "灵妖", USER_ACCOUNT: "ztt", USER_AVATAR: "Z"}); err != nil {
			t.Fatalf("execute %s: %v", name, err)
		}
		if !strings.Contains(output.String(), "灵妖") {
			t.Fatalf("%s did not retain query", name)
		}
	}
}

func TestLibraryTemplateContainsOnlyLibraryTools(t *testing.T) {
	tmpl, err := template.ParseFiles(filepath.Join("..", "..", "templates", "link.template"))
	if err != nil {
		t.Fatalf("parse link.template: %v", err)
	}
	var output bytes.Buffer
	if err := tmpl.Execute(&output, LinkDatas{
		BLOGS_NUMBER: 1,
		USER_AVATAR:  "Z",
		LINKS: []LinkData{{
			URL: "/get?blogname=SQLite", DESC: "SQLite", ACCESS_TIME: "15:20",
			PREVIEW: "迁移过程与关键决定", IMAGE_URL: "/media/1234567890abcdef1234567890abcdef",
		}},
	}); err != nil {
		t.Fatalf("execute link.template: %v", err)
	}
	page := output.String()
	for _, expected := range []string{
		`id="blogContainer"`, `id="blogFilterBar"`, "搜索博客或输入高级命令",
		`class="blog-card has-media"`, `class="blog-card-image"`, `loading="lazy"`,
		"迁移过程与关键决定",
	} {
		if !strings.Contains(page, expected) {
			t.Fatalf("library page missing %q", expected)
		}
	}
	for _, removed := range []string{"问我的博客", "最近查看", "今日格言", `class="sidebar"`} {
		if strings.Contains(page, removed) {
			t.Fatalf("library page still contains %q", removed)
		}
	}
}

func TestRecentTimeLabel(t *testing.T) {
	now := time.Date(2026, 7, 29, 16, 0, 0, 0, time.Local)
	tests := []struct {
		access string
		modify string
		want   string
	}{
		{access: "2026-07-29 15:20:00", want: "15:20"},
		{access: "2026-07-28 22:00:00", want: "昨天"},
		{access: "2026-03-16 17:01:07", want: "03-16"},
		{access: "", modify: "2025-12-31 09:00:00", want: "2025-12-31"},
	}
	for _, test := range tests {
		if got := recentTimeLabel(test.access, test.modify, now); got != test.want {
			t.Fatalf("recentTimeLabel(%q, %q) = %q, want %q", test.access, test.modify, got, test.want)
		}
	}
}
