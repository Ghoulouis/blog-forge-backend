package model

import "time"

type CoinPackage struct {
	ID         string `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Code       string `gorm:"uniqueIndex;not null"`
	Name       string `gorm:"not null"`
	CoinAmount int    `gorm:"not null"`
	PriceVND   int    `gorm:"not null"`
	BonusCoin  int    `gorm:"default:0"`
	IsActive   bool   `gorm:"default:true"`
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type Wallet struct {
	ID        string `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	UserID    uint   `gorm:"uniqueIndex;not null" json:"user_id"`
	Balance   int    `gorm:"default:0" json:"balance"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

type WalletTransaction struct {
	ID            string  `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	WalletID      string  `gorm:"type:uuid;not null"`
	Type          string  `gorm:"not null"`
	Amount        int     `gorm:"not null"`
	BalanceBefore int     `gorm:"not null"`
	BalanceAfter  int     `gorm:"not null"`
	ReferenceID   *string `gorm:"type:uuid"`
	Note          string
	CreatedAt     time.Time
}
