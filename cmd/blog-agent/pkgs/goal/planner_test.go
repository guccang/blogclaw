// 每日安排回归测试覆盖旧数据、多账户、批量写入和统计。
package goal

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"auth"
	"module"
	"persistence"
)

// TestPlannerView 验证跨年的自然周、无时间任务、历史记录及改期后的深链接。
func TestPlannerView(t *testing.T) {
	goals := []Goal{
		{Level: LevelDaily, Period: "2026-12-31", Tasks: []Task{
			{ID: "1", TimeSlot: "morning", Status: "completed"},
			{ID: "2", Plan: &TimePlan{Date: "2027-01-01", Start: "09:10", End: "09:45"}},
			{ID: "3", Status: "cancelled"}}},
		{Level: LevelWeekly, Period: "2026-W53", Tasks: []Task{{ID: "w"}, {ID: "done", Status: "completed"}}},
		{Level: LevelMonthly, Period: "2026-12", Tasks: []Task{{ID: "m"}}},
		{Level: LevelYearly, Period: "2026", Tasks: []Task{{ID: "y", Plan: &TimePlan{Date: "2027-01-01", Start: "08:30", End: "09:10"}, Status: "completed"}}},
	}
	v := plannerView(goals, "2026-12-30", true, LevelDaily, "2026-12-31", "2")
	if v.Date != "2027-01-01" || v.Focus == nil || len(v.Inbox) != 2 || len(v.Tasks) != 2 || v.Tasks[0].ID != "y" {
		t.Fatalf("旧任务定位或排序异常：%+v", v)
	}
	if v.Days["2026-12-31"] != (DayTotals{1, 1, 0}) || v.Days["2027-01-01"] != (DayTotals{2, 1, 75}) {
		t.Fatalf("统计错误：%v", v.Days)
	}
	for _, p := range []TimePlan{{Date: "2026-02-29"}, {Start: "12:00", End: "13:00"}, {Date: v.Date, Start: "12:00"}, {Date: v.Date, Start: "21:00", End: "20:00"}, {Date: v.Date, Start: "02:00", End: "02:00"}} {
		if _, err := PlanMinutes(p); err == nil {
			t.Errorf("未拒绝错误时间：%+v", p)
		}
	}
}

// TestPlannerMutations 验证同一上午添加多项、时间冲突回滚和跨账户隔离。
func TestPlannerMutations(t *testing.T) {
	const owner = "calendar-fixture"
	const day = "2026-12-11"
	initGoalFixture(t, owner)
	token := auth.AddSession(owner)
	other := auth.AddSession("calendar-guest")
	// post 使用真实会话与 SQLite 检验账户归属。
	post := func(session string, c PlanChange, want int) {
		b, _ := json.Marshal(c)
		r := httptest.NewRequest(http.MethodPost, "/api/planner", bytes.NewReader(b))
		if session != "" {
			r.AddCookie(&http.Cookie{Name: "session", Value: session})
		}
		w := httptest.NewRecorder()
		HandlePlanner(w, r)
		if w.Code != want {
			t.Fatalf("状态码 %d，预期 %d：%s", w.Code, want, w.Body.String())
		}
	}
	c := PlanChange{Action: "add", Date: day, Drafts: []PlanDraft{{Title: "写作", Start: "09:00", End: "10:00"}, {Title: "散步", Start: "08:00", End: "09:00"}, {Title: "阅读", Start: "10:00", End: "10:30"}}}
	post("", c, 401)
	post(token, c, 200)
	post(token, PlanChange{Action: "add", Date: day, Drafts: []PlanDraft{{Title: "不能部分保存"}, {Title: "冲突", Start: "09:50", End: "10:10"}}}, 409)
	v, err := PlannerWithAccount(owner, day, true, "", "", "")
	if err != nil || len(v.Tasks) != 3 || v.Days[day].Minutes != 150 {
		t.Fatalf("保存错误：%+v %v", v, err)
	}
	id := v.Tasks[0].ID
	if err := AddTaskNote(owner, LevelDaily, day, id, "进展"); err != nil {
		t.Fatal(err)
	}
	edit := PlanChange{Action: "edit", Level: LevelDaily, Period: day, ID: id, Drafts: []PlanDraft{{Title: "待安排"}}}
	post(other, edit, 400)
	post(token, edit, 200)
	v, _ = PlannerWithAccount(owner, day, true, "", "", "")
	if len(v.Inbox) != 1 || len(v.Inbox[0].Notes) != 1 || len(v.Tasks) != 2 {
		t.Fatalf("改期丢失进展：%+v", v)
	}
	edit.Date = day
	edit.Drafts[0].Start = "09:00"
	edit.Drafts[0].End = "09:10"
	post(token, edit, 409)
	edit.AllowOverlap = true
	post(token, edit, 200)
	post(token, PlanChange{Action: "status", Level: LevelDaily, Period: day, ID: id, Status: "completed"}, 200)
	v, _ = PlannerWithAccount(owner, day, true, "", "", "")
	if len(v.Inbox) != 0 || v.Days[day] != (DayTotals{3, 1, 100}) {
		t.Fatalf("完成统计错误：%+v", v)
	}
}

// TestPlannerPrivacy 真实索引与回退检索都要排除日记、加密内容和其他账户数据。
func TestPlannerPrivacy(t *testing.T) {
	const owner = "privacy-fixture"
	const day = "2026-12-14"
	initGoalFixture(t, owner)
	for _, row := range []struct {
		account, title string
		auth, encrypt  int
	}{
		{owner, "visible", module.EAuthType_private, 0},
		{owner, goalTitle(LevelDaily, day), module.EAuthType_encrypt, 0},
		{owner, "protected", module.EAuthType_private, 1},
		{owner, "diary", module.EAuthType_diary, 0},
		{"someone-else", "other", module.EAuthType_private, 0},
	} {
		b := &module.Blog{Account: row.account, Title: row.title, AuthType: row.auth, Encrypt: row.encrypt,
			Content: `{"overview":"hiddenword 机密测试","level":"daily","period":"2026-12-14","tasks":[{"id":"sensitive","title":"hiddenword"}]}`}
		if err := persistence.SaveBlog(row.account, b); err != nil {
			t.Fatal(err)
		}
	}
	for _, query := range []string{"hiddenword", "机密"} {
		blogs, err := persistence.SearchBlogsFTS(owner, query, 20)
		if err != nil || len(blogs) != 1 || blogs[0].Title != "visible" {
			t.Fatalf("搜索泄露：%v %v", blogs, err)
		}
		chunks, err := persistence.SearchBlogChunks(owner, query, 20)
		if err != nil || len(chunks) != 1 || chunks[0].Title != "visible" {
			t.Fatalf("问答泄露：%v %v", chunks, err)
		}
	}
	v, err := PlannerWithAccount(owner, day, true, LevelDaily, day, "sensitive")
	if err != nil || len(v.Tasks) > 0 || v.Focus != nil || len(v.Days) > 0 {
		t.Fatalf("目标页泄露：%v %v", v, err)
	}
	if _, err := changePlanWithAccount(owner, PlanChange{Action: "add", Date: day, Drafts: []PlanDraft{{Title: "测试"}}}); err == nil {
		t.Fatal("不得覆盖受保护的同名文档")
	}
}
