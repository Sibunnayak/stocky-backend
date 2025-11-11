package data

import (
	"github.com/Sibunnayak/stocky-assignment/db"
	"github.com/Sibunnayak/stocky-assignment/model"
)
// GetUserPortfolio fetches user's portfolio for a specific stock
func GetUserPortfolio(userID int64, stockSymbol string) (*model.UserPortfolio, error) {
	var portfolio model.UserPortfolio
	err := db.DB.Where("user_id = ? AND stock_symbol = ?", userID, stockSymbol).First(&portfolio).Error
	return &portfolio, err
}

// CreateUserPortfolio creates a new portfolio entry
func CreateUserPortfolio(portfolio *model.UserPortfolio) error {
	return db.DB.Create(portfolio).Error
}

// UpdateUserPortfolio updates an existing portfolio entry
func UpdateUserPortfolio(portfolio *model.UserPortfolio) error {
	return db.DB.Save(portfolio).Error
}

// GetUserPortfolioById fetches all portfolio entries for a user
func GetUserPortfolioById(userID int64) ([]model.UserPortfolio, error) {
	var portfolios []model.UserPortfolio
	if err := db.DB.Where("user_id = ?", userID).Find(&portfolios).Error; err != nil {
		return nil, err
	}
	return portfolios, nil
}