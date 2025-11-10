package handler

import "github.com/gin-gonic/gin"


func AdminRoutes(rg *gin.RouterGroup) {
	rg.POST("/reward", RewardHandler)
	rg.GET("/user", GetUserHandler)
	rg.GET("/users", ListUsersHandler)	
}


func RegisterUserRoutes(rg *gin.RouterGroup) {
	rg.POST("/register", RegisterHandler)
	rg.POST("/login", LoginHandler)
}

// RegisterStockRoutes registers stock-related routes
func RegisterStockRoutes(rg *gin.RouterGroup) {
	rg.GET("/stocks/indian", GetAllIndianStocks)
}

// RegisterSharedRoutes registers routes accessible by both admin and user
func RegisterSharedRoutes(rg *gin.RouterGroup) {
	rg.GET("/today-stocks/:userId", TodayRewardsHandler)
	rg.GET("/historical-inr/:userId", HistoricalINRHandler)
	rg.GET("/stats/:userId", StatsHandler)
	rg.GET("/portfolio/:userId", PortfolioHandler)
}
