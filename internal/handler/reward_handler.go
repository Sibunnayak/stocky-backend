package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/Sibunnayak/stocky-assignment/internal/service"
	"go.uber.org/zap"
)

// Zap logger instance
var logger, _ = zap.NewProduction()
var sugar = logger.Sugar()

type RewardRequest struct {
	UserID      int64   `json:"user_id" binding:"required"`
	StockSymbol string  `json:"stock_symbol" binding:"required"`
	Quantity    float64 `json:"quantity" binding:"required"`
	RewardType  string  `json:"reward_type" binding:"required"` // onboarding, referral, trading
}

// RewardHandler handles POST /reward
func RewardHandler(c *gin.Context) {
	var req RewardRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		sugar.Warnw("Invalid request payload", "error", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	sugar.Infow("Reward request received", "user_id", req.UserID, "stock", req.StockSymbol, "quantity", req.Quantity)

	// Call service to give reward
	if err := service.GiveRewardToUser(req.UserID, req.StockSymbol, req.Quantity, req.RewardType); err != nil {
		sugar.Errorw("Failed to give reward", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to give reward: " + err.Error()})
		return
	}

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
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch today's rewards"})
		return
	}
	c.JSON(http.StatusOK, data)
}

func HistoricalINRHandler(c *gin.Context) {
	userID, _ := strconv.ParseInt(c.Param("userId"), 10, 64)
	data, err := service.GetHistoricalINR(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch historical INR"})
		return
	}
	c.JSON(http.StatusOK, data)
}

func StatsHandler(c *gin.Context) {
	userID, _ := strconv.ParseInt(c.Param("userId"), 10, 64)
	data, err := service.GetUserStats(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch stats"})
		return
	}
	c.JSON(http.StatusOK, data)
}

