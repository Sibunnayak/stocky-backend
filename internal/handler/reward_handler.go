package handler

import (
	"net/http"
	"strconv"

	"github.com/Sibunnayak/stocky-assignment/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

var logger *logrus.Logger

func SetLogger(l *logrus.Logger) {
    logger = l
}


type RewardRequest struct {
	UserID      int64   `json:"user_id" binding:"required"`
	StockSymbol string  `json:"stock_symbol" binding:"required"`
	Quantity    float64 `json:"quantity" binding:"required"`
	RewardType  string  `json:"reward_type" binding:"required"`
}

func RewardHandler(c *gin.Context) {
	var req RewardRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.WithError(err).Warn("Invalid request payload")
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	logger.WithFields(logrus.Fields{
		"user_id": req.UserID,
		"stock":   req.StockSymbol,
		"qty":     req.Quantity,
	}).Info("Reward request received")

	// Call service to give reward
	if err := service.GiveRewardToUser(req.UserID, req.StockSymbol, req.Quantity, req.RewardType); err != nil {
		logger.WithError(err).WithFields(logrus.Fields{
			"user_id": req.UserID,
			"stock":   req.StockSymbol,
		}).Error("Failed to give reward")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to give reward: " + err.Error()})
		return
	}
	logger.WithFields(logrus.Fields{
		"user_id": req.UserID,
		"stock":   req.StockSymbol,
		"qty":     req.Quantity,
	}).Info("Reward successfully given")
	c.JSON(http.StatusOK, gin.H{
		"message":      "Reward successfully given",
		"user_id":      req.UserID,
		"stock_symbol": req.StockSymbol,
		"quantity":     req.Quantity,
	})
}

func TodayRewardsHandler(c *gin.Context) {
	userID, _ := strconv.ParseInt(c.Param("userId"), 10, 64)
	data, err := service.GetTodayRewards(userID)
	if err != nil {
		logger.WithError(err).WithField("user_id", userID).Error("Failed to fetch today's rewards")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch today's rewards"})
		return
	}
	logger.WithField("user_id", userID).Info("Today's rewards fetched")
	c.JSON(http.StatusOK, data)
}

func HistoricalINRHandler(c *gin.Context) {
	userID, _ := strconv.ParseInt(c.Param("userId"), 10, 64)
	data, err := service.GetHistoricalINR(userID)
	if err != nil {
		logger.WithError(err).WithField("user_id", userID).Error("Failed to fetch historical INR")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch historical INR"})
		return
	}
	logger.WithField("user_id", userID).Info("Historical INR data fetched")
	c.JSON(http.StatusOK, data)
}

func StatsHandler(c *gin.Context) {
	userID, _ := strconv.ParseInt(c.Param("userId"), 10, 64)
	data, err := service.GetUserStats(userID)
	if err != nil {
		logger.WithError(err).WithField("user_id", userID).Error("Failed to fetch user stats")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch stats"})
		return
	}
	logger.WithField("user_id", userID).Info("User stats fetched successfully")
	c.JSON(http.StatusOK, data)
}
