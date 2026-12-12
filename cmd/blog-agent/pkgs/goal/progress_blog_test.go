package goal

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"auth"
	"blog"
	"config"
	"module"
	"persistence"
)

// initGoalFixture 隔离目标测试数据，在清理临时目录前关闭数据库。
func initGoalFixture(t *testing.T, account string) string {
	t.Helper()
	root := t.TempDir()
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "blogs_txt"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(cwd); err != nil {
			t.Error(err)
		}
	})
	cfg := filepath.Join(root, "synthetic.conf")
	if err := os.WriteFile(cfg, []byte("admin="+account+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	config.Init(cfg)
	persistence.Init()
	blog.Init()
	t.Cleanup(func() {
		if err := persistence.Close(); err != nil {
			t.Error(err)
		}
	})
	return root
}

func TestProgressBlogLinkRetry(t *testing.T) {
	const (
		account = "progress-fixture"
		other   = "another-fixture"
		period  = "2030-01-02"
		taskID  = "same-task"
		title   = "文章_实际保存标题"
	)
	root := initGoalFixture(t, account)

	for _, owner := range []string{account, other} {
		if blog.AddBlogWithAccount(owner, &module.UploadedBlogData{Title: title, Content: "正文", Account: owner, AuthType: module.EAuthType_private}) != 0 {
			t.Fatal("failed to create fixture blog")
		}
		if _, err := AddTask(owner, LevelDaily, period, Task{ID: taskID, Title: "测试任务"}); err != nil {
			t.Fatal(err)
		}
	}
	snapshot, err := GetGoal(account, LevelDaily, period)
	if err != nil {
		t.Fatal(err)
	}
	staleBlogView := blog.GetBlogWithAccount(account, goalTitle(LevelDaily, period))
	link := map[string]string{"account": account, "title": title}
	session, otherSession := auth.AddSession(account), auth.AddSession(other)
	post := func(token string, progress map[string]string) int {
		payload := map[string]any{"level": LevelDaily, "period": period, "task_id": taskID, "content": "进展博客：测试链接"}
		if progress != nil {
			payload["progress_blog"] = progress
		}
		body, _ := json.Marshal(payload)
		request := httptest.NewRequest(http.MethodPost, "/api/goal/task/note", bytes.NewReader(body))
		request.AddCookie(&http.Cookie{Name: "session", Value: token})
		recorder := httptest.NewRecorder()
		HandleAddTaskNote(recorder, request)
		return recorder.Code
	}

	if got := post(otherSession, link); got != http.StatusForbidden {
		t.Fatalf("cross-account replay status = %d", got)
	}
	db, err := sql.Open("sqlite", filepath.Join(root, "data", "go_blog.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec("PRAGMA busy_timeout=5000"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TRIGGER reject_goal_write BEFORE UPDATE ON blogs
		WHEN OLD.title LIKE '目标_daily_%' BEGIN SELECT RAISE(ABORT, 'synthetic write failure'); END`); err != nil {
		t.Fatal(err)
	}
	if got := post(session, link); got != http.StatusInternalServerError {
		t.Fatalf("failed durable write status = %d", got)
	}
	afterFailure, err := GetGoal(account, LevelDaily, period)
	if err != nil || len(afterFailure.Tasks[0].Notes) != 0 {
		t.Fatalf("failed write changed task: %+v, %v", afterFailure, err)
	}
	if _, err := db.Exec("DROP TRIGGER reject_goal_write"); err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	for _, progress := range []map[string]string{link, link, link, nil, nil} {
		progress := progress
		wg.Add(1)
		go func() {
			defer wg.Done()
			if got := post(session, progress); got != http.StatusOK {
				t.Errorf("note status = %d", got)
			}
		}()
	}
	wg.Wait()

	// 旧客户端保存任务字段时，不能清空刚追加的备注。
	stale := snapshot.Tasks[0]
	stale.Status = "completed"
	if err := UpdateTask(account, LevelDaily, period, taskID, stale); err != nil {
		t.Fatal(err)
	}
	blog.UpdateAccessTimeWithAccount(account, staleBlogView)
	var final Goal
	stored := persistence.GetBlogWithAccount(account, goalTitle(LevelDaily, period))
	if err := json.Unmarshal([]byte(stored.Content), &final); err != nil {
		t.Fatal(err)
	}
	notes := final.Tasks[0].Notes
	if len(notes) != 3 || final.Tasks[0].Status != "completed" {
		t.Fatalf("unexpected task after retry and edit: %+v", final.Tasks[0])
	}
	links := 0
	for _, note := range notes {
		if note.ProgressBlogTitle == title {
			links++
		}
	}
	if links != 1 {
		t.Fatalf("progress links = %d, want 1", links)
	}
	if got := post(otherSession, map[string]string{"account": other, "title": title}); got != http.StatusOK {
		t.Fatalf("other account's own progress link status = %d", got)
	}
}
