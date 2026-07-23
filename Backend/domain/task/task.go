package task

import (
	"errors"
	"fmt"
	"time"
)

type Status string

const (
	StatusPending         Status = "PENDING"
	StatusClassifying     Status = "CLASSIFYING"
	StatusAnalyzing       Status = "ANALYZING"
	StatusWaitingApproval Status = "WAITING_APPROVAL"
	StatusPublishing      Status = "PUBLISHING"
	StatusCompleted       Status = "COMPLETED"
	StatusFailed          Status = "FAILED"
)

var transitions = map[Status]map[Status]bool{
	StatusPending:         {StatusClassifying: true, StatusFailed: true},
	StatusClassifying:     {StatusAnalyzing: true, StatusFailed: true},
	StatusAnalyzing:       {StatusWaitingApproval: true, StatusFailed: true},
	StatusWaitingApproval: {StatusPublishing: true, StatusFailed: true},
	StatusPublishing:      {StatusCompleted: true, StatusFailed: true},
}

type Task struct {
	ID           string     `json:"id"`
	SourceURL    string     `json:"source_url,omitempty"`
	RepoOwner    string     `json:"repo_owner,omitempty"`
	RepoName     string     `json:"repo_name,omitempty"`
	IssueNumber  int        `json:"issue_number,omitempty"`
	PublishedURL string     `json:"published_comment_url,omitempty"`
	IssueTitle   string     `json:"issue_title"`
	IssueBody    string     `json:"issue_body"`
	Status       Status     `json:"status"`
	Category     string     `json:"category,omitempty"`
	Priority     string     `json:"priority,omitempty"`
	Summary      string     `json:"summary,omitempty"`
	Analysis     string     `json:"analysis,omitempty"`
	Approved     bool       `json:"approved"`
	ErrorMessage string     `json:"error_message,omitempty"`
	Version      int64      `json:"version"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	CompletedAt  *time.Time `json:"completed_at,omitempty"`
}

func New(id, title, body string, now time.Time) (*Task, error) {
	if id == "" || title == "" {
		return nil, errors.New("task id and issue title are required")
	}
	return &Task{ID: id, IssueTitle: title, IssueBody: body, Status: StatusPending, Version: 1, CreatedAt: now, UpdatedAt: now}, nil
}

func (t *Task) MoveTo(next Status, now time.Time) error {
	if !transitions[t.Status][next] {
		return fmt.Errorf("invalid task transition: %s -> %s", t.Status, next)
	}
	t.Status, t.UpdatedAt, t.Version = next, now, t.Version+1
	if next == StatusCompleted {
		t.CompletedAt = &now
	}
	return nil
}

func (t *Task) Fail(message string, now time.Time) error {
	if err := t.MoveTo(StatusFailed, now); err != nil {
		return err
	}
	t.ErrorMessage = message
	return nil
}
