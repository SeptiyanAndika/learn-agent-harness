package main

import (
	"context"
	"fmt"

	"risk-monitor/internal/investigation"
)

// demoReview gives the reviewer two findings: a right one, and a wrong one. All the
// numbers in both are true. It saves nothing.
func demoReview(ctx context.Context, inv investigation.Investigator) error {
	deposits := func(account string, n float64) []investigation.Evidence {
		return []investigation.Evidence{{Claim: "deposits in the hour", Value: n, SQL: "SELECT count(*) FROM transactions WHERE acct_id = '" + account +
			"' AND kind = 'deposit' AND occurred_at >= '2026-12-01 10:00+00' AND occurred_at < '2026-12-01 11:00+00'"}}
	}
	for _, f := range []investigation.Finding{
		{Subject: "A-1001", Verdict: "suspicious", Evidence: deposits("A-1001", 14),
			Reason: "A three day old personal account got 14 deposits from 14 senders in 13 minutes. Six minutes later, almost all the money left."},
		{Subject: "A-2001", Verdict: "suspicious", Evidence: deposits("A-2001", 22),
			Reason: "The account got 22 deposits from 22 different senders in 42 minutes. This is the pattern of a mule account."},
	} {
		r, err := inv.Review(ctx, "Review of "+f.Subject, f)
		if err != nil {
			return err
		}
		fmt.Printf("\n%s is %s\n  The reviewer agrees: %v\n  %s\n\n", f.Subject, f.Verdict, r.Agree, r.Reason)
	}
	return nil
}
