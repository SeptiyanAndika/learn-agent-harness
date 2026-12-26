package alerts

import (
	"context"
	"database/sql"
)

const busySQL = `SELECT count(*) FILTER (WHERE kind = 'deposit' AND state = 'settled') >= 10
	    OR count(*) FILTER (WHERE kind = 'payment') >= 10
	FROM transactions
	WHERE acct_id = $1 AND occurred_at > now() - interval '10 minutes'`

// Busy tells if an account had many payments in the last 10 minutes. It does not
// decide who is a criminal, only who gets a look. It uses no tokens.
func (a App) Busy(ctx context.Context, account string) (busy bool, err error) {
	tx, err := a.DB.BeginTx(ctx, &sql.TxOptions{ReadOnly: true}) // see Check
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	err = tx.QueryRowContext(ctx, busySQL, account).Scan(&busy)
	return busy, err
}
