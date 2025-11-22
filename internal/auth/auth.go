package auth

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/gitdock/gitdock/internal/models"
	"golang.org/x/crypto/bcrypt"
)

// Claims represents JWT claims
type Claims struct {
	UserID   int64  `json:"user_id"`
	Username string `json:"username"`
	IsAdmin  bool   `json:"is_admin"`
	jwt.RegisteredClaims
}

// Service handles authentication operations
type Service struct {
	secret          []byte
	expirationHours int
}

// NewService creates a new auth service
func NewService(secret string, expirationHours int) *Service {
	return &Service{
		secret:          []byte(secret),
		expirationHours: expirationHours,
	}
}

// HashPassword hashes a password using bcrypt
func (s *Service) HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// ComparePassword compares a password with a hash
func (s *Service) ComparePassword(hashedPassword, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
}

// GenerateToken generates a JWT token for a user
func (s *Service) GenerateToken(user *models.User) (string, error) {
	claims := Claims{
		UserID:   user.ID,
		Username: user.Username,
		IsAdmin:  user.IsAdmin,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(s.expirationHours) * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.secret)
}

// ValidateToken validates a JWT token and returns claims
func (s *Service) ValidateToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("invalid signing method")
		}
		return s.secret, nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("invalid token")
}

// CanAccess checks if a user has access to a repository with required role
func CanAccess(userRole, requiredRole models.Role) bool {
	roleHierarchy := map[models.Role]int{
		models.RoleGuest:      1,
		models.RoleDeveloper:  2,
		models.RoleMaintainer: 3,
		models.RoleOwner:      4,
	}

	userLevel, userExists := roleHierarchy[userRole]
	requiredLevel, reqExists := roleHierarchy[requiredRole]

	if !userExists || !reqExists {
		return false
	}

	return userLevel >= requiredLevel
}

// RequiredRoleForAction returns the minimum role required for an action
func RequiredRoleForAction(action string) models.Role {
	actionRoles := map[string]models.Role{
		"read":          models.RoleGuest,
		"clone":         models.RoleGuest,
		"push":          models.RoleDeveloper,
		"create_branch": models.RoleDeveloper,
		"delete_branch": models.RoleMaintainer,
		"manage_users":  models.RoleOwner,
		"delete_repo":   models.RoleOwner,
	}

	if role, ok := actionRoles[action]; ok {
		return role
	}
	return models.RoleMaintainer // Default to maintainer
}
