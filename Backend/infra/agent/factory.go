package agent

import (
	"fmt"
	"todo-agent/application"
	"todo-agent/infra/config"
)

func FromConfig(cfg config.Config) (application.Agent, error) {
	switch cfg.AgentProvider {
	case "rules":
		return Rules{}, nil
	case "openai-compatible":
		return NewCompatible(cfg.LLMBaseURL, cfg.LLMAPIKey, cfg.LLMModel), nil
	default:
		return nil, fmt.Errorf("unsupported agent provider %q", cfg.AgentProvider)
	}
}
