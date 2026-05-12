package main

import (
	"log"

	"blog-forge/internal/config"
	"blog-forge/internal/database"
	"blog-forge/internal/handler"
	"blog-forge/internal/middleware"
	"blog-forge/internal/queue"
	"blog-forge/internal/repository"
	"blog-forge/internal/service"

	"github.com/gin-gonic/gin"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "blog-forge/docs"
)

// @title AI Blog System API
// @version 1.0s
// @description AI SEO Blog Generation blog-forge
// @host localhost:8080
// @BasePath /

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Enter JWT token
func main() {
	cfg := config.LoadConfig()

	db := database.NewPostgres(cfg)

	redisClient := database.NewRedis(cfg)

	database.AutoMigrate(db)

	userRepo := repository.NewUserRepository(db)

	authService := service.NewAuthService(
		userRepo,
		cfg.JWTSecret,
	)

	authHandler := handler.NewAuthHandler(authService)

	r := gin.Default()

	articleRepo := repository.NewArticleRepository(db)

	asynqClient := queue.NewAsynqClient(
		cfg.RedisAddr,
	)

	articleQueue := queue.NewArticleQueue(
		asynqClient,
	)

	articleService := service.NewArticleService(
		articleRepo,
		articleQueue,
	)
	articleHandler := handler.NewArticleHandler(
		articleService,
	)

	r.GET("/articles", articleHandler.FindAll)
	r.GET("/articles/:id", articleHandler.FindByID)

	auth := r.Group("/auth")
	{
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
	}

	userHandler := handler.NewUserHandler()

	authorized := r.Group("/")

	authorized.Use(
		middleware.AuthMiddleware(cfg.JWTSecret),
	)

	{
		authorized.GET("/me", userHandler.Me)
		authorized.POST("/articles", articleHandler.Create)
		authorized.DELETE("/articles/:id", articleHandler.Delete)
		authorized.POST(
			"/articles/generate",
			articleHandler.Generate,
		)
	}

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "server running",
			"db":      db != nil,
			"redis":   redisClient != nil,
		})
	})

	log.Println("Server running on :" + cfg.AppPort)

	r.Run(":" + cfg.AppPort)
}
