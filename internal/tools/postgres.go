package tools

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"risk-monitor/internal/harness"
)

// DB is the only thing the tools know about storage. To move to Metabase or
// another source later, write a type with this one method.
type DB interface {
	Query(ctx context.Context, query string, maxRows int) (rows []map[string]string, cut bool, err error)
}

type Postgres struct{ *sql.DB }

func (p Postgres) Query(ctx context.Context, query string, maxRows int) ([]map[string]string, bool, error) {
	tx, err := p.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, false, err
	}
	defer tx.Rollback()
	// Use the limited role even if the connection itself can do more.
	if _, err := tx.ExecContext(ctx, "SET LOCAL ROLE fraud_agent"); err != nil {
		return nil, false, err
	}
	// Works on a PostgreSQL server. PGlite accepts it but does not stop the query.
	if _, err := tx.ExecContext(ctx, "SET LOCAL statement_timeout = '5s'"); err != nil {
		return nil, false, err
	}
	// Prepare accepts exactly one statement, so "SELECT 1; COMMIT; DROP ..." fails.
	st, err := tx.PrepareContext(ctx, query)
	if err != nil {
		return nil, false, err
	}
	defer st.Close()
	rows, err := st.QueryContext(ctx)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return nil, false, err
	}
	out := []map[string]string{}
	for rows.Next() {
		if len(out) == maxRows {
			return out, true, nil
		}
		vals, ptrs := make([]sql.NullString, len(cols)), make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, false, err
		}
		row := map[string]string{}
		for i, c := range cols {
			row[c] = "NULL"
			if vals[i].Valid {
				row[c] = vals[i].String
			}
		}
		out = append(out, row)
	}
	return out, false, rows.Err()
}

var tableName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

func DBTools(db DB) []harness.Tool {
	show := func(ctx context.Context, query string) (string, error) {
		rows, cut, err := db.Query(ctx, query, 50)
		if err != nil {
			return "", err
		}
		b, err := json.Marshal(rows)
		if cut {
			return string(b) + "\nOnly the first 50 rows are shown. Aggregate or filter.", err
		}
		return string(b), err
	}
	return []harness.Tool{{
		Name:        "describe_table",
		Description: "List a table's columns and types. Call it before you query a table.",
		Schema:      harness.Object(map[string]any{"table": harness.Text("table name")}),
		Run: func(ctx context.Context, in json.RawMessage) (string, error) {
			var a struct{ Table string }
			if err := json.Unmarshal(in, &a); err != nil {
				return "", err
			}
			if !tableName.MatchString(a.Table) {
				return "", fmt.Errorf("not a table name: %q", a.Table)
			}
			out, err := show(ctx, `SELECT column_name, data_type FROM information_schema.columns
				WHERE table_schema = current_schema() AND table_name = '`+a.Table+`' ORDER BY ordinal_position`)
			if err == nil && strings.TrimSpace(out) == "[]" {
				return "", fmt.Errorf("table %q does not exist or is not readable", a.Table)
			}
			return out, err
		},
	}, {
		Name:        "run_sql",
		Description: "Run one read-only PostgreSQL SELECT. Returns at most 50 rows, so aggregate first.",
		Schema:      harness.Object(map[string]any{"sql": harness.Text("one SELECT statement")}),
		Run: func(ctx context.Context, in json.RawMessage) (string, error) {
			var a struct{ SQL string }
			if err := json.Unmarshal(in, &a); err != nil {
				return "", err
			}
			return show(ctx, a.SQL)
		},
	}}
}
