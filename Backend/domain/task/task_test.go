package task

import (
	"testing"
	"time"
)

func TestTaskWorkflow(t *testing.T) {
	now := time.Date(2026, 7, 21, 0, 0, 0, 0, time.UTC)
	item, err := New("id", "login fails", "error after submit", now)
	if err != nil {
		t.Fatal(err)
	}
	steps := []Status{StatusClassifying, StatusAnalyzing, StatusWaitingApproval, StatusPublishing, StatusCompleted}
	for _, status := range steps {
		if err := item.MoveTo(status, now.Add(time.Minute)); err != nil {
			t.Fatalf("move to %s: %v", status, err)
		}
	}
	if item.CompletedAt == nil {
		t.Fatal("completed timestamp was not set")
	}
}

func TestTaskRejectsInvalidTransition(t *testing.T) {
	item, _ := New("id", "title", "", time.Now())
	if err := item.MoveTo(StatusCompleted, time.Now()); err == nil {
		t.Fatal("expected invalid transition error")
	}
}
