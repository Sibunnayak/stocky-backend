package data

import (
	"github.com/Sibunnayak/stocky-assignment/db"
	"github.com/Sibunnayak/stocky-assignment/model"
)

func CreateLedgerEntry(entry *model.LedgerEntry) error {
	return db.DB.Create(entry).Error
}

func CreateLedgerEntries(entries []model.LedgerEntry) error {
	return db.DB.Create(&entries).Error
}
