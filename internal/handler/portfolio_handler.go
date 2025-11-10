package handler
import (
	"net/http"
	"strconv"
	"github.com/gin-gonic/gin"
	"github.com/Sibunnayak/stocky-assignment/internal/service"
)
// PortfolioHandler handles GET /portfolio/:userId
func PortfolioHandler(c *gin.Context) {
	userID, _ := strconv.ParseInt(c.Param("userId"), 10, 64)
	data, err := service.GetPortfolio(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch portfolio"})
		return
	}
	c.JSON(http.StatusOK, data)
}