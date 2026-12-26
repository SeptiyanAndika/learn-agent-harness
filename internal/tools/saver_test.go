package tools

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestOutsidePrice(t *testing.T) {
	reply := ""
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, reply) }))
	defer srv.Close()
	h := HTTPTools[0]
	h.URL = strings.Replace(h.URL, "https://api.coinbase.com", srv.URL, 1)
	for r, want := range map[string]string{
		`{"data":{"amount":"1600000000.5","currency":"IDR"}}`: "1600000000.5",
		`{"data":{"amount":"100000","currency":"USD"}}`:       "",
		`{"data":{"amount":"0","currency":"IDR"}}`:            "",
		`{"data":{"amount":"NaN","currency":"IDR"}}`:          "",
		`oops`: "",
	} {
		reply = r
		got, err := outsidePrice(context.Background(), h)
		if got != want || (err == nil) != (want != "") {
			t.Errorf("%s: got %q, %v", r, got, err)
		}
	}
}
