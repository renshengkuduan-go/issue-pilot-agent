package agent

import (
	"context"
	"fmt"
	"strings"

	"todo-agent/application"
)

// Rules is an offline implementation. Replace it with an LLM adapter without changing the application layer.
type Rules struct{}

func (Rules) Classify(_ context.Context, title, body string) (application.Classification, error) {
	text := strings.ToLower(title + " " + body)
	category, priority := "question", "medium"
	if strings.Contains(text, "bug") || strings.Contains(text, "error") || strings.Contains(text, "失败") {
		category = "bug"
	}
	if strings.Contains(text, "security") || strings.Contains(text, "crash") || strings.Contains(text, "严重") {
		priority = "high"
	}
	return application.Classification{Category: category, Priority: priority, Summary: strings.TrimSpace(title)}, nil
}

func (Rules) Analyze(_ context.Context, title, body string, c application.Classification) (string, error) {
	return fmt.Sprintf("Category: %s\nPriority: %s\n\nSuggested investigation:\n1. Reproduce: %s\n2. Inspect logs and recent changes.\n3. Add a regression test before applying the fix.\n\nContext:\n%s", c.Category, c.Priority, title, body), nil
}
