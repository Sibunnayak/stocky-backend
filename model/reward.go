package model

import "time"

type Reward struct {
	ID            int64     `gorm:"primaryKey"`
	UserID        int64     `gorm:"index;not null"`
	StockSymbol   string    `gorm:"size:20;not null"`
	Quantity      float64   `gorm:"type:numeric(18,6);not null"`
	PricePerShare float64   `gorm:"type:numeric(18,4);not null"`
	TotalValueINR float64   `gorm:"type:numeric(18,4);generated always as (quantity * price_per_share) stored"`
	RewardType    string    `gorm:"size:20;not null"`
	RewardedAt    time.Time `gorm:"default:now()"`
}

func (Reward) TableName() string {
	return "rewards"
}
