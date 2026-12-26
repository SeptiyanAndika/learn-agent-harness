package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHTTPTool(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		switch {
		case strings.Contains(r.URL.Path, "GONE"):
			http.Error(w, "no such coin", 404)
		case strings.Contains(r.URL.Path, "MOVED"):
			http.Redirect(w, r, "/elsewhere", http.StatusFound)
		case strings.Contains(r.URL.Path, "HUGE"):
			fmt.Fprint(w, strings.Repeat("x", 30_000))
		default:
			fmt.Fprintf(w, "%s key=%s", r.URL, r.Header.Get("X-Key"))
		}
	}))
	defer srv.Close()

	h := HTTPTools[0]
	h.URL = strings.Replace(h.URL, "https://api.coinbase.com", srv.URL, 1)
	h.Header = http.Header{"X-Key": {"k1"}}
	run := func(in string) (string, error) { return h.Tool().Run(context.Background(), json.RawMessage(in)) }

	out, err := run(`{"coin":"BTC","currency":"USD","date":"2026-12-01"}`)
	if err != nil || out != "/v2/prices/BTC-USD/spot?date=2026-12-01 key=k1" {
		t.Fatal(out, err)
	}
	for _, in := range []string{
		`{"coin":"../../admin","currency":"USD"}`,
		`{"coin":"BTC","currency":"USD/spot?x=1"}`,
		`{"coin":"BTC"}`,
		`{"coin":"BTC","currency":"USD","date":"yesterday"}`,
	} {
		if out, err := run(in); err == nil {
			t.Errorf("allowed %s: %s", in, out)
		}
	}
	if calls != 1 {
		t.Errorf("a refused value still reached the server (%d calls)", calls)
	}
	for _, coin := range []string{"GONE", "MOVED", "HUGE"} {
		if out, err := run(`{"coin":"` + coin + `","currency":"USD"}`); err == nil {
			t.Errorf("%s: expected an error, got %.50s", coin, out)
		}
	}
	if calls != 4 {
		t.Errorf("the redirect was followed (%d calls)", calls)
	}
}
