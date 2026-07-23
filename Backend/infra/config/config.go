package config

import (
	"fmt"
	"os"
)

type Config struct {
	HTTPAddr, MySQLDSN, RedisAddr, RedisPassword, RabbitMQURL, RabbitMQQueue string
	AgentProvider, LLMBaseURL, LLMAPIKey, LLMModel                           string
	GitHubToken, GitHubAPIURL                                                string
}

func Load() (Config, error) {
	c := Config{
		HTTPAddr:      env("HTTP_ADDR", ":8080"),
		MySQLDSN:      os.Getenv("MYSQL_DSN"),
		RedisAddr:     env("REDIS_ADDR", "redis:6379"),
		RedisPassword: os.Getenv("REDIS_PASSWORD"),
		RabbitMQURL:   os.Getenv("RABBITMQ_URL"),
		RabbitMQQueue: env("RABBITMQ_QUEUE", "agent.tasks"),
		AgentProvider: env("AGENT_PROVIDER", "rules"),
		LLMBaseURL:    env("LLM_BASE_URL", "https://api.openai.com/v1"),
		LLMAPIKey:     os.Getenv("LLM_API_KEY"),
		LLMModel:      os.Getenv("LLM_MODEL"),
		GitHubToken:   os.Getenv("GITHUB_TOKEN"),
		GitHubAPIURL:  env("GITHUB_API_URL", "https://api.github.com"),
	}
	if c.MySQLDSN == "" || c.RabbitMQURL == "" {
		return Config{}, fmt.Errorf("MYSQL_DSN and RABBITMQ_URL are required")
	}
	if c.AgentProvider != "rules" && c.AgentProvider != "openai-compatible" {
		return Config{}, fmt.Errorf("AGENT_PROVIDER must be rules or openai-compatible")
	}
	if c.AgentProvider == "openai-compatible" && (c.LLMAPIKey == "" || c.LLMModel == "") {
		return Config{}, fmt.Errorf("LLM_API_KEY and LLM_MODEL are required for openai-compatible provider")
	}
	return c, nil
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
