package goal

import (
	"blog"
	"encoding/json"
	"module"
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
			items = append(items, SearchItem{Title: task.Title, Snippet: g.Overview, URL: "/goal/manage?" + params.Encode(), Kind: "task", Status: task.Status, Period: g.Period})
		}
	}
	return items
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
	goals := []Goal{}
	if query != "" {
		for _, b := range blog.ListByTitlePrefixWithAccount(account, "目标_") {
			if b.Encrypt != 0 || b.AuthType&(module.EAuthType_encrypt|module.EAuthType_diary) != 0 {
				continue
			}
			var g Goal
			if json.Unmarshal([]byte(b.Content), &g) != nil {
				continue
			}
			switch g.Level {
			case LevelDaily, LevelWeekly, LevelMonthly, LevelYearly:
				goals = append(goals, g)
			}
		}
	}
	items := matchGoalItems(goals, query)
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
