package goal

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

// TestMatchGoalItems 验证中文、历史周期和任务链接的定位参数。
func TestMatchGoalItems(t *testing.T) {
	goals := []Goal{{Level: LevelDaily, Period: "2025-01-01", Overview: "读书计划", Tasks: []Task{{ID: "task&1", Title: "阅读 Go", Description: "总结笔记", Status: "completed"}}}, {Level: LevelWeekly, Period: "2026-W49", Overview: "读书与写作"}}
	items := matchGoalItems(goals, "读书")
	if len(items) != 2 || items[0].Period != "2026-W49" {
		t.Fatalf("unexpected results: %#v", items)
	}
	items = matchGoalItems(goals, " go ")
	if len(items) != 1 || items[0].Kind != "task" || items[0].Status != "completed" {
		t.Fatalf("unexpected task results: %#v", items)
	}
	u, err := url.Parse(items[0].URL)
	if err != nil || u.Query().Get("task") != "task&1" || u.Query().Get("period") != "2025-01-01" {
		t.Fatalf("invalid target: %#v", items[0])
	}
	if len(matchGoalItems(goals, "笔记")) != 1 || len(matchGoalItems(goals, "")) != 0 || len(matchGoalItems(goals, "不存在")) != 0 {
		t.Fatal("description or empty matching failed")
	}
}

// TestSearchGoalsRejectsAnonymous 验证缺少会话不会落入默认账户查询。
func TestSearchGoalsRejectsAnonymous(t *testing.T) {
	for _, method := range []string{http.MethodGet, http.MethodPost} {
		recorder := httptest.NewRecorder()
		HandleSearchGoals(recorder, httptest.NewRequest(method, "/api/goals/search?q=test", nil))
		want := http.StatusUnauthorized
		if method == http.MethodPost {
			want = http.StatusMethodNotAllowed
		}
		if recorder.Code != want {
			t.Fatalf("%s status=%d want=%d", method, recorder.Code, want)
		}
	}
}
