package mssql

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/gitdock/gitdock/internal/models"
)

// CreateUser creates a new user
func (r *MSSQLRepository) CreateUser(ctx context.Context, user *models.User) error {
	query := `
		INSERT INTO users (username, email, password_hash, full_name, is_active, is_admin)
		OUTPUT INSERTED.id, INSERTED.created_at, INSERTED.updated_at
		VALUES (@p1, @p2, @p3, @p4, @p5, @p6)
	`
	return r.db.QueryRowContext(ctx, query,
		user.Username, user.Email, user.PasswordHash, user.FullName, user.IsActive, user.IsAdmin,
	).Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)
}

// GetUserByID retrieves a user by ID
func (r *MSSQLRepository) GetUserByID(ctx context.Context, id int64) (*models.User, error) {
	query := `
		SELECT id, username, email, password_hash, full_name, is_active, is_admin, created_at, updated_at
		FROM users WHERE id = @p1
	`
	user := &models.User{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&user.ID, &user.Username, &user.Email, &user.PasswordHash,
		&user.FullName, &user.IsActive, &user.IsAdmin,
		&user.CreatedAt, &user.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("user not found")
	}
	return user, err
}

// GetUserByUsername retrieves a user by username
func (r *MSSQLRepository) GetUserByUsername(ctx context.Context, username string) (*models.User, error) {
	query := `
		SELECT id, username, email, password_hash, full_name, is_active, is_admin, created_at, updated_at
		FROM users WHERE username = @p1
	`
	user := &models.User{}
	err := r.db.QueryRowContext(ctx, query, username).Scan(
		&user.ID, &user.Username, &user.Email, &user.PasswordHash,
		&user.FullName, &user.IsActive, &user.IsAdmin,
		&user.CreatedAt, &user.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("user not found")
	}
	return user, err
}

// GetUserByEmail retrieves a user by email
func (r *MSSQLRepository) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	query := `
		SELECT id, username, email, password_hash, full_name, is_active, is_admin, created_at, updated_at
		FROM users WHERE email = @p1
	`
	user := &models.User{}
	err := r.db.QueryRowContext(ctx, query, email).Scan(
		&user.ID, &user.Username, &user.Email, &user.PasswordHash,
		&user.FullName, &user.IsActive, &user.IsAdmin,
		&user.CreatedAt, &user.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("user not found")
	}
	return user, err
}

// UpdateUser updates a user
func (r *MSSQLRepository) UpdateUser(ctx context.Context, user *models.User) error {
	query := `
		UPDATE users
		SET username = @p1, email = @p2, password_hash = @p3, full_name = @p4,
		    is_active = @p5, is_admin = @p6, updated_at = GETDATE()
		OUTPUT INSERTED.updated_at
		WHERE id = @p7
	`
	return r.db.QueryRowContext(ctx, query,
		user.Username, user.Email, user.PasswordHash, user.FullName,
		user.IsActive, user.IsAdmin, user.ID,
	).Scan(&user.UpdatedAt)
}

