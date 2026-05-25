package service

import (
	"blog-forge/internal/model"
	"blog-forge/internal/repository"
	"blog-forge/pkg/utils"
	"fmt"
	"strings"
	"time"
)

type PaymentService struct {
	coinRepo    *repository.CoinRepository
	paymentRepo *repository.PaymentRepository
}

func NewPaymentService(paymentRepo *repository.PaymentRepository, coinRepo *repository.CoinRepository) *PaymentService {
	return &PaymentService{
		paymentRepo: paymentRepo,
		coinRepo:    coinRepo,
	}
}

func (s *PaymentService) CreateTopupOrder(userID uint, packageID string) (*model.PaymentOrder, error) {
	pkg, err := s.coinRepo.GetPackageByID(packageID)
	if err != nil {
		return nil, err
	}

	order := &model.PaymentOrder{
		UserID:        userID,
		CoinPackageID: pkg.ID,
		OrderCode:     generateOrderCode(),
		Provider:      model.PaymentProviderSePay,
		AmountVND:     pkg.PriceVND,
		CoinAmount:    pkg.CoinAmount,
		BonusCoin:     pkg.BonusCoin,
		Status:        model.PaymentStatusPending,
	}

	if err := s.paymentRepo.Create(order); err != nil {
		return nil, err
	}

	return order, nil
}

func generateOrderCode() string {
	return fmt.Sprintf("MKX_%d_%s", time.Now().Unix(), strings.ToUpper(utils.RandomString(6)))
}
