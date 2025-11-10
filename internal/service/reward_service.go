package service

import (
	"github.com/Sibunnayak/stocky-assignment/internal/data"
	"github.com/Sibunnayak/stocky-assignment/internal/helper"
	"github.com/Sibunnayak/stocky-assignment/model"
	"github.com/Sibunnayak/stocky-assignment/db"
	"gorm.io/gorm"
	"go.uber.org/zap"
)

var logger, _ = zap.NewProduction()
var sugar = logger.Sugar()

func GiveRewardToUser(userID int64, stockSymbol string, quantity float64, rewardType string) error {
	sugar.Infow("Starting GiveRewardToUser", "user_id", userID, "stock", stockSymbol, "quantity", quantity)

	return db.DB.Transaction(func(tx *gorm.DB) error {
		// 1️⃣ Fetch current stock price
		price, err := helper.GetStockPrice(stockSymbol)
		if err != nil {
			sugar.Errorw("Failed to fetch stock price", "symbol", stockSymbol, "error", err)
			return err
		}
		sugar.Infow("Fetched stock price", "symbol", stockSymbol, "price", price)

		// 2️⃣ Create reward
		reward := model.Reward{
			UserID:       userID,
			StockSymbol:  stockSymbol,
			Quantity:     quantity,
			PricePerShare: price,
			RewardType:   rewardType,
		}
		if err := data.CreateReward(&reward); err != nil {
			sugar.Errorw("Failed to create reward", "error", err)
			return err
		}
		sugar.Infow("Reward created", "reward_id", reward.ID)

		// 3️⃣ Ledger entries
		ledgerEntries := []model.LedgerEntry{
			{UserID: userID, RewardID: &reward.ID, EntryType: "stocky_purchase", AccountType: "debit", AmountINR: quantity * price, StockSymbol: &stockSymbol, Quantity: &quantity},
			{UserID: userID, RewardID: &reward.ID, EntryType: "brokerage_fee", AccountType: "debit", AmountINR: (quantity*price)*0.001},
			{UserID: userID, RewardID: &reward.ID, EntryType: "stt", AccountType: "debit", AmountINR: (quantity*price)*0.00025},
			{UserID: userID, RewardID: &reward.ID, EntryType: "reward_to_user", AccountType: "credit", AmountINR: quantity*price, StockSymbol: &stockSymbol, Quantity: &quantity},
		}
		if err := data.CreateLedgerEntries(ledgerEntries); err != nil {
			sugar.Errorw("Failed to create ledger entries", "error", err)
			return err
		}
		sugar.Infow("Ledger entries created", "count", len(ledgerEntries))

		// 4️⃣ Update portfolio
		portfolio, err := data.GetUserPortfolio(userID, stockSymbol)
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				portfolio = &model.UserPortfolio{
					UserID:      userID,
					StockSymbol: stockSymbol,
					TotalQuantity: quantity,
					CurrentPrice:  price,
				}
				if err := data.CreateUserPortfolio(portfolio); err != nil {
					sugar.Errorw("Failed to create user portfolio", "error", err)
					return err
				}
				sugar.Infow("Portfolio created", "user_id", userID, "stock", stockSymbol)
			} else {
				sugar.Errorw("Failed to fetch portfolio", "error", err)
				return err
			}
		} else {
			portfolio.TotalQuantity += quantity
			portfolio.CurrentPrice = price
			if err := data.UpdateUserPortfolio(portfolio); err != nil {
				sugar.Errorw("Failed to update portfolio", "error", err)
				return err
			}
			sugar.Infow("Portfolio updated", "user_id", userID, "stock", stockSymbol, "total_quantity", portfolio.TotalQuantity)
		}

		sugar.Infow("Reward process completed successfully", "user_id", userID, "stock", stockSymbol)
		return nil
	})
}

func GetTodayRewards(userID int64) (interface{}, error) {
	rewards, err := data.GetRewardsToday(userID)
	if err != nil {
		sugar.Errorw("Failed to get today's rewards", "user_id", userID, "error", err)
		return nil, err
	}
	return rewards, nil
}

func GetHistoricalINR(userID int64) (interface{}, error) {
	history, err := data.GetHistoricalINR(userID)
	if err != nil {
		sugar.Errorw("Failed to get historical INR", "user_id", userID, "error", err)
		return nil, err
	}
	return history, nil
}

func GetUserStats(userID int64) (interface{}, error) {
	shares, totalINR, err := data.GetStats(userID)
	if err != nil {
		sugar.Errorw("Failed to get stats", "user_id", userID, "error", err)
		return nil, err
	}
	return map[string]interface{}{
		"total_shares_today": shares,
		"current_portfolio_inr": totalINR,
	}, nil
}