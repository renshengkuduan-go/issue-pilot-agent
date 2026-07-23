package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"todo-agent/application"
)

type Compatible struct {
	baseURL, apiKey, model string
	client                 *http.Client
}

func NewCompatible(baseURL, apiKey, model string) *Compatible {
	return &Compatible{baseURL: strings.TrimRight(baseURL, "/"), apiKey: apiKey, model: model, client: &http.Client{Timeout: 60 * time.Second}}
}

func (c *Compatible) Classify(ctx context.Context, title, body string) (application.Classification, error) {
	prompt := `Classify the software issue. Return JSON only with exactly these string fields: category, priority, summary. category: bug, feature, question, documentation, or security. priority: low, medium, high, or critical.`
	content, err := c.complete(ctx, prompt, "Title: "+title+"\nBody: "+body, true)
	if err != nil {
		return application.Classification{}, err
	}
	var result application.Classification
	if err = json.Unmarshal([]byte(stripFence(content)), &result); err != nil {
		return result, fmt.Errorf("decode classification: %w", err)
	}
	if result.Category == "" || result.Priority == "" || result.Summary == "" {
		return result, fmt.Errorf("model returned incomplete classification")
	}
	return result, nil
}

func (c *Compatible) Analyze(ctx context.Context, title, body string, classification application.Classification) (string, error) {
	system := `You are a senior backend engineer. Provide likely causes, evidence to collect, a safe implementation plan, tests, and rollback considerations. Do not claim code was inspected when it was not provided.`
	user := fmt.Sprintf("Title: %s\nBody: %s\nCategory: %s\nPriority: %s", title, body, classification.Category, classification.Priority)
	return c.complete(ctx, system, user, false)
}

func (c *Compatible) complete(ctx context.Context, system, user string, jsonMode bool) (string, error) {
	request := chatRequest{Model: c.model, Messages: []chatMessage{{Role: "system", Content: system}, {Role: "user", Content: user}}, Temperature: 0.2}
	if jsonMode {
		request.ResponseFormat = &responseFormat{Type: "json_object"}
	}
	body, err := json.Marshal(request)
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("call model: %w", err)
	}
	defer resp.Body.Close()
	responseBody, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return "", err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("model returned %s: %s", resp.Status, strings.TrimSpace(string(responseBody)))
	}
	var result chatResponse
	if err = json.Unmarshal(responseBody, &result); err != nil {
		return "", fmt.Errorf("decode model response: %w", err)
	}
	if len(result.Choices) == 0 || strings.TrimSpace(result.Choices[0].Message.Content) == "" {
		return "", fmt.Errorf("model returned no content")
	}
	return strings.TrimSpace(result.Choices[0].Message.Content), nil
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}
type responseFormat struct {
	Type string `json:"type"`
}
type chatRequest struct {
	Model          string          `json:"model"`
	Messages       []chatMessage   `json:"messages"`
	Temperature    float64         `json:"temperature"`
	ResponseFormat *responseFormat `json:"response_format,omitempty"`
}
type chatResponse struct {
	Choices []struct {
		Message chatMessage `json:"message"`
	} `json:"choices"`
}

func stripFence(value string) string {
	value = strings.TrimSpace(value)
	if strings.HasPrefix(value, "```") {
		value = strings.TrimPrefix(value, "```json")
		value = strings.TrimPrefix(value, "```")
		value = strings.TrimSuffix(value, "```")
	}
	return strings.TrimSpace(value)
}
