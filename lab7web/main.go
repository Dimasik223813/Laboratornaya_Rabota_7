package main

import (
	"context"
	"log"
	"time"

	"goapp/config"
	"goapp/database"
	"goapp/handlers"
	"goapp/middleware"
	"goapp/repository"
	"goapp/services"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: No .env file found")
	}

	// MongoDB connection
	mongoClient, err := database.ConnectMongo(config.MongoURI())
	if err != nil {
		log.Fatal("Failed to connect to MongoDB:", err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		mongoClient.Disconnect(ctx)
	}()

	db := mongoClient.Database(config.DatabaseName())
	log.Println("MongoDB connected")

	// Create indexes
	if err := database.CreateIndexes(db); err != nil {
		log.Printf("Warning: %v", err)
	}

	// Redis cache
	cacheService := services.NewCacheService(
		config.RedisHost(),
		config.RedisPort(),
		config.RedisPassword(),
		config.RedisDB(),
		config.RedisTTL(),
	)
	defer cacheService.Close()

	// MinIO service
	minioService, err := services.NewMinioService(
		config.MinIOEndpoint(),
		config.MinIOAccessKey(),
		config.MinIOSecretKey(),
		config.MinIOBucket(),
		config.MinIOUseSSL(),
	)
	if err != nil {
		log.Fatal("Failed to connect to MinIO:", err)
	}
	log.Println("MinIO connected")

	// Repositories
	userRepo := repository.NewUserRepo(db)
	tokenRepo := repository.NewTokenRepo(db)
	articleRepo := repository.NewArticleRepo(db)
	fileRepo := repository.NewFileRepo(db)

	// Services
	authService := services.NewAuthService(userRepo, tokenRepo, cacheService)
	articleService := services.NewArticleService(articleRepo, cacheService)

	// Handlers
	fileHandler := handlers.NewFileHandler(fileRepo, userRepo, minioService, cacheService)
	profileHandler := handlers.NewProfileHandler(userRepo, fileRepo, cacheService, minioService)

	// Gin router
	router := gin.Default()

	// CORS
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// Публичные маршруты
	router.POST("/auth/register", handlers.RegisterHandler(userRepo, cacheService))
	router.POST("/auth/login", handlers.LoginHandler(authService))
	router.POST("/auth/refresh", handlers.RefreshHandler(authService))
	router.GET("/auth/oauth/:provider", handlers.OAuthStartHandler())
	router.GET("/auth/oauth/:provider/callback", handlers.OAuthCallbackHandler(authService))

	// Защищенные маршруты
	authorized := router.Group("/")
	authorized.Use(middleware.AuthMiddleware(authService))
	{
		// Auth
		authorized.GET("/auth/whoami", handlers.WhoAmIHandler(userRepo, cacheService))
		authorized.POST("/auth/logout", handlers.LogoutHandler(authService))
		authorized.POST("/auth/logout-all", handlers.LogoutAllHandler(authService))

		// Profile
		authorized.GET("/profile", profileHandler.GetProfile)
		authorized.POST("/profile", profileHandler.UpdateProfile)

		// Files
		authorized.POST("/files", fileHandler.UploadFile)
		authorized.GET("/files", fileHandler.GetUserFiles)
		authorized.GET("/files/:fileId", fileHandler.DownloadFile)
		authorized.DELETE("/files/:fileId", fileHandler.DeleteFile)

		// Articles
		authorized.POST("/api/articles", handlers.CreateArticleHandler(articleService))
		authorized.GET("/api/articles", handlers.GetArticlesHandler(articleService))
		authorized.GET("/api/articles/:id", handlers.GetArticleByIDHandler(articleService))
		authorized.PUT("/api/articles/:id", handlers.UpdateArticleHandler(articleService))
		authorized.DELETE("/api/articles/:id", handlers.DeleteArticleHandler(articleService))
	}

	log.Println("Server starting on :8080")
	log.Println("MinIO Console: http://localhost:9001")
	if err := router.Run(":8080"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
