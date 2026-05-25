package model

import "time"

type PaymentOrder struct {
	ID            string `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	UserID        uint   `gorm:"not null;index" json:"user_id"`
	CoinPackageID string `gorm:"type:uuid;not null;index" json:"coin_package_id"`

	OrderCode string `gorm:"uniqueIndex;not null" json:"order_code"`
	Provider  string `gorm:"not null;default:sepay" json:"provider"`

	AmountVND  int `gorm:"not null" json:"amount_vnd"`
	CoinAmount int `gorm:"not null" json:"coin_amount"`
	BonusCoin  int `gorm:"default:0" json:"bonus_coin"`

	Status                string     `gorm:"not null;default:pending;index" json:"status"`
	ProviderTransactionID *string    `gorm:"index" json:"provider_transaction_id"`
	PaidAt                *time.Time `json:"paid_at"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

const (
	PaymentStatusPending = "pending"
	PaymentStatusPaid    = "paid"
	PaymentStatusFailed  = "failed"
	PaymentStatusExpired = "expired"
	PaymentProviderSePay = "sepay"
)

type CreateTopupOrderRequest struct {
	CoinPackageID string `json:"coin_package_id" binding:"required"`
}

type CreateTopupOrderResponse struct {
	OrderID    string `json:"order_id"`
	OrderCode  string `json:"order_code"`
	AmountVND  int    `json:"amount_vnd"`
	CoinAmount int    `json:"coin_amount"`
	BonusCoin  int    `json:"bonus_coin"`

	// tạm thời chưa tích hợp SePay thì trả payment info trước
	PaymentDescription string `json:"payment_description"`
}
