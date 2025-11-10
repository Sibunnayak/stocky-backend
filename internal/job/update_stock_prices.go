package job

import (
	"os"
	"time"
	"sync"

	"github.com/Sibunnayak/stocky-assignment/db"
	"github.com/Sibunnayak/stocky-assignment/internal/helper"
	"github.com/Sibunnayak/stocky-assignment/model"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

var logger, _ = zap.NewProduction()
var sugar = logger.Sugar()

// StartStockPriceUpdater starts the cron job
func StartStockPriceUpdater() {
	interval := os.Getenv("CRON_INTERVAL")
	if interval == "" {
		interval = "1h"
	}

	d, err := time.ParseDuration(interval)
	if err != nil {
		sugar.Errorw("Invalid CRON_INTERVAL, using 1h", "error", err)
		d = time.Hour
	}

	sugar.Infow("Starting stock price updater cron job", "interval", d)

	ticker := time.NewTicker(d)
	go func() {
		for range ticker.C {
			err := UpdateAllUserPortfolios()
			if err != nil {
				sugar.Errorw("Failed to update portfolios", "error", err)
			} else {
				sugar.Infow("All user portfolios updated successfully")
			}
		}
	}()
}

// UpdateAllUserPortfolios fetches all user portfolios and updates prices efficiently
func UpdateAllUserPortfolios() error {
	var portfolios []model.UserPortfolio
	if err := db.DB.Find(&portfolios).Error; err != nil {
		return err
	}

	sugar.Infow("Fetched portfolios", "count", len(portfolios))

	// Map to track unique stock symbols
	stockSymbols := make(map[string]struct{})
	for _, p := range portfolios {
		stockSymbols[p.StockSymbol] = struct{}{}
	}

	// Fetch stock prices concurrently for unique symbols
	type stockPrice struct {
		symbol string
		price  float64
		err    error
	}
	ch := make(chan stockPrice)
	var wg sync.WaitGroup
	concurrency := 5
	sem := make(chan struct{}, concurrency)

	for symbol := range stockSymbols {
		wg.Add(1)
		sem <- struct{}{}
		go func(sym string) {
			defer wg.Done()
			defer func() { <-sem }()
			price, err := helper.GetStockPrice(sym)
			ch <- stockPrice{symbol: sym, price: price, err: err}
		}(symbol)
	}

	// Close channel once all prices fetched
	go func() {
		wg.Wait()
		close(ch)
	}()

	// Collect results
	priceMap := make(map[string]float64)
	for sp := range ch {
		if sp.err != nil {
			sugar.Errorw("Failed to fetch price for symbol", "symbol", sp.symbol, "error", sp.err)
			continue
		}
		priceMap[sp.symbol] = sp.price
		sugar.Infow("Fetched price for symbol", "symbol", sp.symbol, "price", sp.price)
	}

	// Update all portfolios
	for i := range portfolios {
		price, ok := priceMap[portfolios[i].StockSymbol]
		if !ok {
			sugar.Warnw("Skipping portfolio update, price missing", "user_id", portfolios[i].UserID, "symbol", portfolios[i].StockSymbol)
			continue
		}

		err := db.DB.Transaction(func(tx *gorm.DB) error {
			portfolios[i].CurrentPrice = price
			return tx.Save(&portfolios[i]).Error
		})
		if err != nil {
			sugar.Errorw("Failed to update portfolio", "user_id", portfolios[i].UserID, "symbol", portfolios[i].StockSymbol, "error", err)
		} else {
			sugar.Infow("Portfolio updated", "user_id", portfolios[i].UserID, "symbol", portfolios[i].StockSymbol, "price", price, "total_value", portfolios[i].TotalValueINR)
		}
	}

	return nil
}
