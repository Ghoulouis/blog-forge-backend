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
	"blog-forge/internal/storage"

	"github.com/gin-gonic/gin"

	"github.com/gin-contrib/cors"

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

	// cors

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		AllowCredentials: true,
	}))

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

	// google oauth service
	googleAuthService := service.NewGoogleAuthService(userRepo, cfg.JWTSecret, cfg)
	googleAuthHandler := handler.NewGoogleAuthHandler(googleAuthService, cfg)

	auth := r.Group("/auth")
	{
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)

		auth.GET("/google/login", googleAuthHandler.Login)
		auth.GET("/google/callback", googleAuthHandler.Callback)
	}

	userHandler := handler.NewUserHandler()

	// Upload service

	r2Storage := storage.NewR2Storage(
		cfg.R2AccountID,
		cfg.R2AccessKeyID,
		cfg.R2SecretAccessKey,
		cfg.R2BucketName,
	)

	// image request service

	imageRepo := repository.NewImageRepository(db)
	imageRequestService := service.NewImageRequestService(imageRepo, r2Storage)
	imageRequestHandler := handler.NewImageRequestHandler(imageRequestService)

	uploadService := service.NewUploadService(r2Storage)
	uploadHandler := handler.NewUploadHandler(uploadService)

	// coin service
	coinRepo := repository.NewCoinRepository(db)
	coinService := service.NewCoinService(coinRepo)
	coinHandler := handler.NewCoinHandler(coinService)

	r.GET("/coin-packages", coinHandler.ListPackages)

	// payment service
	paymentRepo := repository.NewPaymentRepository(db)
	paymentService := service.NewPaymentService(paymentRepo, coinRepo)
	paymentHandler := handler.NewPaymentHandler(paymentService)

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
		authorized.POST("/uploads/presign", uploadHandler.CreatePresignedUploadURLs)
		authorized.POST("/image-requests", imageRequestHandler.CreateImageRequest)

		authorized.GET("/wallet/me", coinHandler.GetMyWallet)
		authorized.POST("/payment/topup", paymentHandler.CreateTopupOrder)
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
