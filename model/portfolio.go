package model

import "time"

type UserPortfolio struct {
	ID           int64     `gorm:"primaryKey"`
	UserID       int64     `gorm:"index;not null"`
	StockSymbol  string    `gorm:"size:20;not null"`
	TotalQuantity float64  `gorm:"type:numeric(18,6);not null"`
	CurrentPrice  float64  `gorm:"type:numeric(18,4);not null;default:0"`
	TotalValueINR float64  `gorm:"type:numeric(18,4);generated always as (total_quantity * current_price) stored"`
	UpdatedAt     time.Time `gorm:"default:now()"`
}

func (UserPortfolio) TableName() string {
	return "user_portfolios"
}
