package service

import (
	"blog-forge/internal/model"
	"blog-forge/internal/queue"
	"blog-forge/internal/repository"
	"blog-forge/internal/task"
	"blog-forge/pkg/utils"
)

type ArticleService struct {
	ArticleRepo  *repository.ArticleRepository
	ArticleQueue *queue.ArticleQueue
}

func NewArticleService(
	articleRepo *repository.ArticleRepository,
	articleQueue *queue.ArticleQueue,
) *ArticleService {
	return &ArticleService{
		ArticleRepo:  articleRepo,
		ArticleQueue: articleQueue,
	}
}

func (s *ArticleService) Create(
	userID uint,
	req *model.CreateArticleRequest,
) error {

	article := model.Article{
		UserID:  userID,
		Title:   req.Title,
		Slug:    utils.GenerateSlug(req.Title),
		Content: req.Content,
		Excerpt: req.Excerpt,
		Status:  "draft",
	}

	return s.ArticleRepo.Create(&article)
}

func (s *ArticleService) FindAll() ([]model.Article, error) {
	return s.ArticleRepo.FindAll()
}

func (s *ArticleService) FindByID(id uint) (*model.Article, error) {
	return s.ArticleRepo.FindByID(id)
}

func (s *ArticleService) Delete(
	id uint,
	userID uint,
) error {

	article, err := s.ArticleRepo.FindByID(id)

	if err != nil {
		return err
	}

	if article.UserID != userID {
		return model.ErrForbidden
	}

	return s.ArticleRepo.Delete(id)
}

func (s *ArticleService) Generate(
	userID uint,
	title string,
) error {

	article := model.Article{
		UserID: userID,
		Title:  title,
		Slug:   utils.GenerateSlug(title),
		Status: "processing",
	}

	err := s.ArticleRepo.Create(&article)

	if err != nil {
		return err
	}

	err = s.ArticleQueue.EnqueueGenerateArticle(
		task.GenerateArticlePayload{
			ArticleID: article.ID,
			Title:     article.Title,
		},
	)

	return err
}
