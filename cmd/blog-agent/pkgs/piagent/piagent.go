// Package piagent provides the small, retrieval-grounded Personal Intelligence agent.
package piagent

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	stdhttp "net/http"
	"strings"
	"time"

	"config"
	"persistence"
)

const maxSourceChars = 6000

type Answer struct {
	References []Reference `json:"references,omitempty"`
	Brief      string      `json:"brief"`
	Text       string      `json:"text"`
	Advice     string      `json:"advice"`
	Provider   string      `json:"provider"`
	Model      string      `json:"model"`
	Sources    []string    `json:"sources"`
	Usage      TokenUsage  `json:"usage"`
	DurationMs int64       `json:"duration_ms"`
}

type TokenUsage struct {
	PromptTokens     int  `json:"prompt_tokens"`
	CompletionTokens int  `json:"completion_tokens"`
	TotalTokens      int  `json:"total_tokens"`
	Reported         bool `json:"reported"`
}
type chatResult struct {
	Content string
	Usage   TokenUsage
}

func (usage *TokenUsage) add(value TokenUsage) {
	usage.PromptTokens += value.PromptTokens
	usage.CompletionTokens += value.CompletionTokens
	usage.TotalTokens += value.TotalTokens
	usage.Reported = usage.Reported || value.Reported
}

type providerConfig struct {
	Name   string `json:"name"`
	APIKey string `json:"api_key"`
	URL    string `json:"api_url"`
	Model  string `json:"model"`
}

type providersConfig struct {
	Default   string           `json:"default"`
	Providers []providerConfig `json:"providers"`
}

func limitRunes(value string, max int) string {
	runes := []rune(value)
	if len(runes) <= max {
		return value
	}
	return string(runes[:max])
}

func loadProvider(account, requested string) (providerConfig, error) {
	var providers providersConfig
	raw := strings.TrimSpace(config.GetConfigWithAccount(account, "pi_providers"))
	if err := json.Unmarshal([]byte(raw), &providers); err != nil {
		return providerConfig{}, errors.New("pi_providers must be valid JSON")
	}
	name := strings.TrimSpace(requested)
	if name == "" {
		name = strings.TrimSpace(providers.Default)
	}
	if name == "" {
		return providerConfig{}, errors.New("PI Agent is not configured: set default and providers in pi_providers JSON")
	}
	for _, provider := range providers.Providers {
		if provider.Name != name {
			continue
		}
		if provider.APIKey == "" || provider.URL == "" || provider.Model == "" {
			return providerConfig{}, fmt.Errorf("provider %q requires api_key, api_url and model", name)
		}
		return provider, nil
	}
	return providerConfig{}, fmt.Errorf("provider %q is not enabled", name)
}

func buildContext(account string, results []persistence.BlogChunkSearchResult) (string, []string) {
	var context strings.Builder
	sources := make([]string, 0, len(results))
	remaining := maxSourceChars
	perBlog := map[string]int{}
	for _, result := range results {
		if !AllowSource(result.Title) || perBlog[result.Title] >= 2 {
			continue
		}
		content := limitRunes(result.Content, remaining)
		context.WriteString("## " + result.Title + "\n")
		if result.Heading != "" {
			context.WriteString("[章节：" + result.Heading + "]\n")
		}
		context.WriteString(content + "\n\n")
		perBlog[result.Title]++
		if perBlog[result.Title] == 1 {
			sources = append(sources, result.Title)
		}
		remaining -= len([]rune(content))
		if remaining <= 0 {
			break
		}
	}
	return context.String(), sources
}

func chat(cfg providerConfig, prompt string) (chatResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	return chatWithContext(ctx, cfg, prompt)
}

func chatWithContext(ctx context.Context, cfg providerConfig, prompt string) (chatResult, error) {
	return chatWithHistory(ctx, cfg, prompt, nil)
}

// chatWithHistory 将问答轮次按原顺序发给模型，系统提示始终由服务端指定。
func chatWithHistory(ctx context.Context, cfg providerConfig, prompt string, history []Turn) (chatResult, error) {
	messages := []map[string]string{{"role": "system", "content": "你是一个可靠、克制的个人知识库助手。"}}
	for _, turn := range history {
		messages = append(messages, map[string]string{"role": "user", "content": turn.Question}, map[string]string{"role": "assistant", "content": turn.Answer})
	}
	messages = append(messages, map[string]string{"role": "user", "content": prompt})
	body, err := json.Marshal(map[string]any{"model": cfg.Model, "messages": messages, "temperature": 0.2})
	if err != nil {
		return chatResult{}, err
	}
	req, err := stdhttp.NewRequestWithContext(ctx, stdhttp.MethodPost, cfg.URL, bytes.NewReader(body))
	if err != nil {
		return chatResult{}, err
	}
	req.Header.Set("Authorization", "Bearer "+cfg.APIKey)
	req.Header.Set("Content-Type", "application/json")
	client := &stdhttp.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return chatResult{}, fmt.Errorf("call provider %q: %w", cfg.Name, err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return chatResult{}, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return chatResult{}, fmt.Errorf("provider %q returned %s", cfg.Name, resp.Status)
	}
	var response struct {
		Usage   TokenUsage `json:"usage"`
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(data, &response); err != nil {
		return chatResult{}, fmt.Errorf("decode provider response: %w", err)
	}
	if len(response.Choices) == 0 || strings.TrimSpace(response.Choices[0].Message.Content) == "" {
		return chatResult{}, errors.New("provider returned an empty answer")
	}
	response.Usage.Reported = response.Usage.PromptTokens > 0 || response.Usage.CompletionTokens > 0 || response.Usage.TotalTokens > 0
	return chatResult{Content: strings.TrimSpace(response.Choices[0].Message.Content), Usage: response.Usage}, nil
}
