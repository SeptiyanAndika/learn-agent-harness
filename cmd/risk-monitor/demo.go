package main

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"
)

const (
	mule = "A-5001" // a new personal account that suddenly gets many deposits
	shop = "A-5002" // a shop with normal customers
)

// demo plays your payment system. It saves payments that happen now, and after each
// one it calls the app. Start the app with "auto" first.
func demo(ctx context.Context, db *sql.DB) error {
	// The numbers go into the text, not into $1. Then each insert is one message, and
	// PGlite can share its only session with the app.
	exec := func(query string, args ...any) error {
		_, err := db.ExecContext(ctx, fmt.Sprintf(query, args...))
		return err
	}
	if err := exec(`INSERT INTO accounts VALUES
		('%s', 'personal', 'D-5001', now() - interval '3 days'),
		('%s', 'merchant', 'D-5002', '2023-02-10 09:00+00') ON CONFLICT DO NOTHING`, mule, shop); err != nil {
		return err
	}
	pay := func(account string, amount int, from string, minutesAgo int) error {
		if err := exec(`INSERT INTO transactions (acct_id, kind, amt, state, counterparty, occurred_at)
			VALUES ('%s', 'deposit', %d, 'settled', '%s', now() - interval '%d minutes')`, account, amount, from, minutesAgo); err != nil {
			return err
		}
		return tell(ctx, account)
	}
	const n = 14
	for i := range n {
		// The first deposits get an older time, so you do not have to wait 10 minutes.
		if err := pay(mule, 490, fmt.Sprint("S-5", i), max(0, 9-i)); err != nil {
			return err
		}
		if err := pay(shop, 12+i*2, fmt.Sprint("C-5", i), (n-1-i)*2); err != nil {
			return err
		}
		log.Printf("deposit %d of %d: %s and %s", i+1, n, mule, shop)
		time.Sleep(time.Second)
	}
	log.Print("done. Open http://localhost:8080/#/sessions and do not click anything")
	return nil
}

// tell is what your payment code does after it saves a payment.
func tell(ctx context.Context, account string) error {
	req, err := http.NewRequestWithContext(ctx, "POST", "http://localhost:8080/api/events", strings.NewReader(`{"account":"`+account+`"}`))
	if err != nil {
		return err
	}
	req.Header.Set("X-App", "payments")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("start the app first, with \"auto\": %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusAccepted {
		text, _ := io.ReadAll(io.LimitReader(resp.Body, 200))
		return fmt.Errorf("the app said %s: %s", resp.Status, strings.TrimSpace(string(text)))
	}
	return nil
}
