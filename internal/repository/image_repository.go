package repository

import (
	"gorm.io/gorm"

	"blog-forge/internal/model"
)

type ImageRepository struct {
	db *gorm.DB
}

func NewImageRepository(db *gorm.DB) *ImageRepository {
	return &ImageRepository{db: db}
}

func (r *ImageRepository) CreateImageRequestWithImages(
	imageRequest *model.ImageRequest,
	images []model.Image,
) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(imageRequest).Error; err != nil {
			return err
		}

		for i := range images {
			images[i].RequestID = imageRequest.ID
		}

		if len(images) > 0 {
			if err := tx.Create(&images).Error; err != nil {
				return err
			}
		}

		return nil
	})
}
