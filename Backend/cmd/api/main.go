package main

import (
	"context"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"todo-agent/application"
	"todo-agent/infra/agent"
	"todo-agent/infra/config"
	githubinfra "todo-agent/infra/github"
	mysqlinfra "todo-agent/infra/mysql"
	"todo-agent/infra/rabbitmq"
	redisinfra "todo-agent/infra/redis"
	"todo-agent/interfaces/httpapi"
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
	server := &http.Server{Addr: cfg.HTTPAddr, Handler: httpapi.New(service), ReadHeaderTimeout: 5 * time.Second}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdownCtx)
	}()
	log.Printf("api listening on %s", cfg.HTTPAddr)
	if err = server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
