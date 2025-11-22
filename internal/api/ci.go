package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/gitdock/gitdock/internal/models"
	"github.com/gitdock/gitdock/internal/repository"
)

type CreateCIJobRequest struct {
	RepositoryID int64  `json:"repository_id" binding:"required"`
	Ref          string `json:"ref" binding:"required"`
	CommitSHA    string `json:"commit_sha" binding:"required"`
	Config       string `json:"config" binding:"required"`
}

func createCIJobHandler(repo repository.Repository) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req CreateCIJobRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		job := &models.CIJob{
			RepositoryID: req.RepositoryID,
			Ref:          req.Ref,
			CommitSHA:    req.CommitSHA,
			Status:       "pending",
			Config:       req.Config,
		}

		if err := repo.CreateCIJob(c.Request.Context(), job); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create CI job"})
			return
		}

		c.JSON(http.StatusCreated, job)
	}
}

func getCIJobHandler(repo repository.Repository) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid job id"})
			return
		}

		job, err := repo.GetCIJobByID(c.Request.Context(), id)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "job not found"})
			return
		}

		c.JSON(http.StatusOK, job)
	}
}

func getCIJobLogsHandler(repo repository.Repository) gin.HandlerFunc {
	return func(c *gin.Context) {
		jobID, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid job id"})
			return
		}

		logs, err := repo.GetCIJobLogs(c.Request.Context(), jobID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get logs"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"logs": logs})
	}
}

func listCIJobsByRepositoryHandler(repo repository.Repository) gin.HandlerFunc {
	return func(c *gin.Context) {
		repoID, err := strconv.ParseInt(c.Param("repo_id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid repository id"})
			return
		}

		limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
		offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

		jobs, err := repo.ListCIJobsByRepository(c.Request.Context(), repoID, limit, offset)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list jobs"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"jobs": jobs, "limit": limit, "offset": offset})
	}
}
