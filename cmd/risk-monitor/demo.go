package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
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
	if size, ok := strings.CutPrefix(which, "many"); ok {
		n := 20
		if size = strings.TrimSpace(size); size != "" {
			var err error
			if n, err = strconv.Atoi(size); err != nil || n < 1 || n > 200 {
				return errors.New("write a number from 1 to 200, such as: demo many 60")
			}
		}
		return many(exec, n)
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

// many adds accounts with five different stories to the hour of the test data.
// Two of every five are fraud: the mules and the card testers. It wakes nobody, so you ask.
func many(exec func(string, ...any) error, count int) error {
	const start = "'2026-12-01 10:03+00'::timestamptz"
	for i := range count {
		id := fmt.Sprintf("A-6%03d", i+1)
		kind, opened := "personal", "2026-11-29 08:00+00"
		var rows string // columns: kind, amt, state, counterparty, occurred_at
		switch i % 5 {
		case 0: // FRAUD: a mule, the money leaves at once
			rows = fmt.Sprintf(`SELECT 'deposit', %d, 'settled', 'S-%s-'||n, %s + n * interval '1 minute' FROM generate_series(1,12) n
				UNION ALL SELECT 'withdrawal', %d, 'settled', 'B-%s', '2026-12-01 10:22+00'`, 400+i, id, start, 12*(400+i)-90, id)
		case 1: // innocent: a shop
			kind, opened = "merchant", "2023-04-02 09:00+00"
			rows = fmt.Sprintf(`SELECT 'deposit', 9 + n * 7 %% 40, 'settled', 'C-%s-'||n, %s + n * interval '2 minutes' FROM generate_series(1,16) n`, id, start)
		case 2: // FRAUD: tests stolen cards
			rows = fmt.Sprintf(`SELECT 'payment', 1, CASE WHEN n %% 7 = 0 THEN 'settled' ELSE 'declined' END, 'M-%s-'||n, %s + n * interval '15 seconds' FROM generate_series(1,24) n`, id, start)
		case 3: // innocent: a payroll, the same as last month
			kind, opened = "business", "2022-08-15 09:00+00"
			rows = fmt.Sprintf(`SELECT 'payment', 1500 + n, 'settled', 'E-%s-'||n, %s - m * interval '1 month' + n * interval '5 seconds' FROM generate_series(1,18) n, generate_series(0,1) m`, id, start)
		case 4: // innocent: a sports club, the same fee from the same members every month
			opened = "2021-03-10 09:00+00"
			rows = fmt.Sprintf(`SELECT 'deposit', 25, 'settled', 'MEMBER-%s-'||n, %s - m * interval '1 month' + n * interval '3 minutes' FROM generate_series(1,12) n, generate_series(0,3) m`, id, start)
		}
		if err := exec(`INSERT INTO accounts VALUES ('%s', '%s', 'D-%s', '%s')`, id, kind, id, opened); err != nil {
			return fmt.Errorf("%w (you can add them only once; restart the database to start again)", err)
		}
		if err := exec(`INSERT INTO transactions (acct_id, kind, amt, state, counterparty, occurred_at) SELECT '%s', x.* FROM (%s) x`, id, rows); err != nil {
			return err
		}
	}
	log.Printf("added A-6001 to A-6%03[1]d. Now ask: Check the accounts A-6001 to A-6%03[1]d for too many deposits and too many payments. Report every account.", count)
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
