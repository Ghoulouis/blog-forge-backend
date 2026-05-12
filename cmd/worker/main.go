package main

import (
	"log"

	"blog-forge/internal/config"
	"blog-forge/internal/database"
	"blog-forge/internal/repository"
	"blog-forge/internal/service"
	"blog-forge/internal/task"
	"blog-forge/internal/worker"

	"github.com/hibiken/asynq"
)

func main() {

	cfg := config.LoadConfig()

	db := database.NewPostgres(cfg)

	articleRepo := repository.NewArticleRepository(db)

	aiService := service.NewMockAIService()

	articleWorker := worker.NewArticleWorker(
		articleRepo,
		aiService,
	)

	server := asynq.NewServer(
		asynq.RedisClientOpt{
			Addr: cfg.RedisAddr,
		},
		asynq.Config{
			Concurrency: 10,
		},
	)

	mux := asynq.NewServeMux()

	mux.HandleFunc(
		task.TypeGenerateArticle,
		articleWorker.ProcessGenerateArticle,
	)

	log.Println("Worker server started...")

	if err := server.Run(mux); err != nil {
		log.Fatal(err)
	}
}
