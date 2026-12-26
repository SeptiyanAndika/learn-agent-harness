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
	mule   = "A-5001" // a new personal account that suddenly gets many deposits
	shop   = "A-5002" // a shop with normal customers
	school = "A-5003" // many parents pay the same fee on the same day
)

// demo plays your payment system. It saves payments that happen now, and after each
// one it calls the app. Start the app with "auto" first.
func demo(ctx context.Context, db *sql.DB, which string) error {
	// The numbers go into the text, not into $1. Then each insert is one message, and
	// PGlite can share its only session with the app.
	exec := func(query string, args ...any) error {
		_, err := db.ExecContext(ctx, fmt.Sprintf(query, args...))
		return err
	}
	if err := exec(`INSERT INTO accounts VALUES
		('%s', 'personal', 'D-5001', now() - interval '3 days'),
		('%s', 'merchant', 'D-5002', '2023-02-10 09:00+00'),
		('%s', 'business', 'D-5003', now() - interval '60 days') ON CONFLICT DO NOTHING`, mule, shop, school); err != nil {
		return err
	}
	pay := func(account string, amount int, from string, minutesAgo int) error {
		if err := exec(`INSERT INTO transactions (acct_id, kind, amt, state, counterparty, occurred_at)
			VALUES ('%s', 'deposit', %d, 'settled', '%s', now() - interval '%d minutes')`, account, amount, from, minutesAgo); err != nil {
			return err
		}
		return tell(ctx, account)
	}
	if which == "school" {
		// Every time you run this, a month has passed: the old fees move back 30 days.
		if err := exec(`UPDATE transactions SET occurred_at = occurred_at - interval '30 days' WHERE acct_id = '%s'`, school); err != nil {
			return err
		}
		for i := range 12 {
			if err := pay(school, 350, fmt.Sprint("PARENT-", i+1), max(0, 9-i)); err != nil {
				return err
			}
			log.Printf("school fee %d of 12: %s", i+1, school)
			time.Sleep(time.Second)
		}
		return nil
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
	log.Print("open http://localhost:8080/#/sessions and do not click anything. The money leaves in 90 seconds")
	time.Sleep(90 * time.Second)
	if err := exec(`INSERT INTO transactions (acct_id, kind, amt, state, counterparty, occurred_at)
		VALUES ('%s', 'withdrawal', 6700, 'settled', 'B-555', now())`, mule); err != nil {
		return err
	}
	log.Printf("6700 left %s", mule)
	return tell(ctx, mule)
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
