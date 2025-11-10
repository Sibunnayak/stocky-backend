package model

import "time"

type LedgerEntry struct {
	ID         int64     `gorm:"primaryKey"`
	RewardID   *int64    `gorm:"index"`
	UserID     int64     `gorm:"index"`
	EntryType  string    `gorm:"size:30;not null"`
	AccountType string   `gorm:"size:10;not null"` // debit or credit
	AmountINR  float64   `gorm:"type:numeric(18,4);not null"`
	StockSymbol *string
	Quantity   *float64  `gorm:"type:numeric(18,6)"`
	CreatedAt  time.Time
}

func (LedgerEntry) TableName() string {
	return "ledger_entries"
}