// DeleteUser deletes a user
func (r *MSSQLRepository) DeleteUser(ctx context.Context, id int64) error {
	query := `DELETE FROM users WHERE id = @p1`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

// ListUsers lists users with pagination
func (r *MSSQLRepository) ListUsers(ctx context.Context, limit, offset int) ([]*models.User, error) {
	query := `
		SELECT id, username, email, password_hash, full_name, is_active, is_admin, created_at, updated_at
		FROM users
		ORDER BY created_at DESC
		OFFSET @p1 ROWS FETCH NEXT @p2 ROWS ONLY
	`
	rows, err := r.db.QueryContext(ctx, query, offset, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*models.User
	for rows.Next() {
		user := &models.User{}
		if err := rows.Scan(
			&user.ID, &user.Username, &user.Email, &user.PasswordHash,
			&user.FullName, &user.IsActive, &user.IsAdmin,
			&user.CreatedAt, &user.UpdatedAt,
		); err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, rows.Err()
}

// CreateSSHKey creates a new SSH key
func (r *MSSQLRepository) CreateSSHKey(ctx context.Context, key *models.SSHKey) error {
	query := `
		INSERT INTO ssh_keys (user_id, title, key, fingerprint)
		OUTPUT INSERTED.id, INSERTED.created_at
		VALUES (@p1, @p2, @p3, @p4)
	`
	return r.db.QueryRowContext(ctx, query,
		key.UserID, key.Title, key.Key, key.Fingerprint,
	).Scan(&key.ID, &key.CreatedAt)
}

// GetSSHKeysByUserID retrieves all SSH keys for a user
func (r *MSSQLRepository) GetSSHKeysByUserID(ctx context.Context, userID int64) ([]*models.SSHKey, error) {
	query := `
		SELECT id, user_id, title, key, fingerprint, created_at
		FROM ssh_keys WHERE user_id = @p1
		ORDER BY created_at DESC
	`
	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var keys []*models.SSHKey
	for rows.Next() {
		key := &models.SSHKey{}
		if err := rows.Scan(&key.ID, &key.UserID, &key.Title, &key.Key, &key.Fingerprint, &key.CreatedAt); err != nil {
			return nil, err
		}
		keys = append(keys, key)
	}
	return keys, rows.Err()
}

// DeleteSSHKey deletes an SSH key
func (r *MSSQLRepository) DeleteSSHKey(ctx context.Context, id int64) error {
	query := `DELETE FROM ssh_keys WHERE id = @p1`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

// CreateAccessToken creates a new access token
func (r *MSSQLRepository) CreateAccessToken(ctx context.Context, token *models.AccessToken) error {
	query := `
		INSERT INTO access_tokens (user_id, token, name, expires_at)
		OUTPUT INSERTED.id, INSERTED.created_at
		VALUES (@p1, @p2, @p3, @p4)
	`
	return r.db.QueryRowContext(ctx, query,
		token.UserID, token.Token, token.Name, token.ExpiresAt,
	).Scan(&token.ID, &token.CreatedAt)
}

// GetAccessToken retrieves an access token
func (r *MSSQLRepository) GetAccessToken(ctx context.Context, token string) (*models.AccessToken, error) {
	query := `
		SELECT id, user_id, token, name, expires_at, created_at
		FROM access_tokens WHERE token = @p1
	`
	t := &models.AccessToken{}
	err := r.db.QueryRowContext(ctx, query, token).Scan(
		&t.ID, &t.UserID, &t.Token, &t.Name, &t.ExpiresAt, &t.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("token not found")
	}
	return t, err
}

// DeleteAccessToken deletes an access token
func (r *MSSQLRepository) DeleteAccessToken(ctx context.Context, id int64) error {
	query := `DELETE FROM access_tokens WHERE id = @p1`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

// Repository operations (similar pattern to PostgreSQL, adjusted for MSSQL syntax)
func (r *MSSQLRepository) CreateRepository(ctx context.Context, repo *models.Repository) error {
	query := `
		INSERT INTO repositories (name, description, owner_id, is_private, default_branch, size)
		OUTPUT INSERTED.id, INSERTED.created_at, INSERTED.updated_at
		VALUES (@p1, @p2, @p3, @p4, @p5, @p6)
	`
	return r.db.QueryRowContext(ctx, query,
		repo.Name, repo.Description, repo.OwnerID, repo.IsPrivate, repo.DefaultBranch, repo.Size,
	).Scan(&repo.ID, &repo.CreatedAt, &repo.UpdatedAt)
}

func (r *MSSQLRepository) GetRepositoryByID(ctx context.Context, id int64) (*models.Repository, error) {
	query := `
		SELECT id, name, description, owner_id, is_private, default_branch, size, created_at, updated_at
		FROM repositories WHERE id = @p1
	`
	repo := &models.Repository{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&repo.ID, &repo.Name, &repo.Description, &repo.OwnerID,
		&repo.IsPrivate, &repo.DefaultBranch, &repo.Size,
		&repo.CreatedAt, &repo.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("repository not found")
	}
	return repo, err
}

func (r *MSSQLRepository) GetRepositoryByOwnerAndName(ctx context.Context, ownerID int64, name string) (*models.Repository, error) {
	query := `
		SELECT id, name, description, owner_id, is_private, default_branch, size, created_at, updated_at
		FROM repositories WHERE owner_id = @p1 AND name = @p2
	`
	repo := &models.Repository{}
	err := r.db.QueryRowContext(ctx, query, ownerID, name).Scan(
		&repo.ID, &repo.Name, &repo.Description, &repo.OwnerID,
		&repo.IsPrivate, &repo.DefaultBranch, &repo.Size,
		&repo.CreatedAt, &repo.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("repository not found")
	}
	return repo, err
}

func (r *MSSQLRepository) UpdateRepository(ctx context.Context, repo *models.Repository) error {
	query := `
		UPDATE repositories
		SET name = @p1, description = @p2, is_private = @p3, default_branch = @p4, size = @p5, updated_at = GETDATE()
		OUTPUT INSERTED.updated_at
		WHERE id = @p6
	`
	return r.db.QueryRowContext(ctx, query,
		repo.Name, repo.Description, repo.IsPrivate, repo.DefaultBranch, repo.Size, repo.ID,
	).Scan(&repo.UpdatedAt)
}

func (r *MSSQLRepository) DeleteRepository(ctx context.Context, id int64) error {
	query := `DELETE FROM repositories WHERE id = @p1`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

func (r *MSSQLRepository) ListRepositoriesByOwner(ctx context.Context, ownerID int64, limit, offset int) ([]*models.Repository, error) {
	query := `
		SELECT id, name, description, owner_id, is_private, default_branch, size, created_at, updated_at
		FROM repositories
		WHERE owner_id = @p1
		ORDER BY created_at DESC
		OFFSET @p2 ROWS FETCH NEXT @p3 ROWS ONLY
	`
	return r.scanRepositories(ctx, query, ownerID, offset, limit)
}

func (r *MSSQLRepository) ListPublicRepositories(ctx context.Context, limit, offset int) ([]*models.Repository, error) {
	query := `
		SELECT id, name, description, owner_id, is_private, default_branch, size, created_at, updated_at
		FROM repositories
		WHERE is_private = 0
		ORDER BY created_at DESC
		OFFSET @p1 ROWS FETCH NEXT @p2 ROWS ONLY
	`
	return r.scanRepositories(ctx, query, offset, limit)
}

func (r *MSSQLRepository) scanRepositories(ctx context.Context, query string, args ...interface{}) ([]*models.Repository, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var repos []*models.Repository
	for rows.Next() {
		repo := &models.Repository{}
		if err := rows.Scan(
			&repo.ID, &repo.Name, &repo.Description, &repo.OwnerID,
			&repo.IsPrivate, &repo.DefaultBranch, &repo.Size,
			&repo.CreatedAt, &repo.UpdatedAt,
		); err != nil {
			return nil, err
		}
		repos = append(repos, repo)
	}
	return repos, rows.Err()
}

// Repository members
func (r *MSSQLRepository) AddRepositoryMember(ctx context.Context, member *models.RepositoryMember) error {
	query := `
		INSERT INTO repository_members (repository_id, user_id, role)
		OUTPUT INSERTED.id, INSERTED.created_at
		VALUES (@p1, @p2, @p3)
	`
	return r.db.QueryRowContext(ctx, query,
		member.RepositoryID, member.UserID, member.Role,
	).Scan(&member.ID, &member.CreatedAt)
}

func (r *MSSQLRepository) GetRepositoryMembers(ctx context.Context, repoID int64) ([]*models.RepositoryMember, error) {
	query := `
		SELECT id, repository_id, user_id, role, created_at
		FROM repository_members
		WHERE repository_id = @p1
		ORDER BY created_at ASC
	`
	rows, err := r.db.QueryContext(ctx, query, repoID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var members []*models.RepositoryMember
	for rows.Next() {
		member := &models.RepositoryMember{}
		if err := rows.Scan(&member.ID, &member.RepositoryID, &member.UserID, &member.Role, &member.CreatedAt); err != nil {
			return nil, err
		}
		members = append(members, member)
	}
	return members, rows.Err()
}

func (r *MSSQLRepository) GetUserRepositoryRole(ctx context.Context, repoID, userID int64) (*models.Role, error) {
	query := `SELECT role FROM repository_members WHERE repository_id = @p1 AND user_id = @p2`
	var role models.Role
	err := r.db.QueryRowContext(ctx, query, repoID, userID).Scan(&role)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &role, err
}

func (r *MSSQLRepository) UpdateRepositoryMemberRole(ctx context.Context, repoID, userID int64, role models.Role) error {
	query := `UPDATE repository_members SET role = @p1 WHERE repository_id = @p2 AND user_id = @p3`
	_, err := r.db.ExecContext(ctx, query, role, repoID, userID)
	return err
}

func (r *MSSQLRepository) RemoveRepositoryMember(ctx context.Context, repoID, userID int64) error {
	query := `DELETE FROM repository_members WHERE repository_id = @p1 AND user_id = @p2`
	_, err := r.db.ExecContext(ctx, query, repoID, userID)
	return err
}

// Issue operations (simplified implementation - labels stored as JSON)
func (r *MSSQLRepository) CreateIssue(ctx context.Context, issue *models.Issue) error {
	labelsJSON, _ := json.Marshal(issue.Labels)
	query := `
		INSERT INTO issues (repository_id, title, description, author_id, assignee_id, status, priority, labels)
		OUTPUT INSERTED.id, INSERTED.created_at, INSERTED.updated_at
		VALUES (@p1, @p2, @p3, @p4, @p5, @p6, @p7, @p8)
	`
	return r.db.QueryRowContext(ctx, query,
		issue.RepositoryID, issue.Title, issue.Description, issue.AuthorID,
		issue.AssigneeID, issue.Status, issue.Priority, string(labelsJSON),
	).Scan(&issue.ID, &issue.CreatedAt, &issue.UpdatedAt)
}

func (r *MSSQLRepository) GetIssueByID(ctx context.Context, id int64) (*models.Issue, error) {
	query := `
		SELECT id, repository_id, title, description, author_id, assignee_id,
		       status, priority, labels, created_at, updated_at, closed_at
		FROM issues WHERE id = @p1
	`
	issue := &models.Issue{}
	var labelsJSON string
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&issue.ID, &issue.RepositoryID, &issue.Title, &issue.Description,
		&issue.AuthorID, &issue.AssigneeID, &issue.Status, &issue.Priority,
		&labelsJSON, &issue.CreatedAt, &issue.UpdatedAt, &issue.ClosedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("issue not found")
	}
	if labelsJSON != "" {
		json.Unmarshal([]byte(labelsJSON), &issue.Labels)
	}
	return issue, err
}

func (r *MSSQLRepository) UpdateIssue(ctx context.Context, issue *models.Issue) error {
	labelsJSON, _ := json.Marshal(issue.Labels)
	query := `
		UPDATE issues
		SET title = @p1, description = @p2, assignee_id = @p3, status = @p4,
		    priority = @p5, labels = @p6, closed_at = @p7, updated_at = GETDATE()
		OUTPUT INSERTED.updated_at
		WHERE id = @p8
	`
	return r.db.QueryRowContext(ctx, query,
		issue.Title, issue.Description, issue.AssigneeID, issue.Status,
		issue.Priority, string(labelsJSON), issue.ClosedAt, issue.ID,
	).Scan(&issue.UpdatedAt)
}

func (r *MSSQLRepository) DeleteIssue(ctx context.Context, id int64) error {
	query := `DELETE FROM issues WHERE id = @p1`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

func (r *MSSQLRepository) ListIssuesByRepository(ctx context.Context, repoID int64, status string, limit, offset int) ([]*models.Issue, error) {
	var query string
	var rows *sql.Rows
	var err error

	if status != "" {
		query = `
			SELECT id, repository_id, title, description, author_id, assignee_id,
			       status, priority, labels, created_at, updated_at, closed_at
			FROM issues
			WHERE repository_id = @p1 AND status = @p2
			ORDER BY created_at DESC
			OFFSET @p3 ROWS FETCH NEXT @p4 ROWS ONLY
		`
		rows, err = r.db.QueryContext(ctx, query, repoID, status, offset, limit)
	} else {
		query = `
			SELECT id, repository_id, title, description, author_id, assignee_id,
			       status, priority, labels, created_at, updated_at, closed_at
			FROM issues
			WHERE repository_id = @p1
			ORDER BY created_at DESC
			OFFSET @p2 ROWS FETCH NEXT @p3 ROWS ONLY
		`
		rows, err = r.db.QueryContext(ctx, query, repoID, offset, limit)
	}

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var issues []*models.Issue
	for rows.Next() {
		issue := &models.Issue{}
		var labelsJSON string
		if err := rows.Scan(
			&issue.ID, &issue.RepositoryID, &issue.Title, &issue.Description,
			&issue.AuthorID, &issue.AssigneeID, &issue.Status, &issue.Priority,
			&labelsJSON, &issue.CreatedAt, &issue.UpdatedAt, &issue.ClosedAt,
		); err != nil {
			return nil, err
		}
		if labelsJSON != "" {
			json.Unmarshal([]byte(labelsJSON), &issue.Labels)
		}
		issues = append(issues, issue)
	}
	return issues, rows.Err()
}

func (r *MSSQLRepository) CreateIssueComment(ctx context.Context, comment *models.IssueComment) error {
	query := `
		INSERT INTO issue_comments (issue_id, author_id, content)
		OUTPUT INSERTED.id, INSERTED.created_at, INSERTED.updated_at
		VALUES (@p1, @p2, @p3)
	`
	return r.db.QueryRowContext(ctx, query,
		comment.IssueID, comment.AuthorID, comment.Content,
	).Scan(&comment.ID, &comment.CreatedAt, &comment.UpdatedAt)
}

func (r *MSSQLRepository) GetIssueComments(ctx context.Context, issueID int64) ([]*models.IssueComment, error) {
	query := `
		SELECT id, issue_id, author_id, content, created_at, updated_at
		FROM issue_comments
		WHERE issue_id = @p1
		ORDER BY created_at ASC
	`
	rows, err := r.db.QueryContext(ctx, query, issueID)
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

func (r *MSSQLRepository) DeleteIssueComment(ctx context.Context, id int64) error {
	query := `DELETE FROM issue_comments WHERE id = @p1`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

// CI operations
func (r *MSSQLRepository) CreateCIJob(ctx context.Context, job *models.CIJob) error {
	query := `
		INSERT INTO ci_jobs (repository_id, ref, commit_sha, status, config)
		OUTPUT INSERTED.id, INSERTED.created_at
		VALUES (@p1, @p2, @p3, @p4, @p5)
	`
	return r.db.QueryRowContext(ctx, query,
		job.RepositoryID, job.Ref, job.CommitSHA, job.Status, job.Config,
	).Scan(&job.ID, &job.CreatedAt)
}

func (r *MSSQLRepository) GetCIJobByID(ctx context.Context, id int64) (*models.CIJob, error) {
	query := `
		SELECT id, repository_id, ref, commit_sha, status, config, started_at, finished_at, created_at
		FROM ci_jobs WHERE id = @p1
	`
	job := &models.CIJob{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&job.ID, &job.RepositoryID, &job.Ref, &job.CommitSHA,
		&job.Status, &job.Config, &job.StartedAt, &job.FinishedAt, &job.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("CI job not found")
	}
	return job, err
}

func (r *MSSQLRepository) UpdateCIJob(ctx context.Context, job *models.CIJob) error {
	query := `UPDATE ci_jobs SET status = @p1, started_at = @p2, finished_at = @p3 WHERE id = @p4`
	_, err := r.db.ExecContext(ctx, query, job.Status, job.StartedAt, job.FinishedAt, job.ID)
	return err
}

func (r *MSSQLRepository) ListCIJobsByRepository(ctx context.Context, repoID int64, limit, offset int) ([]*models.CIJob, error) {
	query := `
		SELECT id, repository_id, ref, commit_sha, status, config, started_at, finished_at, created_at
		FROM ci_jobs
		WHERE repository_id = @p1
		ORDER BY created_at DESC
		OFFSET @p2 ROWS FETCH NEXT @p3 ROWS ONLY
	`
	return r.scanCIJobs(ctx, query, repoID, offset, limit)
}

func (r *MSSQLRepository) ListCIJobsByStatus(ctx context.Context, status string, limit int) ([]*models.CIJob, error) {
	query := `
		SELECT TOP (@p2) id, repository_id, ref, commit_sha, status, config, started_at, finished_at, created_at
		FROM ci_jobs
		WHERE status = @p1
		ORDER BY created_at ASC
	`
	return r.scanCIJobs(ctx, query, status, limit)
}

func (r *MSSQLRepository) scanCIJobs(ctx context.Context, query string, args ...interface{}) ([]*models.CIJob, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var jobs []*models.CIJob
	for rows.Next() {
		job := &models.CIJob{}
		if err := rows.Scan(
			&job.ID, &job.RepositoryID, &job.Ref, &job.CommitSHA,
			&job.Status, &job.Config, &job.StartedAt, &job.FinishedAt, &job.CreatedAt,
		); err != nil {
			return nil, err
		}
		jobs = append(jobs, job)
	}
	return jobs, rows.Err()
}

func (r *MSSQLRepository) CreateCIJobLog(ctx context.Context, log *models.CIJobLog) error {
	query := `
		INSERT INTO ci_job_logs (job_id, content)
		OUTPUT INSERTED.id, INSERTED.created_at
		VALUES (@p1, @p2)
	`
	return r.db.QueryRowContext(ctx, query, log.JobID, log.Content).Scan(&log.ID, &log.CreatedAt)
}

func (r *MSSQLRepository) GetCIJobLogs(ctx context.Context, jobID int64) ([]*models.CIJobLog, error) {
	query := `
		SELECT id, job_id, content, created_at
		FROM ci_job_logs
		WHERE job_id = @p1
		ORDER BY created_at ASC
	`
	rows, err := r.db.QueryContext(ctx, query, jobID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []*models.CIJobLog
	for rows.Next() {
		log := &models.CIJobLog{}
		if err := rows.Scan(&log.ID, &log.JobID, &log.Content, &log.CreatedAt); err != nil {
			return nil, err
		}
		logs = append(logs, log)
	}
	return logs, rows.Err()
}
