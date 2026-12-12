// AI 草稿接口只生成预览，持久化仍经用户确认后的博客或任务接口。
package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"blog"
	"config"
	"goal"
	"module"
	log "mylog"
	"persistence"
	"piagent"
)

// queryReferencesWithAccount 按当前筛选在服务端重新查找，限制引用的数量和范围。
func queryReferencesWithAccount(account, query, scope string) ([]piagent.Reference, error) {
	refs := []piagent.Reference{}
	if scope != "goal" {
		rows, err := blog.SearchFTSPageWithAccount(account, query, 12, 0)
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			if !piagent.AllowSource(row.Title) {
				continue
			}
			excerpt := strings.NewReplacer("<mark>", "", "</mark>", "").Replace(row.Snippet)
			refs = append(refs, piagent.Reference{Title: row.Title, URL: "/get?blogname=" + url.QueryEscape(row.Title), Excerpt: excerpt})
		}
	}
	if scope != "blog" {
		rows, err := goal.SearchWithAccount(account, query)
		if err != nil {
			return nil, err
		}
		for i, row := range rows {
			if i >= 12 {
				break
			}
			title := []rune(row.Title)
			if len(title) > 160 {
				title = title[:160]
			}
			refs = append(refs, piagent.Reference{Title: string(title), URL: row.URL, Excerpt: row.Period + " " + row.Status + " " + row.Snippet})
		}
	}
	return refs, nil
}

// parseDayDrafts 清理常见的代码围栏。把无效时间留空交给用户补充，不虚构时段。
func parseDayDrafts(raw, date string) ([]goal.PlanDraft, error) {
	raw = strings.TrimSpace(raw)
	raw = strings.TrimPrefix(raw, "```json")
	raw = strings.TrimPrefix(raw, "```")
	raw = strings.TrimSuffix(raw, "```")
	var response struct {
		Tasks []goal.PlanDraft `json:"tasks"`
	}
	if json.Unmarshal([]byte(raw), &response) != nil || response.Tasks == nil {
		return nil, errors.New("没有得到有效时间表，请重试")
	}
	drafts := []goal.PlanDraft{}
	seen := map[string]bool{}
	for _, d := range response.Tasks {
		d.Title = strings.TrimSpace(d.Title)
		key := d.Title + "\n" + d.Start
		if d.Title == "" || seen[key] {
			continue
		}
		seen[key] = true
		if _, err := goal.PlanMinutes(goal.TimePlan{Date: date, Start: d.Start, End: d.End}); err != nil {
			d.Start, d.End = "", ""
		}
		drafts = append(drafts, d)
		if len(drafts) >= 16 {
			break
		}
	}
	return drafts, nil
}

// HandlePIDraft 仅向模型发送本次选中的正文，或指定日期的任务名与时间。
func HandlePIDraft(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}
	account := getAccountFromRequest(r)
	if account == "" {
		http.Error(w, "unauthorized", 401)
		return
	}
	var req struct {
		Text    string `json:"text"`
		Date    string `json:"date"`
		Action  string `json:"action"`
		Article string `json:"article"`
		Viewer  string `json:"viewer"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&req) != nil || strings.TrimSpace(req.Text) == "" || len([]rune(req.Text)) > 12000 {
		http.Error(w, "请检查输入长度", 400)
		return
	}
	if req.Viewer != "" && req.Viewer != account {
		http.Error(w, "请刷新账户", 403)
		return
	}
	migratePIProvidersToJSON(account)
	config.ReloadConfigFromSQLite(account)
	var answer piagent.Answer
	var err error
	kind := "writing_assistant"
	if r.URL.Path == "/api/pi/plan" {
		kind = "day_planner"
		if _, e := time.Parse(time.DateOnly, req.Date); e != nil || len([]rune(req.Text)) > 2000 {
			http.Error(w, "请检查日期和安排要求", 400)
			return
		}
		day, e := goal.PlannerWithAccount(account, req.Date, false, "", "", "")
		if e != nil {
			http.Error(w, "读取安排失败", 500)
			return
		}
		titles := []string{}
		for _, task := range day.Tasks {
			titles = append(titles, task.Plan.Start+"–"+task.Plan.End+" "+task.Title)
		}
		answer, err = piagent.PlanWithAccount(r.Context(), account, req.Date, req.Text, titles)
	} else {
		if req.Article != "" {
			b := blog.GetBlogWithAccount(account, req.Article)
			if b == nil || !piagent.AllowSource(req.Article) || b.Encrypt != 0 || b.AuthType&(module.EAuthType_encrypt|module.EAuthType_diary) != 0 {
				http.Error(w, "此文章无法使用写作助手", 403)
				return
			}
		}
		answer, err = piagent.WriteWithAccount(r.Context(), account, req.Action, req.Text)
	}
	if err != nil {
		http.Error(w, "生成失败，请重试或检查模型设置", 502)
		return
	}
	if err := persistence.RecordPIUsage(account, answer.Provider, answer.Model, answer.Usage.PromptTokens, answer.Usage.CompletionTokens, answer.Usage.TotalTokens, answer.DurationMs, kind); err != nil {
		log.ErrorF(log.ModuleBlog, "保存 AI 草稿用量失败 account=%s: %v", account, err)
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if kind == "day_planner" {
		drafts, err := parseDayDrafts(answer.Text, req.Date)
		if err != nil {
			http.Error(w, err.Error(), 502)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"tasks": drafts})
		return
	}
	_ = json.NewEncoder(w).Encode(answer)
}
