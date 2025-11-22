package postgres

import (
	"context"
	"fmt"

	"github.com/gitdock/gitdock/internal/models"
	"github.com/jackc/pgx/v5"
)

// CreateIssue creates a new issue
func (r *PostgresRepository) CreateIssue(ctx context.Context, issue *models.Issue) error {
	query := `
		INSERT INTO issues (repository_id, title, description, author_id, assignee_id, status, priority, labels)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at, updated_at
	`
	return r.pool.QueryRow(ctx, query,
		issue.RepositoryID, issue.Title, issue.Description, issue.AuthorID,
		issue.AssigneeID, issue.Status, issue.Priority, issue.Labels,
	).Scan(&issue.ID, &issue.CreatedAt, &issue.UpdatedAt)
}

// GetIssueByID retrieves an issue by ID
func (r *PostgresRepository) GetIssueByID(ctx context.Context, id int64) (*models.Issue, error) {
	query := `
		SELECT id, repository_id, title, description, author_id, assignee_id,
		       status, priority, labels, created_at, updated_at, closed_at
		FROM issues WHERE id = $1
	`
	issue := &models.Issue{}
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&issue.ID, &issue.RepositoryID, &issue.Title, &issue.Description,
		&issue.AuthorID, &issue.AssigneeID, &issue.Status, &issue.Priority,
		&issue.Labels, &issue.CreatedAt, &issue.UpdatedAt, &issue.ClosedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("issue not found")
	}
	return issue, err
}

// UpdateIssue updates an issue
func (r *PostgresRepository) UpdateIssue(ctx context.Context, issue *models.Issue) error {
	query := `
		UPDATE issues
		SET title = $1, description = $2, assignee_id = $3, status = $4,
		    priority = $5, labels = $6, closed_at = $7, updated_at = CURRENT_TIMESTAMP
		WHERE id = $8
		RETURNING updated_at
	`
	return r.pool.QueryRow(ctx, query,
		issue.Title, issue.Description, issue.AssigneeID, issue.Status,
		issue.Priority, issue.Labels, issue.ClosedAt, issue.ID,
	).Scan(&issue.UpdatedAt)
}

// DeleteIssue deletes an issue
func (r *PostgresRepository) DeleteIssue(ctx context.Context, id int64) error {
	query := `DELETE FROM issues WHERE id = $1`
	_, err := r.pool.Exec(ctx, query, id)
	return err
}

// ListIssuesByRepository lists issues by repository with optional status filter
func (r *PostgresRepository) ListIssuesByRepository(ctx context.Context, repoID int64, status string, limit, offset int) ([]*models.Issue, error) {
	var query string
	var rows pgx.Rows
	var err error

	if status != "" {
		query = `
			SELECT id, repository_id, title, description, author_id, assignee_id,
			       status, priority, labels, created_at, updated_at, closed_at
			FROM issues
			WHERE repository_id = $1 AND status = $2
			ORDER BY created_at DESC
			LIMIT $3 OFFSET $4
		`
		rows, err = r.pool.Query(ctx, query, repoID, status, limit, offset)
	} else {
		query = `
			SELECT id, repository_id, title, description, author_id, assignee_id,
			       status, priority, labels, created_at, updated_at, closed_at
			FROM issues
			WHERE repository_id = $1
			ORDER BY created_at DESC
			LIMIT $2 OFFSET $3
		`
		rows, err = r.pool.Query(ctx, query, repoID, limit, offset)
	}

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var issues []*models.Issue
	for rows.Next() {
		issue := &models.Issue{}
		if err := rows.Scan(
			&issue.ID, &issue.RepositoryID, &issue.Title, &issue.Description,
			&issue.AuthorID, &issue.AssigneeID, &issue.Status, &issue.Priority,
			&issue.Labels, &issue.CreatedAt, &issue.UpdatedAt, &issue.ClosedAt,
		); err != nil {
			return nil, err
		}
		issues = append(issues, issue)
	}
	return issues, rows.Err()
}

// CreateIssueComment creates a new comment on an issue
func (r *PostgresRepository) CreateIssueComment(ctx context.Context, comment *models.IssueComment) error {
	query := `
		INSERT INTO issue_comments (issue_id, author_id, content)
		VALUES ($1, $2, $3)
		RETURNING id, created_at, updated_at
	`
	return r.pool.QueryRow(ctx, query,
		comment.IssueID, comment.AuthorID, comment.Content,
	).Scan(&comment.ID, &comment.CreatedAt, &comment.UpdatedAt)
}

// GetIssueComments retrieves all comments for an issue
func (r *PostgresRepository) GetIssueComments(ctx context.Context, issueID int64) ([]*models.IssueComment, error) {
	query := `
		SELECT id, issue_id, author_id, content, created_at, updated_at
		FROM issue_comments
		WHERE issue_id = $1
		ORDER BY created_at ASC
	`
	rows, err := r.pool.Query(ctx, query, issueID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []*models.IssueComment
	for rows.Next() {
		comment := &models.IssueComment{}
		if err := rows.Scan(
			&comment.ID, &comment.IssueID, &comment.AuthorID, &comment.Content,
			&comment.CreatedAt, &comment.UpdatedAt,
		); err != nil {
			return nil, err
		}
		comments = append(comments, comment)
	}
	return comments, rows.Err()
}

// DeleteIssueComment deletes a comment
func (r *PostgresRepository) DeleteIssueComment(ctx context.Context, id int64) error {
	query := `DELETE FROM issue_comments WHERE id = $1`
	_, err := r.pool.Exec(ctx, query, id)
	return err
}
