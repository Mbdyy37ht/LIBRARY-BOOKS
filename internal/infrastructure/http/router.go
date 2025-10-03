package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rizkyalamsyah_dev/library-golang/internal/interfaces/http/handler"
	"github.com/rizkyalamsyah_dev/library-golang/internal/interfaces/http/middleware"
)

type Router struct {
	engine          *gin.Engine
	authHandler     *handler.AuthHandler
	categoryHandler *handler.CategoryHandler
	authMiddleware  *middleware.AuthMiddleware
}

func NewRouter(authHandler *handler.AuthHandler, categoryHandler *handler.CategoryHandler, authMiddleware *middleware.AuthMiddleware) *Router {
	// Set Gin mode
	gin.SetMode(gin.ReleaseMode) // Change to gin.DebugMode for development

	return &Router{
		engine:          gin.New(),
		authHandler:     authHandler,
		categoryHandler: categoryHandler,
		authMiddleware:  authMiddleware,
	}
}

func (r *Router) Setup() *gin.Engine {
	// Add custom logger middleware (replaces default gin.Logger)
	r.engine.Use(middleware.Logger())
	r.engine.Use(gin.Recovery())

	// Health check
	r.engine.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// API v1
	api := r.engine.Group("/api")

	// Auth routes (public)
	authRoutes := api.Group("/auth")
	{
		authRoutes.POST("/register", r.authHandler.Register)
		authRoutes.POST("/login", r.authHandler.Login)
	}

	// Protected routes (require authentication)
	protectedRoutes := api.Group("/auth")
	protectedRoutes.Use(r.authMiddleware.Authenticate())
	{
		protectedRoutes.GET("/profile", r.authHandler.GetProfile)
	}

	// Category routes (protected - only admin can create/update/delete)
	categoryRoutes := api.Group("/categories")
	{
		// Public routes - anyone can view categories
		categoryRoutes.GET("", r.categoryHandler.GetAll)
		categoryRoutes.GET("/:id", r.categoryHandler.GetByID)

		// Admin only routes
		adminCategoryRoutes := categoryRoutes.Group("")
		adminCategoryRoutes.Use(r.authMiddleware.Authenticate(), r.authMiddleware.RequireAdmin())
		{
			adminCategoryRoutes.POST("", r.categoryHandler.Create)
			adminCategoryRoutes.PUT("/:id", r.categoryHandler.Update)
			adminCategoryRoutes.DELETE("/:id", r.categoryHandler.Delete)
		}
	}

	return r.engine
}
