package postgres

import (
	"context"
	"fmt"

	"github.com/gitdock/gitdock/internal/models"
	"github.com/jackc/pgx/v5"
)

// CreateUser creates a new user
func (r *PostgresRepository) CreateUser(ctx context.Context, user *models.User) error {
	query := `
		INSERT INTO users (username, email, password_hash, full_name, is_active, is_admin)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at, updated_at
	`
	return r.pool.QueryRow(ctx, query,
		user.Username, user.Email, user.PasswordHash, user.FullName, user.IsActive, user.IsAdmin,
	).Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)
}

// GetUserByID retrieves a user by ID
func (r *PostgresRepository) GetUserByID(ctx context.Context, id int64) (*models.User, error) {
	query := `
		SELECT id, username, email, password_hash, full_name, is_active, is_admin, created_at, updated_at
		FROM users WHERE id = $1
	`
	user := &models.User{}
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&user.ID, &user.Username, &user.Email, &user.PasswordHash,
		&user.FullName, &user.IsActive, &user.IsAdmin,
		&user.CreatedAt, &user.UpdatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("user not found")
	}
	return user, err
}

// GetUserByUsername retrieves a user by username
func (r *PostgresRepository) GetUserByUsername(ctx context.Context, username string) (*models.User, error) {
	query := `
		SELECT id, username, email, password_hash, full_name, is_active, is_admin, created_at, updated_at
		FROM users WHERE username = $1
	`
	user := &models.User{}
	err := r.pool.QueryRow(ctx, query, username).Scan(
		&user.ID, &user.Username, &user.Email, &user.PasswordHash,
		&user.FullName, &user.IsActive, &user.IsAdmin,
		&user.CreatedAt, &user.UpdatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("user not found")
	}
	return user, err
}

// GetUserByEmail retrieves a user by email
func (r *PostgresRepository) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	query := `
		SELECT id, username, email, password_hash, full_name, is_active, is_admin, created_at, updated_at
		FROM users WHERE email = $1
	`
	user := &models.User{}
	err := r.pool.QueryRow(ctx, query, email).Scan(
		&user.ID, &user.Username, &user.Email, &user.PasswordHash,
		&user.FullName, &user.IsActive, &user.IsAdmin,
		&user.CreatedAt, &user.UpdatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("user not found")
	}
	return user, err
}

// UpdateUser updates a user
func (r *PostgresRepository) UpdateUser(ctx context.Context, user *models.User) error {
	query := `
		UPDATE users
		SET username = $1, email = $2, password_hash = $3, full_name = $4,
		    is_active = $5, is_admin = $6, updated_at = CURRENT_TIMESTAMP
		WHERE id = $7
		RETURNING updated_at
	`
	return r.pool.QueryRow(ctx, query,
		user.Username, user.Email, user.PasswordHash, user.FullName,
		user.IsActive, user.IsAdmin, user.ID,
	).Scan(&user.UpdatedAt)
}

// DeleteUser deletes a user
func (r *PostgresRepository) DeleteUser(ctx context.Context, id int64) error {
	query := `DELETE FROM users WHERE id = $1`
	_, err := r.pool.Exec(ctx, query, id)
	return err
}

// ListUsers lists users with pagination
func (r *PostgresRepository) ListUsers(ctx context.Context, limit, offset int) ([]*models.User, error) {
	query := `
		SELECT id, username, email, password_hash, full_name, is_active, is_admin, created_at, updated_at
		FROM users
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`
	rows, err := r.pool.Query(ctx, query, limit, offset)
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
func (r *PostgresRepository) CreateSSHKey(ctx context.Context, key *models.SSHKey) error {
	query := `
		INSERT INTO ssh_keys (user_id, title, key, fingerprint)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at
	`
	return r.pool.QueryRow(ctx, query,
		key.UserID, key.Title, key.Key, key.Fingerprint,
	).Scan(&key.ID, &key.CreatedAt)
}

// GetSSHKeysByUserID retrieves all SSH keys for a user
func (r *PostgresRepository) GetSSHKeysByUserID(ctx context.Context, userID int64) ([]*models.SSHKey, error) {
	query := `
		SELECT id, user_id, title, key, fingerprint, created_at
		FROM ssh_keys WHERE user_id = $1
		ORDER BY created_at DESC
	`
	rows, err := r.pool.Query(ctx, query, userID)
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
func (r *PostgresRepository) DeleteSSHKey(ctx context.Context, id int64) error {
	query := `DELETE FROM ssh_keys WHERE id = $1`
	_, err := r.pool.Exec(ctx, query, id)
	return err
}

// CreateAccessToken creates a new access token
func (r *PostgresRepository) CreateAccessToken(ctx context.Context, token *models.AccessToken) error {
	query := `
		INSERT INTO access_tokens (user_id, token, name, expires_at)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at
	`
	return r.pool.QueryRow(ctx, query,
		token.UserID, token.Token, token.Name, token.ExpiresAt,
	).Scan(&token.ID, &token.CreatedAt)
}

// GetAccessToken retrieves an access token
func (r *PostgresRepository) GetAccessToken(ctx context.Context, token string) (*models.AccessToken, error) {
	query := `
		SELECT id, user_id, token, name, expires_at, created_at
		FROM access_tokens WHERE token = $1
	`
	t := &models.AccessToken{}
	err := r.pool.QueryRow(ctx, query, token).Scan(
		&t.ID, &t.UserID, &t.Token, &t.Name, &t.ExpiresAt, &t.CreatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("token not found")
	}
	return t, err
}

// DeleteAccessToken deletes an access token
func (r *PostgresRepository) DeleteAccessToken(ctx context.Context, id int64) error {
	query := `DELETE FROM access_tokens WHERE id = $1`
	_, err := r.pool.Exec(ctx, query, id)
	return err
}
