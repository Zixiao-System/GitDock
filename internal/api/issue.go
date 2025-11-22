package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/gitdock/gitdock/internal/models"
	"github.com/gitdock/gitdock/internal/repository"
)

type CreateIssueRequest struct {
	RepositoryID int64    `json:"repository_id" binding:"required"`
	Title        string   `json:"title" binding:"required"`
	Description  string   `json:"description"`
	AssigneeID   *int64   `json:"assignee_id"`
	Priority     string   `json:"priority"`
	Labels       []string `json:"labels"`
}

func createIssueHandler(repo repository.Repository) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetInt64("user_id")

		var req CreateIssueRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if req.Priority == "" {
			req.Priority = "medium"
		}

		issue := &models.Issue{
			RepositoryID: req.RepositoryID,
			Title:        req.Title,
			Description:  req.Description,
			AuthorID:     userID,
			AssigneeID:   req.AssigneeID,
			Status:       "open",
			Priority:     req.Priority,
			Labels:       req.Labels,
		}

		if err := repo.CreateIssue(c.Request.Context(), issue); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create issue"})
			return
		}

		c.JSON(http.StatusCreated, issue)
	}
}

func getIssueHandler(repo repository.Repository) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid issue id"})
			return
		}

		issue, err := repo.GetIssueByID(c.Request.Context(), id)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "issue not found"})
			return
		}

		c.JSON(http.StatusOK, issue)
	}
}

func updateIssueHandler(repo repository.Repository) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid issue id"})
			return
		}

		var req struct {
			Title       string   `json:"title"`
			Description string   `json:"description"`
			Status      string   `json:"status"`
			Priority    string   `json:"priority"`
			AssigneeID  *int64   `json:"assignee_id"`
			Labels      []string `json:"labels"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		issue, err := repo.GetIssueByID(c.Request.Context(), id)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "issue not found"})
			return
		}

		issue.Title = req.Title
		issue.Description = req.Description
		issue.Status = req.Status
		issue.Priority = req.Priority
		issue.AssigneeID = req.AssigneeID
		issue.Labels = req.Labels

		if err := repo.UpdateIssue(c.Request.Context(), issue); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update issue"})
			return
		}

		c.JSON(http.StatusOK, issue)
	}
}

func deleteIssueHandler(repo repository.Repository) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid issue id"})
			return
		}

		if err := repo.DeleteIssue(c.Request.Context(), id); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete issue"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "issue deleted"})
	}
}

func listIssuesByRepositoryHandler(repo repository.Repository) gin.HandlerFunc {
	return func(c *gin.Context) {
		repoID, err := strconv.ParseInt(c.Param("repo_id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid repository id"})
			return
		}

		status := c.DefaultQuery("status", "")
		limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
		offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

		issues, err := repo.ListIssuesByRepository(c.Request.Context(), repoID, status, limit, offset)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list issues"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"issues": issues, "limit": limit, "offset": offset})
	}
}

func createIssueCommentHandler(repo repository.Repository) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetInt64("user_id")
		issueID, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid issue id"})
			return
		}

		var req struct {
			Content string `json:"content" binding:"required"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		comment := &models.IssueComment{
			IssueID:  issueID,
			AuthorID: userID,
			Content:  req.Content,
		}

		if err := repo.CreateIssueComment(c.Request.Context(), comment); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create comment"})
			return
		}

		c.JSON(http.StatusCreated, comment)
	}
}

func getIssueCommentsHandler(repo repository.Repository) gin.HandlerFunc {
	return func(c *gin.Context) {
		issueID, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid issue id"})
			return
		}

		comments, err := repo.GetIssueComments(c.Request.Context(), issueID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get comments"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"comments": comments})
	}
}
