package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gitdock/gitdock/internal/auth"
	"github.com/gitdock/gitdock/internal/config"
	"github.com/gitdock/gitdock/internal/repository"
)

// NewRouter creates a new HTTP router
func NewRouter(cfg *config.Config, repo repository.Repository) *gin.Engine {
	// Set Gin to release mode for production
	gin.SetMode(gin.ReleaseMode)

	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(corsMiddleware())

	// Auth service
	authService := auth.NewService(cfg.JWT.Secret, cfg.JWT.ExpirationHours)

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// API v1
	v1 := router.Group("/api/v1")
	{
		// Public routes (no auth required)
		public := v1.Group("")
		{
			public.POST("/auth/register", registerHandler(repo, authService))
			public.POST("/auth/login", loginHandler(repo, authService))
		}

		// Protected routes (auth required)
		protected := v1.Group("")
		protected.Use(authMiddleware(authService))
		{
			// User routes
			users := protected.Group("/users")
			{
				users.GET("/me", getCurrentUserHandler(repo))
				users.PUT("/me", updateCurrentUserHandler(repo))
				users.GET("", listUsersHandler(repo))
				users.GET("/:id", getUserHandler(repo))
			}

			// Repository routes
			repos := protected.Group("/repositories")
			{
				repos.POST("", createRepositoryHandler(repo, cfg))
				repos.GET("", listRepositoriesHandler(repo))
				repos.GET("/:id", getRepositoryHandler(repo))
				repos.PUT("/:id", updateRepositoryHandler(repo))
				repos.DELETE("/:id", deleteRepositoryHandler(repo))

				// Repository members
				repos.GET("/:id/members", getRepositoryMembersHandler(repo))
				repos.POST("/:id/members", addRepositoryMemberHandler(repo))
				repos.DELETE("/:id/members/:user_id", removeRepositoryMemberHandler(repo))

				// Repository branches
				repos.GET("/:id/branches", listBranchesHandler(repo, cfg))
				repos.POST("/:id/branches", createBranchHandler(repo, cfg))
				repos.DELETE("/:id/branches/:name", deleteBranchHandler(repo, cfg))

				// Repository commits
				repos.GET("/:id/commits", listCommitsHandler(repo, cfg))
			}

			// Issue routes
			issues := protected.Group("/issues")
			{
				issues.POST("", createIssueHandler(repo))
				issues.GET("/:id", getIssueHandler(repo))
				issues.PUT("/:id", updateIssueHandler(repo))
				issues.DELETE("/:id", deleteIssueHandler(repo))
				issues.GET("/repository/:repo_id", listIssuesByRepositoryHandler(repo))

				// Issue comments
				issues.GET("/:id/comments", getIssueCommentsHandler(repo))
				issues.POST("/:id/comments", createIssueCommentHandler(repo))
			}

			// CI/CD routes
			ci := protected.Group("/ci")
			{
				ci.POST("/jobs", createCIJobHandler(repo))
				ci.GET("/jobs/:id", getCIJobHandler(repo))
				ci.GET("/jobs/:id/logs", getCIJobLogsHandler(repo))
				ci.GET("/repository/:repo_id/jobs", listCIJobsByRepositoryHandler(repo))
			}
		}
	}

	return router
}

// CORS middleware
func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusOK)
			return
		}

		c.Next()
	}
}

// Auth middleware
func authMiddleware(authService *auth.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := c.GetHeader("Authorization")
		if tokenString == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "authorization header required"})
			c.Abort()
			return
		}

		// Remove "Bearer " prefix if present
		if len(tokenString) > 7 && tokenString[:7] == "Bearer " {
			tokenString = tokenString[7:]
		}

		claims, err := authService.ValidateToken(tokenString)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			c.Abort()
			return
		}

		// Store user info in context
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("is_admin", claims.IsAdmin)

		c.Next()
	}
}
