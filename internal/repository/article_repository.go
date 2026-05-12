package repository

import (
	"blog-forge/internal/model"

	"gorm.io/gorm"
)

type ArticleRepository struct {
	DB *gorm.DB
}

func NewArticleRepository(db *gorm.DB) *ArticleRepository {
	return &ArticleRepository{
		DB: db,
	}
}

func (r *ArticleRepository) Create(article *model.Article) error {
	return r.DB.Create(article).Error
}

func (r *ArticleRepository) FindAll() ([]model.Article, error) {
	var articles []model.Article

	err := r.DB.Order("id desc").Find(&articles).Error

	return articles, err
}

func (r *ArticleRepository) FindByID(id uint) (*model.Article, error) {
	var article model.Article

	err := r.DB.First(&article, id).Error

	if err != nil {
		return nil, err
	}

	return &article, nil
}

func (r *ArticleRepository) Delete(id uint) error {
	return r.DB.Delete(&model.Article{}, id).Error
}

func (r *ArticleRepository) Update(
	article *model.Article,
) error {
	return r.DB.Save(article).Error
}
