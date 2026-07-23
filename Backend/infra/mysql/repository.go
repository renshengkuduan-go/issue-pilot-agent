package mysql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
	"todo-agent/domain/task"
)

type Repository struct{ db *sql.DB }

func Open(dsn string) (*sql.DB, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}
	if err = db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping mysql: %w", err)
	}
	return db, nil
}

func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

func (r *Repository) Create(ctx context.Context, t *task.Task) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO tasks
        (id, source_url, repo_owner, repo_name, issue_number, published_comment_url, issue_title, issue_body, status,
         category, priority, summary, analysis, approved, error_message, version, created_at, updated_at)
        VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, t.ID, t.SourceURL, t.RepoOwner,
		t.RepoName, t.IssueNumber, t.PublishedURL, t.IssueTitle, t.IssueBody, t.Status, t.Category, t.Priority,
		t.Summary, t.Analysis, t.Approved, t.ErrorMessage, t.Version, t.CreatedAt, t.UpdatedAt)
	return err
}

func (r *Repository) Get(ctx context.Context, id string) (*task.Task, error) {
	t := &task.Task{}
	err := r.db.QueryRowContext(ctx, `SELECT id, source_url, repo_owner, repo_name, issue_number, published_comment_url, issue_title, issue_body, status, category, priority,
        summary, analysis, approved, error_message, version, created_at, updated_at, completed_at
		FROM tasks WHERE id = ?`, id).Scan(&t.ID, &t.SourceURL, &t.RepoOwner, &t.RepoName, &t.IssueNumber, &t.PublishedURL, &t.IssueTitle, &t.IssueBody, &t.Status, &t.Category,
		&t.Priority, &t.Summary, &t.Analysis, &t.Approved, &t.ErrorMessage, &t.Version,
		&t.CreatedAt, &t.UpdatedAt, &t.CompletedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, task.ErrNotFound
	}
	return t, err
}

func (r *Repository) Update(ctx context.Context, t *task.Task, previousVersion int64) error {
	result, err := r.db.ExecContext(ctx, `UPDATE tasks SET source_url=?, repo_owner=?, repo_name=?, issue_number=?, published_comment_url=?, status=?, category=?, priority=?, summary=?, analysis=?,
        approved=?, error_message=?, version=?, updated_at=?, completed_at=? WHERE id=? AND version=?`,
		t.SourceURL, t.RepoOwner, t.RepoName, t.IssueNumber, t.PublishedURL, t.Status, t.Category, t.Priority, t.Summary, t.Analysis, t.Approved, t.ErrorMessage,
		t.Version, t.UpdatedAt, t.CompletedAt, t.ID, previousVersion)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows != 1 {
		return fmt.Errorf("optimistic lock conflict for task %s", t.ID)
	}
	return nil
}
