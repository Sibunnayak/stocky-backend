package data

import (
	"time"

	"github.com/Sibunnayak/stocky-assignment/db"
	"github.com/Sibunnayak/stocky-assignment/model"
)

// CreateReward inserts a new reward record
func CreateReward(reward *model.Reward) error {
	return db.DB.Create(reward).Error
}

// GetRewardsToday fetches all rewards for a user for today
func GetRewardsToday(userID int64) ([]model.Reward, error) {
	var rewards []model.Reward
	today := time.Now().Truncate(24 * time.Hour)
	tomorrow := today.Add(24 * time.Hour)
	if err := db.DB.Where("user_id = ? AND rewarded_at >= ? AND rewarded_at < ?", userID, today, tomorrow).Find(&rewards).Error; err != nil {
		return nil, err
	}
	return rewards, nil
}

// GetHistoricalINR fetches daily INR value for all past rewards (up to yesterday)
func GetHistoricalINR(userID int64) ([]struct {
	Date     time.Time
	TotalINR float64
}, error) {
	var result []struct {
		Date     time.Time
		TotalINR float64
	}
	if err := db.DB.Model(&model.Reward{}).
		Select("date_trunc('day', rewarded_at) as date, sum(quantity * price_per_share) as total_inr").
		Where("user_id = ? AND rewarded_at < ?", userID, time.Now().Truncate(24*time.Hour)).
		Group("date").
		Order("date").
		Scan(&result).Error; err != nil {
		return nil, err
	}
	return result, nil
}

// GetStats fetches total shares today by symbol + portfolio value
func GetStats(userID int64) (map[string]float64, float64, error) {
	// Total shares today by symbol
	var rewards []struct {
		StockSymbol string
		TotalQty    float64
	}
	today := time.Now().Truncate(24 * time.Hour)
	tomorrow := today.Add(24 * time.Hour)
	if err := db.DB.Model(&model.Reward{}).
		Select("stock_symbol, sum(quantity) as total_qty").
		Where("user_id = ? AND rewarded_at >= ? AND rewarded_at < ?", userID, today, tomorrow).
		Group("stock_symbol").
		Scan(&rewards).Error; err != nil {
		return nil, 0, err
	}
	totalShares := make(map[string]float64)
	for _, r := range rewards {
		totalShares[r.StockSymbol] = r.TotalQty
	}

	// Current portfolio INR value
	var totalINR float64
	if err := db.DB.Model(&model.UserPortfolio{}).
		Select("sum(total_quantity * current_price)").
		Where("user_id = ?", userID).
		Scan(&totalINR).Error; err != nil {
		return nil, 0, err
	}

	return totalShares, totalINR, nil
}

