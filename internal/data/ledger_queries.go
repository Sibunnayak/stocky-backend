package data

import (
	"github.com/Sibunnayak/stocky-assignment/db"
	"github.com/Sibunnayak/stocky-assignment/model"
)

// CreateLedgerEntry inserts a ledger entry
func CreateLedgerEntry(entry *model.LedgerEntry) error {
	return db.DB.Create(entry).Error
}

// CreateLedgerEntries inserts multiple ledger entries
func CreateLedgerEntries(entries []model.LedgerEntry) error {
	return db.DB.Create(&entries).Error
}
