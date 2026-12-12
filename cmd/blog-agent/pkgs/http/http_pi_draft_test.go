// 排期草稿解析的边界检查。
package http

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestParseDayDrafts 验证生成结果可修改，非法时间不会静默变成计划工时。
func TestParseDayDrafts(t *testing.T) {
	raw := `{"tasks":[{"title":" 阅读 ","start":"08:00","end":"08:45"},{"title":"阅读","start":"08:00","end":"08:45"},{"title":"散步","start":"20:00","end":"18:00"},{"title":"写作","start":"21:00","end":"22:00"},{"title":" "}]}`
	drafts, err := parseDayDrafts("```json\n"+raw+"\n```", "2026-12-12")
	if err != nil || len(drafts) != 3 || drafts[0].Title != "阅读" || drafts[1].Start != "" || drafts[1].End != "" || drafts[2].End != "22:00" {
		t.Fatalf("解析结果不正确：%+v %v", drafts, err)
	}
	for _, bad := range []string{"空白回复", "{}", "null", `{"tasks":null}`} {
		if _, err := parseDayDrafts(bad, "2026-12-12"); err == nil {
			t.Fatalf("错误地接受了 %q", bad)
		}
	}
}

// TestPIDraftMethods 验证浏览操作不能触发付费模型请求。
func TestPIDraftMethods(t *testing.T) {
	for _, path := range []string{"/api/pi/plan", "/api/pi/write"} {
		w := httptest.NewRecorder()
		HandlePIDraft(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != http.StatusMethodNotAllowed {
			t.Fatal(path, w.Code)
		}
	}
}
