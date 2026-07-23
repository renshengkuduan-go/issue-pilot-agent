package application

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"todo-agent/domain/task"
)

var ErrTaskBusy = errors.New("task is already being processed")

type Service struct {
	repo      Repository
	publisher Publisher
	agent     Agent
	locker    Locker
	clock     Clock
	issues    IssueProvider
}

func (s *Service) WithIssueProvider(provider IssueProvider) *Service {
	s.issues = provider
	return s
}

func NewService(repo Repository, publisher Publisher, agent Agent, locker Locker, clock Clock) *Service {
	return &Service{repo: repo, publisher: publisher, agent: agent, locker: locker, clock: clock}
}

func (s *Service) Create(ctx context.Context, id, title, body string) (*task.Task, error) {
	t, err := task.New(id, strings.TrimSpace(title), strings.TrimSpace(body), s.clock.Now())
	if err != nil {
		return nil, err
	}
	return s.persistAndEnqueue(ctx, t)
}

func (s *Service) ImportIssue(ctx context.Context, id, issueURL string) (*task.Task, error) {
	if s.issues == nil || !s.issues.Configured() {
		return nil, errors.New("GitHub integration is not configured")
	}
	issue, err := s.issues.FetchIssue(ctx, strings.TrimSpace(issueURL))
	if err != nil {
		return nil, fmt.Errorf("fetch GitHub issue: %w", err)
	}
	t, err := task.New(id, issue.Title, issue.Body, s.clock.Now())
	if err != nil {
		return nil, err
	}
	t.SourceURL, t.RepoOwner, t.RepoName, t.IssueNumber = issue.URL, issue.Owner, issue.Repo, issue.Number
	return s.persistAndEnqueue(ctx, t)
}

func (s *Service) GitHubConfigured() bool {
	return s.issues != nil && s.issues.Configured()
}

func (s *Service) persistAndEnqueue(ctx context.Context, t *task.Task) (*task.Task, error) {
	var err error
	if err = s.repo.Create(ctx, t); err != nil {
		return nil, fmt.Errorf("create task: %w", err)
	}
	if err = s.publisher.Publish(ctx, Message{TaskID: t.ID, Action: "analyze"}); err != nil {
		_ = t.Fail("enqueue failed: "+err.Error(), s.clock.Now())
		_ = s.repo.Update(ctx, t, t.Version-1)
		return nil, fmt.Errorf("enqueue task: %w", err)
	}
	return t, nil
}

func (s *Service) Get(ctx context.Context, id string) (*task.Task, error) { return s.repo.Get(ctx, id) }

func (s *Service) Process(ctx context.Context, id string) error {
	unlock, acquired, err := s.locker.Acquire(ctx, "task:"+id, 2*time.Minute)
	if err != nil {
		return fmt.Errorf("acquire task lock: %w", err)
	}
	if !acquired {
		return ErrTaskBusy
	}
	defer func() { _ = unlock(context.Background()) }()

	t, err := s.repo.Get(ctx, id)
	if err != nil {
		return err
	}
	if t.Status == task.StatusPending {
		if err = s.move(ctx, t, task.StatusClassifying); err != nil {
			return err
		}
	}
	if t.Status == task.StatusClassifying {
		c, classifyErr := s.agent.Classify(ctx, t.IssueTitle, t.IssueBody)
		if classifyErr != nil {
			return fmt.Errorf("classify issue: %w", classifyErr)
		}
		t.Category, t.Priority, t.Summary = c.Category, c.Priority, c.Summary
		if err = s.move(ctx, t, task.StatusAnalyzing); err != nil {
			return err
		}
	}
	if t.Status == task.StatusAnalyzing {
		classification := Classification{Category: t.Category, Priority: t.Priority, Summary: t.Summary}
		t.Analysis, err = s.agent.Analyze(ctx, t.IssueTitle, t.IssueBody, classification)
		if err != nil {
			return fmt.Errorf("analyze issue: %w", err)
		}
		return s.move(ctx, t, task.StatusWaitingApproval)
	}
	return nil
}

func (s *Service) Approve(ctx context.Context, id string) (*task.Task, error) {
	t, err := s.repo.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if t.Status != task.StatusWaitingApproval {
		return nil, errors.New("task is not waiting for approval")
	}
	t.Approved = true
	if err = s.move(ctx, t, task.StatusPublishing); err != nil {
		return nil, err
	}
	if err = s.publisher.Publish(ctx, Message{TaskID: id, Action: "publish"}); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *Service) PublishResult(ctx context.Context, id string) error {
	t, err := s.repo.Get(ctx, id)
	if err != nil {
		return err
	}
	if t.Status != task.StatusPublishing {
		return nil
	}
	if t.SourceURL != "" {
		if s.issues == nil || !s.issues.Configured() {
			return errors.New("GitHub integration is not configured")
		}
		issue := Issue{URL: t.SourceURL, Owner: t.RepoOwner, Repo: t.RepoName, Number: t.IssueNumber, Title: t.IssueTitle, Body: t.IssueBody}
		comment := fmt.Sprintf("<!-- issue-pilot-task:%s -->\n## Issue Pilot 分析\n\n%s", t.ID, t.Analysis)
		publishedURL, err := s.issues.PublishComment(ctx, issue, comment)
		if err != nil {
			return fmt.Errorf("publish GitHub comment: %w", err)
		}
		t.PublishedURL = publishedURL
	}
	return s.move(ctx, t, task.StatusCompleted)
}

func (s *Service) move(ctx context.Context, t *task.Task, next task.Status) error {
	previous := t.Version
	if err := t.MoveTo(next, s.clock.Now()); err != nil {
		return err
	}
	return s.repo.Update(ctx, t, previous)
}

func (s *Service) fail(ctx context.Context, t *task.Task, cause error) error {
	previous := t.Version
	if err := t.Fail(cause.Error(), s.clock.Now()); err != nil {
		return err
	}
	if err := s.repo.Update(ctx, t, previous); err != nil {
		return err
	}
	return cause
}

func (s *Service) MarkFailed(ctx context.Context, id string, cause error) error {
	t, err := s.repo.Get(ctx, id)
	if err != nil {
		return err
	}
	if t.Status == task.StatusCompleted || t.Status == task.StatusFailed {
		return nil
	}
	return s.fail(ctx, t, cause)
}

type SystemClock struct{}

func (SystemClock) Now() time.Time { return time.Now().UTC() }
