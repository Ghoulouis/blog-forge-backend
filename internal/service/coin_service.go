package service

import (
	"blog-forge/internal/model"
	"blog-forge/internal/repository"
)

type CoinService struct {
	coinRepo *repository.CoinRepository
}

func NewCoinService(coinRepo *repository.CoinRepository) *CoinService {
	return &CoinService{coinRepo: coinRepo}
}

func (s *CoinService) ListPackages() ([]model.CoinPackage, error) {
	return s.coinRepo.ListActivePackages()
}

func (s *CoinService) SetPackageByID(packageID string) (*model.Wallet, error) {
	// Implementation for setting package by ID
	return nil, nil
}

func (s *CoinService) GetOrCreateWallet(userID uint) (*model.Wallet, error) {
	return s.coinRepo.CreateWalletIfNotExists(userID)
}
