package main

import (
	"fmt"
	"log"

	"github.com/rizkyalamsyah_dev/library-golang/config"
	"github.com/rizkyalamsyah_dev/library-golang/internal/application/usecase"
	"github.com/rizkyalamsyah_dev/library-golang/internal/domain/auth"
	"github.com/rizkyalamsyah_dev/library-golang/internal/domain/category"
	"github.com/rizkyalamsyah_dev/library-golang/internal/infrastructure/database"
	httpRouter "github.com/rizkyalamsyah_dev/library-golang/internal/infrastructure/http"
	"github.com/rizkyalamsyah_dev/library-golang/internal/infrastructure/repository"
	"github.com/rizkyalamsyah_dev/library-golang/internal/interfaces/http/handler"
	"github.com/rizkyalamsyah_dev/library-golang/internal/interfaces/http/middleware"
	"github.com/rizkyalamsyah_dev/library-golang/pkg/jwt"
	"github.com/rizkyalamsyah_dev/library-golang/pkg/logger"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize logger
	logger.Init(logger.Config{
		Level:        cfg.Logger.Level,
		Format:       cfg.Logger.Format,
		Output:       cfg.Logger.Output,
		FilePath:     cfg.Logger.FilePath,
		ReportCaller: cfg.Logger.ReportCaller,
	})

	logger.Infof("🚀 Starting %s...", cfg.App.Name)
	logger.Infof("Environment: %s", cfg.App.Env)
	logger.Infof("Log Level: %s", cfg.Logger.Level)

	// Initialize database
	db, err := database.NewMySQL(cfg)
	if err != nil {
		logger.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()
	logger.Info("✅ Database connected successfully")

	// Initialize JWT service
	jwtService := jwt.NewJWTService(cfg.JWT.Secret, cfg.JWT.ExpireHours)

	// Initialize repositories
	authRepo := repository.NewAuthRepository(db)
	categoryRepo := category.NewMySQLRepository(db)

	// Initialize domain services
	authService := auth.NewService(authRepo)

	// Initialize use cases
	authUseCase := usecase.NewAuthUseCase(authService, jwtService)
	categoryUseCase := usecase.NewCategoryUseCase(categoryRepo)

	// Initialize handlers
	authHandler := handler.NewAuthHandler(authUseCase)
	categoryHandler := handler.NewCategoryHandler(categoryUseCase)

	// Initialize middleware
	authMiddleware := middleware.NewAuthMiddleware(jwtService)

	// Setup router
	router := httpRouter.NewRouter(authHandler, categoryHandler, authMiddleware)
	engine := router.Setup()

	// Start server
	addr := fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port)
	logger.Infof("✅ Server running on http://%s", addr)
	fmt.Println("📚 API Endpoints:")
	fmt.Println("   Auth:")
	fmt.Println("   POST   http://localhost:8080/api/auth/register")
	fmt.Println("   POST   http://localhost:8080/api/auth/login")
	fmt.Println("   GET    http://localhost:8080/api/auth/profile (Protected)")
	fmt.Println("")
	fmt.Println("   Categories:")
	fmt.Println("   GET    http://localhost:8080/api/categories (Public)")
	fmt.Println("   GET    http://localhost:8080/api/categories/:id (Public)")
	fmt.Println("   POST   http://localhost:8080/api/categories (Admin Only)")
	fmt.Println("   PUT    http://localhost:8080/api/categories/:id (Admin Only)")
	fmt.Println("   DELETE http://localhost:8080/api/categories/:id (Admin Only)")
	fmt.Println("")
	fmt.Println("   Health:")
	fmt.Println("   GET    http://localhost:8080/health")

	if err := engine.Run(addr); err != nil {
		logger.Fatalf("Failed to start server: %v", err)
	}
}
