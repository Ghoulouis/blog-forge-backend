package repository

import (
	"blog-forge/internal/model"

	"gorm.io/gorm"
)

type CoinRepository struct {
	db *gorm.DB
}

func NewCoinRepository(db *gorm.DB) *CoinRepository {
	return &CoinRepository{db: db}
}

func (r *CoinRepository) ListActivePackages() ([]model.CoinPackage, error) {
	var packages []model.CoinPackage

	err := r.db.
		Where("is_active = ?", true).
		Order("price_vnd ASC").
		Find(&packages).Error

	return packages, err
}

func (r *CoinRepository) GetPackageByID(packageID string) (*model.CoinPackage, error) {
	var pkg model.CoinPackage

	err := r.db.Where("id = ?", packageID).First(&pkg).Error
	if err != nil {
		return nil, err
	}
	return &pkg, nil
}

func (r *CoinRepository) CreateWalletIfNotExists(userID uint) (*model.Wallet, error) {
	var wallet model.Wallet

	err := r.db.FirstOrCreate(
		&wallet,
		model.Wallet{UserID: userID},
	).Error

	if err != nil {
		return nil, err
	}

	return &wallet, nil
}

func (r *CoinRepository) GetWalletByUserID(userID string) (*model.Wallet, error) {
	var wallet model.Wallet

	err := r.db.Where("user_id = ?", userID).First(&wallet).Error
	if err != nil {
		return nil, err
	}

	return &wallet, nil
}
