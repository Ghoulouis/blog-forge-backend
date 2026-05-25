package repository

import (
	"blog-forge/internal/model"

	"gorm.io/gorm"
)

type PaymentRepository struct {
	db *gorm.DB
}

func NewPaymentRepository(db *gorm.DB) *PaymentRepository {
	return &PaymentRepository{db: db}
}

func (r *PaymentRepository) Create(order *model.PaymentOrder) error {

	err := r.db.Create(order).Error
	if err != nil {
		return err
	}
	return nil
}
