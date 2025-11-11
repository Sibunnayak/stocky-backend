package helper

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
	"time"

	"github.com/sirupsen/logrus"
)

var logger *logrus.Logger

func SetLogger(l *logrus.Logger) {
	logger = l
}

type FMPQuote struct {
	Symbol string  `json:"symbol"`
	Price  float64 `json:"price"`
}

// GetStockPrice fetches stock price from FMP API
func GetStockPrice(symbol string) (float64, error) {
	apiKey := os.Getenv("FMP_API_KEY")
	url := fmt.Sprintf("https://financialmodelingprep.com/stable/profile?symbol=%s&apikey=%s", symbol, apiKey)

	client := http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		logger.WithFields(logrus.Fields{
			"symbol": symbol,
			"error":  err,
		}).Error("Failed to fetch stock price")
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		logger.WithFields(logrus.Fields{
			"symbol": symbol,
			"status": resp.StatusCode,
		}).Error("FMP API returned non-200 response")
		return 0, fmt.Errorf("FMP API status: %d", resp.StatusCode)
	}

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return 0, err
	}

	var result []struct {
		Symbol string  `json:"symbol"`
		Price  float64 `json:"price"`
	}
	err = json.Unmarshal(body, &result)
	if err != nil {
		logger.WithFields(logrus.Fields{
			"symbol": symbol,
			"error":  err,
		}).Error("Failed to parse FMP API response")
		return 0, err
	}

	if len(result) == 0 {
		logger.WithField("symbol", symbol).Warn("No data found for symbol")
		return 0, fmt.Errorf("no data for symbol %s", symbol)
	}

	logger.WithFields(logrus.Fields{
		"symbol": symbol,
		"price":  result[0].Price,
	}).Info("Fetched stock price successfully")
	return result[0].Price, nil
}
