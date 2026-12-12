// 目标页只保留日程和统计，验证旧入口不会再带回四套编辑器。
package http

import (
	"os"
	"strings"
	"testing"
)

// TestDailyPlannerTemplate 检查快捷操作、统计范围和草稿确认表单。
func TestDailyPlannerTemplate(t *testing.T) {
	raw, err := os.ReadFile("../../templates/goal.template")
	if err != nil {
		t.Fatal(err)
	}
	page := string(raw)
	for _, marker := range []string{`data-page="goal-manage"`, `id="quickAdd"`, `id="inboxAdd"`, `id="planStats"`, `id="planWeek"`, `id="draftForm"`, `id="planAI"`, `/css/planner.css`} {
		if !strings.Contains(page, marker) {
			t.Fatalf("目标页缺少 %q", marker)
		}
	}
	_, stats, ok := strings.Cut(page, `id="planStats"`)
	if !ok || strings.Count(stats, "data-range=") != 4 || strings.Count(page, "data-range=") != 4 || strings.Contains(page, "<goal-app") {
		t.Fatal("周期只应在统计中出现")
	}
}
