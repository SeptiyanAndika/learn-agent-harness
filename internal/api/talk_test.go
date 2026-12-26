package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"risk-monitor/internal/fake"
	"risk-monitor/internal/harness"
	"risk-monitor/internal/investigation"
)

func TestContinueASession(t *testing.T) {
	r := testRunner(t, &fake.Script{Replies: []harness.Reply{fake.ReportWith("14"), fake.Finished, {Stop: "stop", Text: "It is new."}}})
	r.Sessions = &Sessions{}
	mux := http.NewServeMux()
	r.Routes(mux)
	post := func(id, body string) int {
		req := httptest.NewRequest("POST", "/api/sessions/"+id+"/ask", strings.NewReader(body))
		req.Header.Set("X-App", "1")
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		return w.Code
	}
	scan := investigation.Scan{Scenario: "rapid-deposit", Title: "Too many deposits"}
	r.Begin(scan.Scenario)
	r.Run(t.Context(), scan)
	id, ask := r.Sessions.All()[0].ID, `{"Question":"Why is it suspicious?"}`

	if post("nope", ask) != http.StatusNotFound || post(id, `{"Question":" "}`) != http.StatusBadRequest {
		t.Fatal("a bad request was accepted")
	}
	r.Sessions.list[0].Status = "running"
	if post(id, ask) != http.StatusConflict {
		t.Fatal("two questions at once")
	}
	r.Sessions.list[0].Status = "done"
	if post(id, ask) != http.StatusAccepted {
		t.Fatal("the question was refused")
	}
	for range 100 {
		s := r.Sessions.All()[0]
		if n := len(s.Steps); s.Status == "done" && s.Steps[n-1].Kind == "answer" {
			if s.Steps[n-2].Kind != "ask" || s.Steps[n-1].Text != "It is new." || len(s.Verdicts) != 1 {
				t.Fatal(s.Steps)
			}
			r.Sessions.list[0].asked = maxQuestions
			if post(id, ask) != http.StatusConflict {
				t.Fatal("no limit on questions")
			}
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("no answer")
}

func TestOnlyChangedVerdictsAreReplaced(t *testing.T) {
	f := func(s, v string) investigation.Finding { return investigation.Finding{Subject: s, Verdict: v} }
	got := update([]investigation.Finding{f("A", "cleared"), f("B", "cleared")}, []investigation.Finding{f("B", "suspicious"), f("C", "cleared")})
	if len(got) != 3 || got[0].Verdict != "cleared" || got[1].Verdict != "suspicious" || got[2].Subject != "C" {
		t.Fatal(got)
	}
}
