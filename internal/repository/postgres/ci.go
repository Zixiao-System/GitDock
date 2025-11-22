package postgres

import (
	"context"
	"fmt"

	"github.com/gitdock/gitdock/internal/models"
	"github.com/jackc/pgx/v5"
)

// CreateCIJob creates a new CI job
func (r *PostgresRepository) CreateCIJob(ctx context.Context, job *models.CIJob) error {
	query := `
		INSERT INTO ci_jobs (repository_id, ref, commit_sha, status, config)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at
	`
	return r.pool.QueryRow(ctx, query,
		job.RepositoryID, job.Ref, job.CommitSHA, job.Status, job.Config,
	).Scan(&job.ID, &job.CreatedAt)
}

// GetCIJobByID retrieves a CI job by ID
func (r *PostgresRepository) GetCIJobByID(ctx context.Context, id int64) (*models.CIJob, error) {
	query := `
		SELECT id, repository_id, ref, commit_sha, status, config, started_at, finished_at, created_at
		FROM ci_jobs WHERE id = $1
	`
	job := &models.CIJob{}
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&job.ID, &job.RepositoryID, &job.Ref, &job.CommitSHA,
		&job.Status, &job.Config, &job.StartedAt, &job.FinishedAt, &job.CreatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("CI job not found")
	}
	return job, err
}

// UpdateCIJob updates a CI job
func (r *PostgresRepository) UpdateCIJob(ctx context.Context, job *models.CIJob) error {
	query := `
		UPDATE ci_jobs
		SET status = $1, started_at = $2, finished_at = $3
		WHERE id = $4
	`
	_, err := r.pool.Exec(ctx, query, job.Status, job.StartedAt, job.FinishedAt, job.ID)
	return err
}

// ListCIJobsByRepository lists CI jobs by repository
func (r *PostgresRepository) ListCIJobsByRepository(ctx context.Context, repoID int64, limit, offset int) ([]*models.CIJob, error) {
	query := `
		SELECT id, repository_id, ref, commit_sha, status, config, started_at, finished_at, created_at
		FROM ci_jobs
		WHERE repository_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`
	rows, err := r.pool.Query(ctx, query, repoID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanCIJobs(rows)
}

// ListCIJobsByStatus lists CI jobs by status
func (r *PostgresRepository) ListCIJobsByStatus(ctx context.Context, status string, limit int) ([]*models.CIJob, error) {
	query := `
		SELECT id, repository_id, ref, commit_sha, status, config, started_at, finished_at, created_at
		FROM ci_jobs
		WHERE status = $1
		ORDER BY created_at ASC
		LIMIT $2
	`
	rows, err := r.pool.Query(ctx, query, status, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanCIJobs(rows)
}

func (r *PostgresRepository) scanCIJobs(rows pgx.Rows) ([]*models.CIJob, error) {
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

// CreateCIJobLog creates a new log entry for a CI job
func (r *PostgresRepository) CreateCIJobLog(ctx context.Context, log *models.CIJobLog) error {
	query := `
		INSERT INTO ci_job_logs (job_id, content)
		VALUES ($1, $2)
		RETURNING id, created_at
	`
	return r.pool.QueryRow(ctx, query, log.JobID, log.Content).Scan(&log.ID, &log.CreatedAt)
}

// GetCIJobLogs retrieves all logs for a CI job
func (r *PostgresRepository) GetCIJobLogs(ctx context.Context, jobID int64) ([]*models.CIJobLog, error) {
	query := `
		SELECT id, job_id, content, created_at
		FROM ci_job_logs
		WHERE job_id = $1
		ORDER BY created_at ASC
	`
	rows, err := r.pool.Query(ctx, query, jobID)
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
