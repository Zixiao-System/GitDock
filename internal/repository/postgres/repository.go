package postgres

import (
	"context"
	"fmt"

	"github.com/gitdock/gitdock/internal/models"
	"github.com/jackc/pgx/v5"
)

// CreateRepository creates a new repository
func (r *PostgresRepository) CreateRepository(ctx context.Context, repo *models.Repository) error {
	query := `
		INSERT INTO repositories (name, description, owner_id, is_private, default_branch, size)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at, updated_at
	`
	return r.pool.QueryRow(ctx, query,
		repo.Name, repo.Description, repo.OwnerID, repo.IsPrivate, repo.DefaultBranch, repo.Size,
	).Scan(&repo.ID, &repo.CreatedAt, &repo.UpdatedAt)
}

// GetRepositoryByID retrieves a repository by ID
func (r *PostgresRepository) GetRepositoryByID(ctx context.Context, id int64) (*models.Repository, error) {
	query := `
		SELECT id, name, description, owner_id, is_private, default_branch, size, created_at, updated_at
		FROM repositories WHERE id = $1
	`
	repo := &models.Repository{}
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&repo.ID, &repo.Name, &repo.Description, &repo.OwnerID,
		&repo.IsPrivate, &repo.DefaultBranch, &repo.Size,
		&repo.CreatedAt, &repo.UpdatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("repository not found")
	}
	return repo, err
}

// GetRepositoryByOwnerAndName retrieves a repository by owner and name
func (r *PostgresRepository) GetRepositoryByOwnerAndName(ctx context.Context, ownerID int64, name string) (*models.Repository, error) {
	query := `
		SELECT id, name, description, owner_id, is_private, default_branch, size, created_at, updated_at
		FROM repositories WHERE owner_id = $1 AND name = $2
	`
	repo := &models.Repository{}
	err := r.pool.QueryRow(ctx, query, ownerID, name).Scan(
		&repo.ID, &repo.Name, &repo.Description, &repo.OwnerID,
		&repo.IsPrivate, &repo.DefaultBranch, &repo.Size,
		&repo.CreatedAt, &repo.UpdatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("repository not found")
	}
	return repo, err
}

// UpdateRepository updates a repository
func (r *PostgresRepository) UpdateRepository(ctx context.Context, repo *models.Repository) error {
	query := `
		UPDATE repositories
		SET name = $1, description = $2, is_private = $3, default_branch = $4, size = $5, updated_at = CURRENT_TIMESTAMP
		WHERE id = $6
		RETURNING updated_at
	`
	return r.pool.QueryRow(ctx, query,
		repo.Name, repo.Description, repo.IsPrivate, repo.DefaultBranch, repo.Size, repo.ID,
	).Scan(&repo.UpdatedAt)
}

// DeleteRepository deletes a repository
func (r *PostgresRepository) DeleteRepository(ctx context.Context, id int64) error {
	query := `DELETE FROM repositories WHERE id = $1`
	_, err := r.pool.Exec(ctx, query, id)
	return err
}

// ListRepositoriesByOwner lists repositories by owner with pagination
func (r *PostgresRepository) ListRepositoriesByOwner(ctx context.Context, ownerID int64, limit, offset int) ([]*models.Repository, error) {
	query := `
		SELECT id, name, description, owner_id, is_private, default_branch, size, created_at, updated_at
		FROM repositories
		WHERE owner_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`
	rows, err := r.pool.Query(ctx, query, ownerID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanRepositories(rows)
}

// ListPublicRepositories lists public repositories with pagination
func (r *PostgresRepository) ListPublicRepositories(ctx context.Context, limit, offset int) ([]*models.Repository, error) {
	query := `
		SELECT id, name, description, owner_id, is_private, default_branch, size, created_at, updated_at
		FROM repositories
		WHERE is_private = false
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`
	rows, err := r.pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanRepositories(rows)
}

func (r *PostgresRepository) scanRepositories(rows pgx.Rows) ([]*models.Repository, error) {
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

// AddRepositoryMember adds a member to a repository
func (r *PostgresRepository) AddRepositoryMember(ctx context.Context, member *models.RepositoryMember) error {
	query := `
		INSERT INTO repository_members (repository_id, user_id, role)
		VALUES ($1, $2, $3)
		RETURNING id, created_at
	`
	return r.pool.QueryRow(ctx, query,
		member.RepositoryID, member.UserID, member.Role,
	).Scan(&member.ID, &member.CreatedAt)
}

// GetRepositoryMembers retrieves all members of a repository
func (r *PostgresRepository) GetRepositoryMembers(ctx context.Context, repoID int64) ([]*models.RepositoryMember, error) {
	query := `
		SELECT id, repository_id, user_id, role, created_at
		FROM repository_members
		WHERE repository_id = $1
		ORDER BY created_at ASC
	`
	rows, err := r.pool.Query(ctx, query, repoID)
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

// GetUserRepositoryRole retrieves a user's role in a repository
func (r *PostgresRepository) GetUserRepositoryRole(ctx context.Context, repoID, userID int64) (*models.Role, error) {
	query := `
		SELECT role FROM repository_members
		WHERE repository_id = $1 AND user_id = $2
	`
	var role models.Role
	err := r.pool.QueryRow(ctx, query, repoID, userID).Scan(&role)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &role, err
}

// UpdateRepositoryMemberRole updates a member's role
func (r *PostgresRepository) UpdateRepositoryMemberRole(ctx context.Context, repoID, userID int64, role models.Role) error {
	query := `
		UPDATE repository_members
		SET role = $1
		WHERE repository_id = $2 AND user_id = $3
	`
	_, err := r.pool.Exec(ctx, query, role, repoID, userID)
	return err
}

// RemoveRepositoryMember removes a member from a repository
func (r *PostgresRepository) RemoveRepositoryMember(ctx context.Context, repoID, userID int64) error {
	query := `DELETE FROM repository_members WHERE repository_id = $1 AND user_id = $2`
	_, err := r.pool.Exec(ctx, query, repoID, userID)
	return err
}
