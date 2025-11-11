package service

import (
	"github.com/Sibunnayak/stocky-assignment/internal/data"
	"github.com/sirupsen/logrus"
)

var logger *logrus.Logger

func SetLogger(l *logrus.Logger) {
	logger = l
}
func GetPortfolio(userID int64) (interface{}, error) {
	portfolio, err := data.GetUserPortfolioById(userID)
	if err != nil {
		logger.WithFields(logrus.Fields{
			"user_id": userID,
			"error":   err,
		}).Error("Failed to get portfolio")
		return nil, err
	}
	logger.WithField("user_id", userID).Info("Successfully fetched portfolio")
	return portfolio, nil
}
