package service

import (
	"github.com/Sibunnayak/stocky-assignment/db"
	"github.com/Sibunnayak/stocky-assignment/internal/data"
	"github.com/Sibunnayak/stocky-assignment/internal/helper"
	"github.com/Sibunnayak/stocky-assignment/model"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

func GiveRewardToUser(userID int64, stockSymbol string, quantity float64, rewardType string) error {
	logger.WithFields(logrus.Fields{
		"user_id":  userID,
		"symbol":   stockSymbol,
		"quantity": quantity,
	}).Info("Starting GiveRewardToUser")

	return db.DB.Transaction(func(tx *gorm.DB) error {
		// Fetch current stock price
		price, err := helper.GetStockPrice(stockSymbol)
		if err != nil {
			logger.WithFields(logrus.Fields{
				"symbol": stockSymbol,
				"error":  err,
			}).Error("Failed to fetch stock price")
			return err
		}
		logger.WithFields(logrus.Fields{
			"symbol": stockSymbol,
			"price":  price,
		}).Info("Fetched stock price")

		// Create reward
		reward := model.Reward{
			UserID:        userID,
			StockSymbol:   stockSymbol,
			Quantity:      quantity,
			PricePerShare: price,
			RewardType:    rewardType,
		}
		if err := data.CreateReward(&reward); err != nil {
			logger.WithError(err).Error("Failed to create reward")
			return err
		}
		logger.WithField("reward_id", reward.ID).Info("Reward created successfully")

		// Ledger entries
		ledgerEntries := []model.LedgerEntry{
			{UserID: userID, RewardID: &reward.ID, EntryType: "stocky_purchase", AccountType: "debit", AmountINR: quantity * price, StockSymbol: &stockSymbol, Quantity: &quantity},
			{UserID: userID, RewardID: &reward.ID, EntryType: "brokerage_fee", AccountType: "debit", AmountINR: (quantity * price) * 0.001},
			{UserID: userID, RewardID: &reward.ID, EntryType: "stt", AccountType: "debit", AmountINR: (quantity * price) * 0.00025},
			{UserID: userID, RewardID: &reward.ID, EntryType: "reward_to_user", AccountType: "credit", AmountINR: quantity * price, StockSymbol: &stockSymbol, Quantity: &quantity},
		}
		if err := data.CreateLedgerEntries(ledgerEntries); err != nil {
			logger.WithError(err).Error("Failed to create ledger entries")
			return err
		}
		logger.WithField("count", len(ledgerEntries)).Info("Ledger entries created successfully")

		// Update portfolio
		portfolio, err := data.GetUserPortfolio(userID, stockSymbol)
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				portfolio = &model.UserPortfolio{
					UserID:        userID,
					StockSymbol:   stockSymbol,
					TotalQuantity: quantity,
					CurrentPrice:  price,
				}
				if err := data.CreateUserPortfolio(portfolio); err != nil {
					logger.WithError(err).Error("Failed to create user portfolio")
					return err
				}
				logger.WithFields(logrus.Fields{
					"user_id": userID,
					"symbol":  stockSymbol,
				}).Info("Portfolio created successfully")
			} else {
				logger.WithError(err).Error("Failed to fetch portfolio")
				return err
			}
		} else {
			portfolio.TotalQuantity += quantity
			portfolio.CurrentPrice = price
			if err := data.UpdateUserPortfolio(portfolio); err != nil {
				logger.WithError(err).Error("Failed to update portfolio")
				return err
			}
			logger.WithFields(logrus.Fields{
				"user_id":        userID,
				"symbol":         stockSymbol,
				"total_quantity": portfolio.TotalQuantity,
			}).Info("Portfolio updated successfully")
		}

		logger.WithFields(logrus.Fields{
			"user_id": userID,
			"symbol":  stockSymbol,
		}).Info("Reward process completed successfully")

		return nil
	})
}

func GetTodayRewards(userID int64) (interface{}, error) {
	rewards, err := data.GetRewardsToday(userID)
	if err != nil {
		logger.WithFields(logrus.Fields{
			"user_id": userID,
			"error":   err,
		}).Error("Failed to get today's rewards")
		return nil, err
	}
	return rewards, nil
}

func GetHistoricalINR(userID int64) (interface{}, error) {
	history, err := data.GetHistoricalINR(userID)
	if err != nil {
		logger.WithFields(logrus.Fields{
			"user_id": userID,
			"error":   err,
		}).Error("Failed to get historical INR")
		return nil, err
	}
	return history, nil
}

func GetUserStats(userID int64) (interface{}, error) {
	shares, totalINR, err := data.GetStats(userID)
	if err != nil {
		logger.WithFields(logrus.Fields{
			"user_id": userID,
			"error":   err,
		}).Error("Failed to get user stats")
		return nil, err
	}
	return map[string]interface{}{
		"total_shares_today":    shares,
		"current_portfolio_inr": totalINR,
	}, nil
}
