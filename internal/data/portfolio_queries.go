package data

import (
	"github.com/Sibunnayak/stocky-assignment/db"
	"github.com/Sibunnayak/stocky-assignment/model"
)

// GetUserPortfolio fetches a portfolio by user and stock
func GetUserPortfolio(userID int64, stockSymbol string) (*model.UserPortfolio, error) {
	var portfolio model.UserPortfolio
	err := db.DB.Where("user_id = ? AND stock_symbol = ?", userID, stockSymbol).First(&portfolio).Error
	return &portfolio, err
}

// CreateUserPortfolio inserts a new portfolio
func CreateUserPortfolio(portfolio *model.UserPortfolio) error {
	return db.DB.Create(portfolio).Error
}

// UpdateUserPortfolio updates an existing portfolio
func UpdateUserPortfolio(portfolio *model.UserPortfolio) error {
	return db.DB.Save(portfolio).Error
}

// GetUserPortfolio fetches user's holdings per stock
func GetUserPortfolioById(userID int64) ([]model.UserPortfolio, error) {
	var portfolios []model.UserPortfolio
	if err := db.DB.Where("user_id = ?", userID).Find(&portfolios).Error; err != nil {
		return nil, err
	}
	return portfolios, nil
}