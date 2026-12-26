package tools

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"time"
)

// outsidePrice asks Coinbase for the current BTC price in rupiah.
func outsidePrice(ctx context.Context, h HTTPTool) (string, error) {
	raw, err := h.get(ctx, map[string]string{"coin": "BTC", "currency": "IDR"})
	if err != nil {
		return "", err
	}
	var reply struct {
		Data struct{ Amount, Currency string }
	}
	if err := json.Unmarshal([]byte(raw), &reply); err != nil {
		return "", err
	}
	n, err := strconv.ParseFloat(reply.Data.Amount, 64)
	if err != nil || !(n > 0) || reply.Data.Currency != "IDR" {
		return "", fmt.Errorf("unexpected reply: %.200s", raw)
	}
	return reply.Data.Amount, nil
}

// SavePrices stores one outside price per minute. A failed minute stays empty,
// so the agent can see that the data is missing.
func SavePrices(ctx context.Context, db *sql.DB) error {
	for {
		price, err := outsidePrice(ctx, HTTPTools[0])
		if err == nil {
			_, err = db.ExecContext(ctx, `INSERT INTO market_prices (pair, price, source, at)
				VALUES ('BTC-IDR', $1, 'coinbase', date_trunc('minute', now()))`, price)
		}
		if err != nil {
			log.Print("price not saved: ", err)
		} else {
			log.Print("saved BTC-IDR ", price)
		}
		time.Sleep(time.Until(time.Now().Truncate(time.Minute).Add(time.Minute)))
	}
}
