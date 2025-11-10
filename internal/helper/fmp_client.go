package helper

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
	"time"

	"go.uber.org/zap"
)

var logger, _ = zap.NewProduction()
var sugar = logger.Sugar()

type FMPQuote struct {
	Symbol string  `json:"symbol"`
	Price  float64 `json:"price"`
}

// GetStockPrice fetches stock price from FMP API
func GetStockPrice(symbol string) (float64, error) {
	apiKey := os.Getenv("FMP_API_KEY")
	url := fmt.Sprintf("https://financialmodelingprep.com/api/v3/quote/%s?apikey=%s", symbol, apiKey)

	client := http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		sugar.Errorw("Failed to fetch stock price", "symbol", symbol, "error", err)
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		sugar.Errorw("FMP API returned non-200", "symbol", symbol, "status", resp.StatusCode)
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
		sugar.Errorw("Failed to parse FMP response", "symbol", symbol, "error", err)
		return 0, err
	}

	if len(result) == 0 {
		return 0, fmt.Errorf("no data for symbol %s", symbol)
	}

	sugar.Infow("Fetched stock price", "symbol", symbol, "price", result[0].Price)
	return result[0].Price, nil
}
