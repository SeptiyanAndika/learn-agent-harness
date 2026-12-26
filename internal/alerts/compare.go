package alerts

import (
	"context"
	"slices"
)

// Missed runs the old SQL rule and returns what it found and the agent did not.
// It uses no tokens, and shows when to make a skill clearer.
func (a App) Missed(ctx context.Context, scenario string, found []string) ([]string, error) {
	for _, rule := range Rules {
		if rule.Scenario == scenario {
			flags, err := a.Check(ctx, rule)
			return missing(flags, found), err
		}
	}
	return nil, nil // no old rule for this scan
}

func missing(flags []Flag, found []string) []string {
	var subjects []string
	for _, f := range flags {
		if !slices.Contains(found, f.Subject) {
			subjects = append(subjects, f.Subject)
		}
	}
	return subjects
}

// LastChange returns a value that changes when a scan has new data: a new price
// for the price scan, a new payment or account for the others.
func (a App) LastChange(ctx context.Context, scenario string) (string, error) {
	query := `SELECT concat((SELECT max(txn_id) FROM transactions), ' ', (SELECT max(opened_at) FROM accounts))`
	if scenario == "price-gap" {
		query = `SELECT concat((SELECT max(at) FROM local_prices), ' ', (SELECT max(at) FROM market_prices))`
	}
	var last string
	err := a.DB.QueryRowContext(ctx, query).Scan(&last)
	return last, err
}
