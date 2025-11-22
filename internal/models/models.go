package models

import "time"

// User represents a user in the system
type User struct {
	ID           int64     `json:"id"`
	Username     string    `json:"username"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	FullName     string    `json:"full_name"`
	IsActive     bool      `json:"is_active"`
	IsAdmin      bool      `json:"is_admin"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Repository represents a Git repository
type Repository struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	OwnerID     int64     `json:"owner_id"`
	IsPrivate   bool      `json:"is_private"`
	DefaultBranch string  `json:"default_branch"`
	Size        int64     `json:"size"` // in bytes
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Role represents user roles in RBAC
type Role string

const (
	RoleOwner      Role = "owner"
	RoleMaintainer Role = "maintainer"
	RoleDeveloper  Role = "developer"
	RoleGuest      Role = "guest"
)

// RepositoryMember represents repository access permissions
type RepositoryMember struct {
	ID           int64     `json:"id"`
	RepositoryID int64     `json:"repository_id"`
	UserID       int64     `json:"user_id"`
	Role         Role      `json:"role"`
	CreatedAt    time.Time `json:"created_at"`
}

// Issue represents a bug or task
type Issue struct {
	ID           int64      `json:"id"`
	RepositoryID int64      `json:"repository_id"`
	Title        string     `json:"title"`
	Description  string     `json:"description"`
	AuthorID     int64      `json:"author_id"`
	AssigneeID   *int64     `json:"assignee_id,omitempty"`
	Status       string     `json:"status"` // open, in_progress, closed
	Priority     string     `json:"priority"` // low, medium, high
	Labels       []string   `json:"labels"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	ClosedAt     *time.Time `json:"closed_at,omitempty"`
}

// IssueComment represents a comment on an issue
type IssueComment struct {
	ID        int64     `json:"id"`
	IssueID   int64     `json:"issue_id"`
	AuthorID  int64     `json:"author_id"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CIJob represents a CI/CD job
type CIJob struct {
	ID           int64      `json:"id"`
	RepositoryID int64      `json:"repository_id"`
	Ref          string     `json:"ref"` // branch or tag
	CommitSHA    string     `json:"commit_sha"`
	Status       string     `json:"status"` // pending, running, success, failed, canceled
	Config       string     `json:"config"` // YAML content
	StartedAt    *time.Time `json:"started_at,omitempty"`
	FinishedAt   *time.Time `json:"finished_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
}

// CIJobLog represents logs for a CI job
type CIJobLog struct {
	ID        int64     `json:"id"`
	JobID     int64     `json:"job_id"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

// SSHKey represents user's SSH public key
type SSHKey struct {
	ID          int64     `json:"id"`
	UserID      int64     `json:"user_id"`
	Title       string    `json:"title"`
	Key         string    `json:"key"`
	Fingerprint string    `json:"fingerprint"`
	CreatedAt   time.Time `json:"created_at"`
}

// AccessToken represents API access token
type AccessToken struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Token     string    `json:"token"`
	Name      string    `json:"name"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}
