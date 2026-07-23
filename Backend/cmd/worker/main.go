package main

import (
	"context"
	"fmt"
	"log"
	"os/signal"
	"syscall"

	"todo-agent/application"
	"todo-agent/infra/agent"
	"todo-agent/infra/config"
	githubinfra "todo-agent/infra/github"
	mysqlinfra "todo-agent/infra/mysql"
	"todo-agent/infra/rabbitmq"
	redisinfra "todo-agent/infra/redis"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	db, err := mysqlinfra.Open(cfg.MySQLDSN)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err = mysqlinfra.EnsureSchema(context.Background(), db); err != nil {
		log.Fatal(err)
	}
	locker := redisinfra.New(cfg.RedisAddr, cfg.RedisPassword)
	defer locker.Close()
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if err = locker.Ping(ctx); err != nil {
		log.Fatalf("ping redis: %v", err)
	}
	broker, err := rabbitmq.Open(cfg.RabbitMQURL, cfg.RabbitMQQueue)
	if err != nil {
		log.Fatal(err)
	}
	defer broker.Close()
	agentClient, err := agent.FromConfig(cfg)
	if err != nil {
		log.Fatal(err)
	}
	githubClient := githubinfra.New(cfg.GitHubToken, cfg.GitHubAPIURL)
	service := application.NewService(mysqlinfra.NewRepository(db), broker, agentClient, locker, application.SystemClock{}).WithIssueProvider(githubClient)
	log.Printf("worker consuming queue %s", cfg.RabbitMQQueue)
	err = broker.Consume(ctx, func(ctx context.Context, message application.Message) error {
		switch message.Action {
		case "analyze":
			return service.Process(ctx, message.TaskID)
		case "publish":
			return service.PublishResult(ctx, message.TaskID)
		default:
			return fmt.Errorf("unknown action %q", message.Action)
		}
	}, func(ctx context.Context, message application.Message, cause error) error {
		return service.MarkFailed(ctx, message.TaskID, cause)
	})
	if err != nil && ctx.Err() == nil {
		log.Fatal(err)
	}
}
