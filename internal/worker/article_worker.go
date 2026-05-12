package worker

import (
	"context"
	"encoding/json"
	"log"

	"blog-forge/internal/repository"
	"blog-forge/internal/service"
	"blog-forge/internal/task"

	"github.com/hibiken/asynq"
)

type ArticleWorker struct {
	ArticleRepo *repository.ArticleRepository
	AIService   *service.MockAIService
}

func NewArticleWorker(
	articleRepo *repository.ArticleRepository,
	aiService *service.MockAIService,
) *ArticleWorker {
	return &ArticleWorker{
		ArticleRepo: articleRepo,
		AIService:   aiService,
	}
}

func (w *ArticleWorker) ProcessGenerateArticle(
	ctx context.Context,
	t *asynq.Task,
) error {

	var payload task.GenerateArticlePayload

	err := json.Unmarshal(
		t.Payload(),
		&payload,
	)

	if err != nil {
		return err
	}

	log.Printf(
		"Generating article: %s",
		payload.Title,
	)

	article, err := w.ArticleRepo.FindByID(
		payload.ArticleID,
	)

	if err != nil {
		return err
	}

	content, excerpt, err := w.AIService.GenerateArticle(
		payload.Title,
	)

	if err != nil {
		article.Status = "failed"

		_ = w.ArticleRepo.Update(article)

		return err
	}

	article.Content = content
	article.Excerpt = excerpt
	article.Status = "published"

	err = w.ArticleRepo.Update(article)

	if err != nil {
		return err
	}

	log.Printf(
		"Article generated successfully: %d",
		article.ID,
	)

	return nil
}
