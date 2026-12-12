package goal

import (
	"encoding/json"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
)

// SearchItem 是可直接定位到目标或任务的搜索结果。
type SearchItem struct {
	Title   string `json:"title"`
	Snippet string `json:"snippet"`
	URL     string `json:"url"`
	Kind    string `json:"kind"`
	Status  string `json:"status"`
	Period  string `json:"period"`
}

// matchGoalItems 只检索目标概述与任务文本，避免向结果暴露整份内部 JSON。
func matchGoalItems(goals []Goal, query string) []SearchItem {
	items := []SearchItem{}
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return items
	}
	sort.SliceStable(goals, func(i, j int) bool { return goals[i].Period > goals[j].Period })
	for _, g := range goals {
		params := url.Values{"level": {g.Level}, "period": {g.Period}, "view": {"detail"}}
		if strings.Contains(strings.ToLower(g.Overview), query) {
			items = append(items, SearchItem{Title: g.Overview, Snippet: g.Period, URL: "/goal/manage?" + params.Encode(), Kind: "goal", Status: g.Status, Period: g.Period})
		}
		for _, task := range g.Tasks {
			if !strings.Contains(strings.ToLower(task.Title+" "+task.Description), query) {
				continue
			}
			params.Set("task", task.ID)
			day := asEntry(&g, task).Plan.Date
			if day == "" {
				day = "待安排"
				if task.Status == "completed" || task.Status == "cancelled" {
					day = g.Period
				}
			}
			snippet := strings.TrimSpace(task.Description)
			if snippet == "" {
				snippet = g.Overview
			}
			if task.Plan != nil && task.Plan.Start != "" {
				snippet = task.Plan.Start + "–" + task.Plan.End + " " + snippet
			}
			if runes := []rune(snippet); len(runes) > 240 {
				snippet = string(runes[:240]) + "…"
			}
			items = append(items, SearchItem{Title: task.Title, Snippet: snippet, URL: "/goal/manage?" + params.Encode(), Kind: "task", Status: task.Status, Period: day})
		}
	}
	return items
}

// SearchWithAccount 仅向搜索摘要提供当前账户的目标和任务摘要。
func SearchWithAccount(account, query string) ([]SearchItem, error) {
	goals, err := loadGoalsWithAccount(account)
	if err != nil {
		return nil, err
	}
	return matchGoalItems(goals, query), nil
}

// HandleSearchGoals 在已认证账户内搜索全部周期，分页返回匹配结果。
func HandleSearchGoals(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	// 无会话时直接拒绝，搜索接口不会回退到默认账户。
	if cookie, err := r.Cookie("session"); err != nil || cookie.Value == "" {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	account := getAccount(r)
	if account == "" {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	if len([]rune(query)) > 120 {
		http.Error(w, "关键词过长", http.StatusBadRequest)
		return
	}
	items := []SearchItem{}
	if query != "" {
		var err error
		items, err = SearchWithAccount(account, query)
		if err != nil {
			http.Error(w, "目标搜索失败", http.StatusInternalServerError)
			return
		}
	}
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if offset < 0 {
		offset = 0
	}
	if offset > len(items) {
		offset = len(items)
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	end := offset + limit
	if end > len(items) {
		end = len(items)
	}
	json.NewEncoder(w).Encode(map[string]any{"items": items[offset:end], "has_more": end < len(items), "next_offset": end})
}
