package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"risk-monitor/internal/alerts"
	"risk-monitor/internal/fake"
	"risk-monitor/internal/harness"
	"risk-monitor/internal/investigation"
	"risk-monitor/internal/tools"
)

func testRunner(t *testing.T, s *fake.Script) *Runner {
	return &Runner{
		Investigator: investigation.Investigator{
			Model: s, DB: fake.DB("14"), Rules: tools.RuleTool(alerts.App{}), Memory: &investigation.Memory{Path: t.TempDir() + "/m.json"}, Skills: "../../skills", Log: t.Logf,
		},
	}
}

func TestScanFromTheApp(t *testing.T) {
	mux := http.NewServeMux()
	testRunner(t, &fake.Script{Replies: []harness.Reply{fake.ReportWith("14"), fake.Finished}}).Routes(mux)
	call := func(method, path string, app bool) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, nil)
		if app {
			r.Header.Set("X-App", "1")
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}
	if w := call("POST", "/api/scans/rapid-deposit/run", false); w.Code != http.StatusForbidden {
		t.Fatal("allowed a call from another site", w.Code)
	}
	if w := call("POST", "/api/scans/drop-tables/run", true); w.Code != http.StatusNotFound {
		t.Fatal("allowed an unknown scenario", w.Code)
	}
	if w := call("POST", "/api/scans/rapid-deposit/run", true); w.Code != http.StatusAccepted {
		t.Fatal("did not start", w.Code)
	}
	for range 100 {
		body := call("GET", "/api/jobs", true).Body.String()
		if strings.Contains(body, `"done"`) && strings.Contains(body, "A-1001") {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("no report")
}

func TestEachAgentRunsAlone(t *testing.T) {
	r := &Runner{}
	if r.Begin("price-gap") != nil {
		t.Fatal("first run of an agent should start")
	}
	if r.Begin("price-gap") == nil {
		t.Fatal("the same agent should not run twice at once")
	}
	if r.Begin("rapid-deposit") != nil {
		t.Fatal("a different agent should run at the same time")
	}
}
