package alerts

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// App runs the SQL rules that create alerts. There is no AI in this file, in
// any lesson.
type App struct {
	DB       *sql.DB
	From, To time.Time // the hour the rules look at; empty means the hour of the test data
}

// AlertRule is one check. Its query returns two columns: subject and detail.
type AlertRule struct {
	Scenario string `json:"scenario"`
	Title    string `json:"title"`
	SQL      string `json:"-"`
}

type Flag struct {
	Subject string `json:"subject"`
	Detail  string `json:"detail"`
}

type Alert struct {
	AlertRule
	Flags []Flag `json:"flags"`
}

// The test data covers this hour. A real app would use the last full hour.
var WindowFrom = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
var WindowTo = WindowFrom.Add(time.Hour)

var Rules = []AlertRule{{
	Scenario: "price-gap", Title: "Our BTC/IDR price jumped more than 2%",
	SQL: `SELECT pair || ' ' || to_char(at AT TIME ZONE 'UTC', 'YYYY-MM-DD HH24:MI'), round(100 * (price / before - 1), 2) || '%'
		FROM (SELECT pair, at, price, lag(price) OVER (PARTITION BY pair ORDER BY at) AS before
		      FROM local_prices WHERE at >= $1 AND at < $2) p
		WHERE abs(price / before - 1) > 0.02 ORDER BY at`,
}, {
	Scenario: "rapid-deposit", Title: "10 or more deposits in one hour",
	SQL: `SELECT acct_id, count(*) || ' deposits' FROM transactions
		WHERE kind = 'deposit' AND state = 'settled' AND occurred_at >= $1 AND occurred_at < $2
		GROUP BY acct_id HAVING count(*) >= 10 ORDER BY acct_id`,
}, {
	Scenario: "rapid-payment", Title: "10 or more payments in one hour",
	SQL: `SELECT acct_id, count(*) || ' payments' FROM transactions
		WHERE kind = 'payment' AND occurred_at >= $1 AND occurred_at < $2
		GROUP BY acct_id HAVING count(*) >= 10 ORDER BY acct_id`,
}}

// Alerts runs every rule and returns the ones that flagged something.
func (a App) Alerts(ctx context.Context) ([]Alert, error) {
	alerts := []Alert{}
	for _, r := range Rules {
		flags, err := a.Check(ctx, r)
		if err != nil {
			return nil, err
		}
		if len(flags) > 0 {
			alerts = append(alerts, Alert{r, flags})
		}
	}
	return alerts, nil
}

// Alert runs one rule. It fails if the rule is unknown or flagged nothing.
func (a App) Alert(ctx context.Context, scenario string) (Alert, error) {
	for _, r := range Rules {
		if r.Scenario != scenario {
			continue
		}
		flags, err := a.Check(ctx, r)
		if err == nil && len(flags) == 0 {
			err = fmt.Errorf("nothing to investigate for %s", scenario)
		}
		return Alert{r, flags}, err
	}
	return Alert{}, fmt.Errorf("unknown scenario %q", scenario)
}

func (a App) Check(ctx context.Context, r AlertRule) ([]Flag, error) {
	from, to := a.From, a.To
	if from.IsZero() {
		from, to = WindowFrom, WindowTo
	}
	// PGlite shares one session between all programs. A transaction keeps the
	// others waiting, so they cannot get between the question and the answer.
	tx, err := a.DB.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx, r.SQL, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var flags []Flag
	for rows.Next() {
		var f Flag
		if err := rows.Scan(&f.Subject, &f.Detail); err != nil {
			return nil, err
		}
		flags = append(flags, f)
	}
	return flags, rows.Err()
}
