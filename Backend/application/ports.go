package application

import (
	"context"
	"time"

	"todo-agent/domain/task"
)

type Publisher interface {
	Publish(context.Context, Message) error
}

type Message struct {
	TaskID string `json:"task_id"`
	Action string `json:"action"`
}

type Agent interface {
	Classify(context.Context, string, string) (Classification, error)
	Analyze(context.Context, string, string, Classification) (string, error)
}

type Classification struct {
	Category string `json:"category"`
	Priority string `json:"priority"`
	Summary  string `json:"summary"`
}

type Issue struct {
	URL, Owner, Repo string
	Number           int
	Title, Body      string
}

type IssueProvider interface {
	FetchIssue(context.Context, string) (Issue, error)
	PublishComment(context.Context, Issue, string) (string, error)
	Configured() bool
}

type Locker interface {
	Acquire(context.Context, string, time.Duration) (unlock func(context.Context) error, acquired bool, err error)
}

type Clock interface{ Now() time.Time }
type Repository interface{ task.Repository }
