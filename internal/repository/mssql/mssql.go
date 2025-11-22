package mssql

import (
	"context"
	"database/sql"
	"fmt"

	_ "github.com/microsoft/go-mssqldb"
	"github.com/gitdock/gitdock/internal/config"
	"github.com/gitdock/gitdock/internal/repository"
)

// MSSQLRepository implements repository.Repository for MSSQL
type MSSQLRepository struct {
	db *sql.DB
}

// Ensure MSSQLRepository implements Repository interface
var _ repository.Repository = (*MSSQLRepository)(nil)

// NewRepository creates a new MSSQL repository
func NewRepository(cfg config.MSSQLConfig) (*MSSQLRepository, error) {
	connStr := fmt.Sprintf(
		"server=%s;port=%d;user id=%s;password=%s;database=%s;encrypt=%t",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.Database, cfg.Encrypt,
	)

	db, err := sql.Open("sqlserver", connStr)
	if err != nil {
		return nil, fmt.Errorf("unable to open database: %w", err)
	}

	db.SetMaxOpenConns(cfg.MaxConns)
	db.SetMaxIdleConns(cfg.MaxConns / 2)

	// Test connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("unable to ping database: %w", err)
	}

	repo := &MSSQLRepository{db: db}

	// Initialize schema
	if err := repo.initSchema(); err != nil {
		db.Close()
		return nil, fmt.Errorf("unable to initialize schema: %w", err)
	}

	return repo, nil
}

// Close closes the database connection
func (r *MSSQLRepository) Close() error {
	return r.db.Close()
}

