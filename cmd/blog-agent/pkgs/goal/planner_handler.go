// 每日安排的读取与确认接口，账户始终来自已登录会话。
package goal

import (
	"encoding/json"
	"errors"
	"net/http"
)

// HandlePlanner 读取日历或确认一次任务变更，重叠时由前端提示后再次确认。
func HandlePlanner(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if cookie, err := r.Cookie("session"); err != nil || cookie.Value == "" {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	account := getAccount(r)
	if account == "" {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	var data any
	var err error
	switch r.Method {
	case http.MethodGet:
		q := r.URL.Query()
		data, err = PlannerWithAccount(account, q.Get("date"), q.Get("full") == "1", q.Get("level"), q.Get("period"), q.Get("task"))
	case http.MethodPost:
		var change PlanChange
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 128<<10)).Decode(&change) != nil {
			err = errors.New("请求格式错误或内容过长")
		} else {
			data, err = changePlanWithAccount(account, change)
		}
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if err != nil {
		code := http.StatusBadRequest
		if errors.Is(err, errOverlap) {
			code = http.StatusConflict
		}
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(map[string]any{"success": false, "message": err.Error()})
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "data": data})
}
