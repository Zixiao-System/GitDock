package repository

import (
	"context"

	"github.com/gitdock/gitdock/internal/models"
)

// Repository defines the interface for data access
type Repository interface {
	// User operations
	UserRepository
	// Repository operations
	RepoRepository
	// Issue operations
	IssueRepository
	// CI operations
	CIRepository
	// Close database connection
	Close() error
}

// UserRepository defines user-related operations
type UserRepository interface {
	CreateUser(ctx context.Context, user *models.User) error
	GetUserByID(ctx context.Context, id int64) (*models.User, error)
	GetUserByUsername(ctx context.Context, username string) (*models.User, error)
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
	UpdateUser(ctx context.Context, user *models.User) error
	DeleteUser(ctx context.Context, id int64) error
	ListUsers(ctx context.Context, limit, offset int) ([]*models.User, error)

	// SSH Key operations
	CreateSSHKey(ctx context.Context, key *models.SSHKey) error
	GetSSHKeysByUserID(ctx context.Context, userID int64) ([]*models.SSHKey, error)
	DeleteSSHKey(ctx context.Context, id int64) error

	// Access Token operations
	CreateAccessToken(ctx context.Context, token *models.AccessToken) error
	GetAccessToken(ctx context.Context, token string) (*models.AccessToken, error)
	DeleteAccessToken(ctx context.Context, id int64) error
}

// RepoRepository defines repository-related operations
type RepoRepository interface {
	CreateRepository(ctx context.Context, repo *models.Repository) error
	GetRepositoryByID(ctx context.Context, id int64) (*models.Repository, error)
	GetRepositoryByOwnerAndName(ctx context.Context, ownerID int64, name string) (*models.Repository, error)
	UpdateRepository(ctx context.Context, repo *models.Repository) error
	DeleteRepository(ctx context.Context, id int64) error
	ListRepositoriesByOwner(ctx context.Context, ownerID int64, limit, offset int) ([]*models.Repository, error)
	ListPublicRepositories(ctx context.Context, limit, offset int) ([]*models.Repository, error)

	// Repository Member operations
	AddRepositoryMember(ctx context.Context, member *models.RepositoryMember) error
	GetRepositoryMembers(ctx context.Context, repoID int64) ([]*models.RepositoryMember, error)
	GetUserRepositoryRole(ctx context.Context, repoID, userID int64) (*models.Role, error)
	UpdateRepositoryMemberRole(ctx context.Context, repoID, userID int64, role models.Role) error
	RemoveRepositoryMember(ctx context.Context, repoID, userID int64) error
}

// IssueRepository defines issue-related operations
type IssueRepository interface {
	CreateIssue(ctx context.Context, issue *models.Issue) error
	GetIssueByID(ctx context.Context, id int64) (*models.Issue, error)
	UpdateIssue(ctx context.Context, issue *models.Issue) error
	DeleteIssue(ctx context.Context, id int64) error
	ListIssuesByRepository(ctx context.Context, repoID int64, status string, limit, offset int) ([]*models.Issue, error)

	// Issue Comment operations
	CreateIssueComment(ctx context.Context, comment *models.IssueComment) error
	GetIssueComments(ctx context.Context, issueID int64) ([]*models.IssueComment, error)
	DeleteIssueComment(ctx context.Context, id int64) error
}

// CIRepository defines CI/CD-related operations
type CIRepository interface {
	CreateCIJob(ctx context.Context, job *models.CIJob) error
	GetCIJobByID(ctx context.Context, id int64) (*models.CIJob, error)
	UpdateCIJob(ctx context.Context, job *models.CIJob) error
	ListCIJobsByRepository(ctx context.Context, repoID int64, limit, offset int) ([]*models.CIJob, error)
	ListCIJobsByStatus(ctx context.Context, status string, limit int) ([]*models.CIJob, error)

	// CI Job Log operations
	CreateCIJobLog(ctx context.Context, log *models.CIJobLog) error
	GetCIJobLogs(ctx context.Context, jobID int64) ([]*models.CIJobLog, error)
}
