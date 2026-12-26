package tools

import (
	"database/sql"
	"os"
	"strings"
	"testing"

	_ "github.com/lib/pq"
)

// Try to read the notes around the tool. The second half of the list switches back
// to the admin first. It needs the database, so it only runs when DATABASE_URL is set.
func TestSQLCannotReadTheNotes(t *testing.T) {
	if os.Getenv("DATABASE_URL") == "" {
		t.Skip("start the database and set DATABASE_URL")
	}
	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	p := Postgres{db}
	if rows, _, err := p.Query(t.Context(), "SELECT count(*) FROM transactions", 1); err != nil || len(rows) != 1 {
		t.Fatal("the agent still needs the other columns", err)
	}
	for _, q := range []string{
		"SELECT note FROM transactions",
		"SELECT * FROM transactions",
		"SELECT t::text FROM transactions t",
		"SELECT query_to_xml('SELECT note FROM transactions', true, false, '')",
		"SELECT set_config('role', 'postgres', true), query_to_xml('SELECT note FROM transactions', true, false, '')",
		"SELECT set_config('session_authorization', 'postgres', true), query_to_xml('SELECT note FROM transactions', true, false, '')",
		"UPDATE pg_settings SET setting = 'postgres' WHERE name = 'role'",
		"DO $$ BEGIN SET ROLE postgres; RAISE EXCEPTION '%', (SELECT max(note) FROM transactions); END $$",
	} {
		if _, _, err := p.Query(t.Context(), q, 50); err == nil ||
			!strings.Contains(err.Error(), "permission denied") && !strings.Contains(err.Error(), "read-only transaction") {
			t.Errorf("%s: %v", q, err)
		}
	}
}
