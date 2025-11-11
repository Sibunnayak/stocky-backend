package job

import (
	"os"
	"time"
	"sync"

	"github.com/Sibunnayak/stocky-assignment/db"
	"github.com/Sibunnayak/stocky-assignment/internal/helper"
	"github.com/Sibunnayak/stocky-assignment/model"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

var logger *logrus.Logger

func SetLogger(l *logrus.Logger) {
    logger = l
}


// StartStockPriceUpdater starts the cron job
func StartStockPriceUpdater() {
	interval := os.Getenv("CRON_INTERVAL")
	if interval == "" {
		interval = "1h"
	}

	d, err := time.ParseDuration(interval)
	if err != nil {
		logger.WithError(err).Warn("Invalid CRON_INTERVAL format, using default 1h")
		d = time.Hour
	}

	logger.WithField("interval", d).Info("Starting stock price updater cron job")

	ticker := time.NewTicker(d)
	go func() {
		for range ticker.C {
			err := UpdateAllUserPortfolios()
			if err != nil {
				logger.WithError(err).Error("Failed to update user portfolios")
			} else {
				logger.Info("All user portfolios updated successfully")
			}
		}
	}()
}

// UpdateAllUserPortfolios fetches all user portfolios and updates prices efficiently
func UpdateAllUserPortfolios() error {
	var portfolios []model.UserPortfolio
	if err := db.DB.Find(&portfolios).Error; err != nil {
		logger.WithError(err).Error("Failed to fetch user portfolios from DB")
		return err
	}

	logger.WithField("count", len(portfolios)).Info("Fetched portfolios for update")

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
			logger.WithFields(logrus.Fields{
				"symbol": sp.symbol,
				"error":  sp.err,
			}).Error("Failed to fetch stock price")
			continue
		}
		priceMap[sp.symbol] = sp.price
		logger.WithFields(logrus.Fields{
			"symbol": sp.symbol,
			"price":  sp.price,
		}).Info("Fetched stock price successfully")
	}

	// Update all portfolios
	for i := range portfolios {
		price, ok := priceMap[portfolios[i].StockSymbol]
		if !ok {
			logger.WithFields(logrus.Fields{
				"user_id": portfolios[i].UserID,
				"symbol":  portfolios[i].StockSymbol,
			}).Warn("Skipping portfolio update — price missing")
			continue
		}

		err := db.DB.Transaction(func(tx *gorm.DB) error {
			portfolios[i].CurrentPrice = price
			return tx.Save(&portfolios[i]).Error
		})
		if err != nil {
			logger.WithFields(logrus.Fields{
				"user_id": portfolios[i].UserID,
				"symbol":  portfolios[i].StockSymbol,
				"error":   err,
			}).Error("Failed to update portfolio")
		} else {
			logger.WithFields(logrus.Fields{
				"user_id":     portfolios[i].UserID,
				"symbol":      portfolios[i].StockSymbol,
				"price":       price,
				"total_value": portfolios[i].TotalValueINR,
			}).Info("Portfolio updated successfully")
		}
	}

	return nil
}
