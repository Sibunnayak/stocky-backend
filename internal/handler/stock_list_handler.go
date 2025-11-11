package handler

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type FMPStock struct {
	Symbol           string `json:"symbol"`
	Name             string `json:"name"`
	Currency         string `json:"currency"`
	Exchange         string `json:"exchange"`
	ExchangeFullName string `json:"exchangeFullName"`
}

func GetAllIndianStocks(c *gin.Context) {
	apiKey := os.Getenv("FMP_API_KEY")
	if apiKey == "" {
		logger.Error("FMP_API_KEY is not set in environment variables")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "API key not configured"})
		return
	}

	query := c.DefaultQuery("query", "T")
	exchange := strings.ToUpper(c.DefaultQuery("exchange", "NSE"))
	limitStr := c.DefaultQuery("limit", "50")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 50
	}

	if exchange != "NSE" && exchange != "BSE" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Exchange must be NSE or BSE"})
		return
	}

	url := fmt.Sprintf("https://financialmodelingprep.com/stable/search-symbol?query=%s&exchange=%s&limit=%d&apikey=%s", query, exchange, limit, apiKey)
	logger.WithFields(logrus.Fields{
		"query":    query,
		"exchange": exchange,
		"limit":    limit,
	}).Info("Fetching stock list from FMP API")
	resp, err := http.Get(url)
	if err != nil {
		logger.WithError(err).Error("Failed to fetch stock list from FMP API")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch stocks"})
		return
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		logger.WithError(err).Error("Failed to read response body from FMP API")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read API response"})
		return
	}

	var stocks []FMPStock
	if err := json.Unmarshal(body, &stocks); err != nil {
		logger.WithError(err).Error("Failed to unmarshal FMP API response")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to parse API response"})
		return
	}

	var indianStocks []FMPStock
	for _, s := range stocks {
		if (exchange == "NSE" && strings.HasSuffix(s.Symbol, ".NS")) ||
			(exchange == "BSE" && strings.HasSuffix(s.Symbol, ".BO")) {
			indianStocks = append(indianStocks, s)
		}
	}
	logger.WithFields(logrus.Fields{
		"exchange": exchange,
		"count":    len(indianStocks),
	}).Info("Fetched Indian stock list successfully")
	c.JSON(http.StatusOK, gin.H{
		"count":  len(indianStocks),
		"stocks": indianStocks,
	})
}