// initSchema creates necessary tables if they don't exist
func (r *MSSQLRepository) initSchema() error {
	ctx := context.Background()

	schema := `
	IF NOT EXISTS (SELECT * FROM sysobjects WHERE name='users' AND xtype='U')
	CREATE TABLE users (
		id BIGINT IDENTITY(1,1) PRIMARY KEY,
		username NVARCHAR(100) UNIQUE NOT NULL,
		email NVARCHAR(255) UNIQUE NOT NULL,
		password_hash NVARCHAR(255) NOT NULL,
		full_name NVARCHAR(255),
		is_active BIT DEFAULT 1,
		is_admin BIT DEFAULT 0,
		created_at DATETIME DEFAULT GETDATE(),
		updated_at DATETIME DEFAULT GETDATE()
	);

	IF NOT EXISTS (SELECT * FROM sysobjects WHERE name='repositories' AND xtype='U')
	CREATE TABLE repositories (
		id BIGINT IDENTITY(1,1) PRIMARY KEY,
		name NVARCHAR(100) NOT NULL,
		description NVARCHAR(MAX),
		owner_id BIGINT NOT NULL FOREIGN KEY REFERENCES users(id) ON DELETE CASCADE,
		is_private BIT DEFAULT 0,
		default_branch NVARCHAR(100) DEFAULT 'main',
		size BIGINT DEFAULT 0,
		created_at DATETIME DEFAULT GETDATE(),
		updated_at DATETIME DEFAULT GETDATE(),
		UNIQUE(owner_id, name)
	);

	IF NOT EXISTS (SELECT * FROM sysobjects WHERE name='repository_members' AND xtype='U')
	CREATE TABLE repository_members (
		id BIGINT IDENTITY(1,1) PRIMARY KEY,
		repository_id BIGINT NOT NULL FOREIGN KEY REFERENCES repositories(id) ON DELETE CASCADE,
		user_id BIGINT NOT NULL FOREIGN KEY REFERENCES users(id) ON DELETE CASCADE,
		role NVARCHAR(50) NOT NULL,
		created_at DATETIME DEFAULT GETDATE(),
		UNIQUE(repository_id, user_id)
	);

	IF NOT EXISTS (SELECT * FROM sysobjects WHERE name='issues' AND xtype='U')
	CREATE TABLE issues (
		id BIGINT IDENTITY(1,1) PRIMARY KEY,
		repository_id BIGINT NOT NULL FOREIGN KEY REFERENCES repositories(id) ON DELETE CASCADE,
		title NVARCHAR(255) NOT NULL,
		description NVARCHAR(MAX),
		author_id BIGINT NOT NULL FOREIGN KEY REFERENCES users(id),
		assignee_id BIGINT FOREIGN KEY REFERENCES users(id),
		status NVARCHAR(50) DEFAULT 'open',
		priority NVARCHAR(50) DEFAULT 'medium',
		labels NVARCHAR(MAX),
		created_at DATETIME DEFAULT GETDATE(),
		updated_at DATETIME DEFAULT GETDATE(),
		closed_at DATETIME NULL
	);

	IF NOT EXISTS (SELECT * FROM sysobjects WHERE name='issue_comments' AND xtype='U')
	CREATE TABLE issue_comments (
		id BIGINT IDENTITY(1,1) PRIMARY KEY,
		issue_id BIGINT NOT NULL FOREIGN KEY REFERENCES issues(id) ON DELETE CASCADE,
		author_id BIGINT NOT NULL FOREIGN KEY REFERENCES users(id),
		content NVARCHAR(MAX) NOT NULL,
		created_at DATETIME DEFAULT GETDATE(),
		updated_at DATETIME DEFAULT GETDATE()
	);

	IF NOT EXISTS (SELECT * FROM sysobjects WHERE name='ci_jobs' AND xtype='U')
	CREATE TABLE ci_jobs (
		id BIGINT IDENTITY(1,1) PRIMARY KEY,
		repository_id BIGINT NOT NULL FOREIGN KEY REFERENCES repositories(id) ON DELETE CASCADE,
		ref NVARCHAR(255) NOT NULL,
		commit_sha NVARCHAR(64) NOT NULL,
		status NVARCHAR(50) DEFAULT 'pending',
		config NVARCHAR(MAX) NOT NULL,
		started_at DATETIME NULL,
		finished_at DATETIME NULL,
		created_at DATETIME DEFAULT GETDATE()
	);

	IF NOT EXISTS (SELECT * FROM sysobjects WHERE name='ci_job_logs' AND xtype='U')
	CREATE TABLE ci_job_logs (
		id BIGINT IDENTITY(1,1) PRIMARY KEY,
		job_id BIGINT NOT NULL FOREIGN KEY REFERENCES ci_jobs(id) ON DELETE CASCADE,
		content NVARCHAR(MAX) NOT NULL,
		created_at DATETIME DEFAULT GETDATE()
	);

	IF NOT EXISTS (SELECT * FROM sysobjects WHERE name='ssh_keys' AND xtype='U')
	CREATE TABLE ssh_keys (
		id BIGINT IDENTITY(1,1) PRIMARY KEY,
		user_id BIGINT NOT NULL FOREIGN KEY REFERENCES users(id) ON DELETE CASCADE,
		title NVARCHAR(255) NOT NULL,
		key NVARCHAR(MAX) NOT NULL,
		fingerprint NVARCHAR(255) UNIQUE NOT NULL,
		created_at DATETIME DEFAULT GETDATE()
	);

	IF NOT EXISTS (SELECT * FROM sysobjects WHERE name='access_tokens' AND xtype='U')
	CREATE TABLE access_tokens (
		id BIGINT IDENTITY(1,1) PRIMARY KEY,
		user_id BIGINT NOT NULL FOREIGN KEY REFERENCES users(id) ON DELETE CASCADE,
		token NVARCHAR(255) UNIQUE NOT NULL,
		name NVARCHAR(255) NOT NULL,
		expires_at DATETIME NULL,
		created_at DATETIME DEFAULT GETDATE()
	);

	IF NOT EXISTS (SELECT * FROM sys.indexes WHERE name='idx_repos_owner')
	CREATE INDEX idx_repos_owner ON repositories(owner_id);

	IF NOT EXISTS (SELECT * FROM sys.indexes WHERE name='idx_issues_repo')
	CREATE INDEX idx_issues_repo ON issues(repository_id);

	IF NOT EXISTS (SELECT * FROM sys.indexes WHERE name='idx_issues_status')
	CREATE INDEX idx_issues_status ON issues(status);

	IF NOT EXISTS (SELECT * FROM sys.indexes WHERE name='idx_ci_jobs_repo')
	CREATE INDEX idx_ci_jobs_repo ON ci_jobs(repository_id);

	IF NOT EXISTS (SELECT * FROM sys.indexes WHERE name='idx_ci_jobs_status')
	CREATE INDEX idx_ci_jobs_status ON ci_jobs(status);
	`

	_, err := r.db.ExecContext(ctx, schema)
	return err
}
