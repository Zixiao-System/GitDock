package api

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/gitdock/gitdock/internal/config"
	"github.com/gitdock/gitdock/internal/models"
	"github.com/gitdock/gitdock/internal/repository"
	"github.com/gitdock/gitdock/pkg/gitcore"
)

type CreateRepositoryRequest struct {
	Name          string `json:"name" binding:"required"`
	Description   string `json:"description"`
	IsPrivate     bool   `json:"is_private"`
	DefaultBranch string `json:"default_branch"`
}

func createRepositoryHandler(repo repository.Repository, cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetInt64("user_id")

		var req CreateRepositoryRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if req.DefaultBranch == "" {
			req.DefaultBranch = "main"
		}

		// Check if repository already exists
		if existing, _ := repo.GetRepositoryByOwnerAndName(c.Request.Context(), userID, req.Name); existing != nil {
			c.JSON(http.StatusConflict, gin.H{"error": "repository already exists"})
			return
		}

		// Create repository record
		repository := &models.Repository{
			Name:          req.Name,
			Description:   req.Description,
			OwnerID:       userID,
			IsPrivate:     req.IsPrivate,
			DefaultBranch: req.DefaultBranch,
			Size:          0,
		}

		if err := repo.CreateRepository(c.Request.Context(), repository); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create repository"})
			return
		}

		// Create physical Git repository
		repoPath := filepath.Join(cfg.Git.RepoPath, fmt.Sprintf("%d", repository.ID))
		if err := os.MkdirAll(filepath.Dir(repoPath), 0755); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create repository directory"})
			return
		}

		gitRepo, err := gitcore.InitRepository(repoPath, true)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("failed to initialize git repository: %v", err)})
			return
		}
		gitRepo.Close()

		// Add creator as owner
		member := &models.RepositoryMember{
			RepositoryID: repository.ID,
			UserID:       userID,
			Role:         models.RoleOwner,
		}
		repo.AddRepositoryMember(c.Request.Context(), member)

		c.JSON(http.StatusCreated, repository)
	}
}

func listRepositoriesHandler(repo repository.Repository) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetInt64("user_id")
		limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
		offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

		repositories, err := repo.ListRepositoriesByOwner(c.Request.Context(), userID, limit, offset)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list repositories"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"repositories": repositories, "limit": limit, "offset": offset})
	}
}

func getRepositoryHandler(repo repository.Repository) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid repository id"})
			return
		}

		repository, err := repo.GetRepositoryByID(c.Request.Context(), id)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "repository not found"})
			return
		}

		c.JSON(http.StatusOK, repository)
	}
}

func updateRepositoryHandler(repo repository.Repository) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid repository id"})
			return
		}

		var req struct {
			Name          string `json:"name"`
			Description   string `json:"description"`
			IsPrivate     bool   `json:"is_private"`
			DefaultBranch string `json:"default_branch"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		repository, err := repo.GetRepositoryByID(c.Request.Context(), id)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "repository not found"})
			return
		}

		repository.Name = req.Name
		repository.Description = req.Description
		repository.IsPrivate = req.IsPrivate
		repository.DefaultBranch = req.DefaultBranch

		if err := repo.UpdateRepository(c.Request.Context(), repository); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update repository"})
			return
		}

		c.JSON(http.StatusOK, repository)
	}
}

func deleteRepositoryHandler(repo repository.Repository) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid repository id"})
			return
		}

		if err := repo.DeleteRepository(c.Request.Context(), id); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete repository"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "repository deleted"})
	}
}

func getRepositoryMembersHandler(repo repository.Repository) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid repository id"})
			return
		}

		members, err := repo.GetRepositoryMembers(c.Request.Context(), id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get members"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"members": members})
	}
}

func addRepositoryMemberHandler(repo repository.Repository) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid repository id"})
			return
		}

		var req struct {
			UserID int64       `json:"user_id" binding:"required"`
			Role   models.Role `json:"role" binding:"required"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		member := &models.RepositoryMember{
			RepositoryID: id,
			UserID:       req.UserID,
			Role:         req.Role,
		}

		if err := repo.AddRepositoryMember(c.Request.Context(), member); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to add member"})
			return
		}

		c.JSON(http.StatusCreated, member)
	}
}

func removeRepositoryMemberHandler(repo repository.Repository) gin.HandlerFunc {
	return func(c *gin.Context) {
		repoID, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid repository id"})
			return
		}

		userID, err := strconv.ParseInt(c.Param("user_id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
			return
		}

		if err := repo.RemoveRepositoryMember(c.Request.Context(), repoID, userID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to remove member"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "member removed"})
	}
}

// Git operations handlers
func listBranchesHandler(repo repository.Repository, cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid repository id"})
			return
		}

		repoPath := filepath.Join(cfg.Git.RepoPath, fmt.Sprintf("%d", id))
		gitRepo, err := gitcore.OpenRepository(repoPath)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to open repository"})
			return
		}
		defer gitRepo.Close()

		branches, err := gitRepo.ListBranches()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list branches"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"branches": branches})
	}
}

func createBranchHandler(repo repository.Repository, cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid repository id"})
			return
		}

		var req struct {
			Name   string `json:"name" binding:"required"`
			Target string `json:"target"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		repoPath := filepath.Join(cfg.Git.RepoPath, fmt.Sprintf("%d", id))
		gitRepo, err := gitcore.OpenRepository(repoPath)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to open repository"})
			return
		}
		defer gitRepo.Close()

		if err := gitRepo.CreateBranch(req.Name, req.Target); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create branch"})
			return
		}

		c.JSON(http.StatusCreated, gin.H{"message": "branch created"})
	}
}

func deleteBranchHandler(repo repository.Repository, cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid repository id"})
			return
		}

		name := c.Param("name")

		repoPath := filepath.Join(cfg.Git.RepoPath, fmt.Sprintf("%d", id))
		gitRepo, err := gitcore.OpenRepository(repoPath)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to open repository"})
			return
		}
		defer gitRepo.Close()

		if err := gitRepo.DeleteBranch(name); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete branch"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "branch deleted"})
	}
}

func listCommitsHandler(repo repository.Repository, cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid repository id"})
			return
		}

		ref := c.DefaultQuery("ref", "")
		limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

		repoPath := filepath.Join(cfg.Git.RepoPath, fmt.Sprintf("%d", id))
		gitRepo, err := gitcore.OpenRepository(repoPath)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to open repository"})
			return
		}
		defer gitRepo.Close()

		commits, err := gitRepo.ListCommits(ref, limit)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list commits"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"commits": commits})
	}
}
