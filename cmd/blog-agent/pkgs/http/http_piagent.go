package http

import (
	"encoding/json"
	h "net/http"
	"strings"

	"blog"
	"config"
	log "mylog"
	"persistence"
	"piagent"
)

// HandlePIAsk answers a question with local FTS retrieval followed by one configured provider call.
func HandlePIAsk(w h.ResponseWriter, r *h.Request) {
	if r.Method != h.MethodPost {
		h.Error(w, "method not allowed", h.StatusMethodNotAllowed)
		return
	}
	if checkLogin(r) != 0 {
		h.Error(w, "unauthorized", h.StatusUnauthorized)
		return
	}
	var request struct {
		Viewer   string         `json:"viewer"`
		Question string         `json:"question"`
		History  []piagent.Turn `json:"history"`
		Search   string         `json:"search"`
		Scope    string         `json:"scope"`
		Provider string         `json:"provider"`
	}
	if err := json.NewDecoder(h.MaxBytesReader(w, r.Body, 64<<10)).Decode(&request); err != nil {
		h.Error(w, "invalid JSON", h.StatusBadRequest)
		return
	}
	request.Question = strings.TrimSpace(request.Question)
	if request.Question == "" {
		h.Error(w, "question is required", h.StatusBadRequest)
		return
	}
	account := getAccountFromRequest(r)
	if request.Viewer != "" && request.Viewer != account {
		h.Error(w, "请刷新账户", h.StatusForbidden)
		return
	}
	migratePIProvidersToJSON(account)
	config.ReloadConfigFromSQLite(account)
	emitUsageHook(r, account, blog.HookAIAsked, "pi_agent", "question", "", "", request.Question, map[string]any{"provider": request.Provider}, nil)
	dialogue := piagent.Dialogue{Question: request.Question, History: request.History, Search: strings.TrimSpace(request.Search)}
	if dialogue.Search != "" {
		if len([]rune(dialogue.Search)) > 120 {
			h.Error(w, "关键词过长", h.StatusBadRequest)
			return
		}
		refs, err := queryReferencesWithAccount(account, dialogue.Search, request.Scope)
		if err != nil {
			h.Error(w, "检索失败", h.StatusInternalServerError)
			return
		}
		dialogue.Results = refs
	}
	answer, err := piagent.AskWithAccount(r.Context(), account, request.Provider, dialogue)
	if err != nil {
		log.ErrorF(log.ModuleBlog, "PI Agent request failed account=%s: %v", account, err)
		emitUsageHook(r, account, blog.HookAIAnswered, "pi_agent", "question", "", "", request.Question, nil, map[string]any{"status": "error"})
		h.Error(w, err.Error(), h.StatusBadGateway)
		return
	}
	if err := persistence.RecordPIUsage(account, answer.Provider, answer.Model, answer.Usage.PromptTokens, answer.Usage.CompletionTokens, answer.Usage.TotalTokens, answer.DurationMs, "success"); err != nil {
		log.ErrorF(log.ModuleBlog, "record PI usage failed account=%s: %v", account, err)
	}
	emitUsageHook(r, account, blog.HookAIAnswered, "pi_agent", "question", "", "", request.Question, map[string]any{"provider": answer.Provider, "model": answer.Model}, map[string]any{"status": "success", "source_count": len(answer.Sources) + len(answer.References)})
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(answer)
}

func HandlePIUsage(w h.ResponseWriter, r *h.Request) {
	if r.Method != h.MethodGet {
		h.Error(w, "method not allowed", h.StatusMethodNotAllowed)
		return
	}
	if checkLogin(r) != 0 {
		h.Error(w, "unauthorized", h.StatusUnauthorized)
		return
	}
	stats, records, err := persistence.GetPIUsage(getAccountFromRequest(r), 30)
	if err != nil {
		h.Error(w, "load PI usage failed", h.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]any{"stats": stats, "records": records})
}
