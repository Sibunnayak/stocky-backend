package service

import (
	"github.com/Sibunnayak/stocky-assignment/internal/data"
)


func GetPortfolio(userID int64) (interface{}, error) {
	portfolio, err := data.GetUserPortfolioById(userID)
	if err != nil {
		sugar.Errorw("Failed to get portfolio", "user_id", userID, "error", err)
		return nil, err
	}
	return portfolio, nil
}
