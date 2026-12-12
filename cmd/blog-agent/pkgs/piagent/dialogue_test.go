// 以本地模型替身验证一次调用、历史窗口和停止传递，不访问外部模型。
package piagent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"unicode/utf8"

	"config"
	"persistence"
)

// TestDialogueOneCall 验证一轮回答只调用模型一次，引用和用量与本轮一致。
func TestDialogueOneCall(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		var body struct {
			Messages []struct{ Role, Content string }
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
			return
		}
		m := body.Messages
		if len(m) != 10 || m[0].Role != "system" || m[1].Content != "追问一" || m[8].Role != "assistant" || !strings.Contains(m[9].Content, "检索命中") || !strings.Contains(m[9].Content, "新问题") {
			t.Errorf("对话上下文不正确：%+v", m)
		}
		fmt.Fprint(w, `{"choices":[{"message":{"content":"回答内容"}}],"usage":{"total_tokens":21}}`)
	}))
	defer srv.Close()
	config.InitManager("")
	config.UpdateConfigFromBlog("chat-fixture", fmt.Sprintf(`pi_providers={"default":"fixture","providers":[{"name":"fixture","model":"local","api_url":%q,"api_key":"local"}]}`, srv.URL))
	d := Dialogue{Question: "新问题", Search: "关键词", Results: []Reference{{Title: "命中", Excerpt: "检索命中", URL: "/get?blogname=demo"}},
		History: []Turn{{"已过期", "旧内容"}, {"追问一", "回答一"}, {"追问二", "回答二"}, {"追问三", "回答三"}, {"追问四", "回答四"}}}
	a, err := AskWithAccount(context.Background(), "chat-fixture", "", d)
	if err != nil || calls.Load() != 1 || a.Text != "回答内容" || len(a.References) != 1 || a.Usage.TotalTokens != 21 {
		t.Fatalf("调用失败：%+v %v 次数 %d", a, err, calls.Load())
	}
	raw, _ := json.Marshal(a)
	if strings.Contains(string(raw), "检索命中") {
		t.Fatal("引用不应回传原始检索片段")
	}
}

// TestDialogueCancel 验证客户端取消能终止正在等待的模型调用。
func TestDialogueCancel(t *testing.T) {
	started := make(chan struct{})
	cancelled := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload any
		_ = json.NewDecoder(r.Body).Decode(&payload)
		close(started)
		select {
		case <-r.Context().Done():
			close(cancelled)
		case <-time.After(3 * time.Second):
			t.Error("取消未传递到上游")
		}
	}))
	defer server.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { _, err := chatWithHistory(ctx, providerConfig{URL: server.URL}, "问答", nil); done <- err }()
	select {
	case <-started:
		cancel()
	case <-time.After(3 * time.Second):
		t.Fatal("模型未收到请求")
	}
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("未返回取消状态：%v", err)
	}
	select {
	case <-cancelled:
	case <-time.After(3 * time.Second):
		t.Fatal("上游仍在执行")
	}
}

// TestDialogueSources 限制中文上下文长度，过滤内部目标整档和配置。
func TestDialogueSources(t *testing.T) {
	rows := []persistence.BlogChunkSearchResult{{Title: "sys_conf", Content: "内部配置"}, {Title: "目标_daily_2026-12-12", Content: "整份目标"}, {Title: "笔记", Content: strings.Repeat("行", 8000)}}
	content, refs := buildContext("owner", rows)
	if !utf8.ValidString(content) || strings.Count(content, "行") != maxSourceChars || len(refs) != 1 || refs[0] != "笔记" {
		t.Fatal("检索来源过滤或长度限制错误")
	}
	related, refs := buildRelatedArticleContext("当前文章", rows)
	if len(refs) != 1 || strings.Contains(related, "内部配置") || strings.Contains(related, "整份目标") {
		t.Fatal("阅读助手泄露了内部文档")
	}
}
