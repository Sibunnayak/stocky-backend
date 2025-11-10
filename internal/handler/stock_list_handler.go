package handler

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
	"strings"
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

var stockLogger, _ = zap.NewProduction()
var stockSugar = stockLogger.Sugar()

// FMPStock represents the stock structure from FMP API
type FMPStock struct {
	Symbol           string `json:"symbol"`
	Name             string `json:"name"`
	Currency         string `json:"currency"`
	Exchange         string `json:"exchange"`
	ExchangeFullName string `json:"exchangeFullName"`
}

// GetAllIndianStocks returns NSE/BSE listed stocks based on query params
// query params: ?exchange=NSE|BSE&query=T&limit=50
func GetAllIndianStocks(c *gin.Context) {
	apiKey := os.Getenv("FMP_API_KEY")
	if apiKey == "" {
		stockSugar.Error("FMP_API_KEY is not set in environment variables")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "API key not configured"})
		return
	}

	// Read query params
	query := c.DefaultQuery("query", "T")
	exchange := strings.ToUpper(c.DefaultQuery("exchange", "NSE"))
	limitStr := c.DefaultQuery("limit", "50")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 50
	}

	// Validate exchange
	if exchange != "NSE" && exchange != "BSE" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Exchange must be NSE or BSE"})
		return
	}

	url := fmt.Sprintf("https://financialmodelingprep.com/stable/search-symbol?query=%s&exchange=%s&limit=%d&apikey=%s", query, exchange, limit, apiKey)

	resp, err := http.Get(url)
	if err != nil {
		stockSugar.Errorw("Failed to fetch stock list", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch stocks"})
		return
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		stockSugar.Errorw("Failed to read response body", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read API response"})
		return
	}

	var stocks []FMPStock
	if err := json.Unmarshal(body, &stocks); err != nil {
		stockSugar.Errorw("Failed to unmarshal response", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to parse API response"})
		return
	}

	// Filter only NSE/BSE stocks (safety check)
	var indianStocks []FMPStock
	for _, s := range stocks {
		if (exchange == "NSE" && strings.HasSuffix(s.Symbol, ".NS")) ||
			(exchange == "BSE" && strings.HasSuffix(s.Symbol, ".BO")) {
			indianStocks = append(indianStocks, s)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"count":  len(indianStocks),
		"stocks": indianStocks,
	})
}

