package api

import (
	"context"
	"strings"
	"testing"

	"risk-monitor/internal/alerts"
	"risk-monitor/internal/fake"
	"risk-monitor/internal/harness"
	"risk-monitor/internal/investigation"
	"risk-monitor/internal/tools"
)

func TestAskMakesASession(t *testing.T) {
	s := &fake.Script{Replies: []harness.Reply{
		{Stop: "tool_calls", Text: "Looking into A-1001 as asked.",
			Calls: []harness.ToolCall{{ID: "a", Name: "run_sql", Input: []byte(`{"sql":"SELECT 1"}`)}}},
		fake.Finished,
	}}
	// no submit_report -> Investigate returns an error, but the session is still kept
	r := &Runner{Sessions: &Sessions{}, Investigator: investigation.Investigator{
		Model: s, DB: fake.DB("1"), Rules: tools.RuleTool(alerts.App{}),
		Memory: &investigation.Memory{Path: t.TempDir() + "/m.json"}, Skills: "../../skills", Log: t.Logf,
	}}
	if err := r.RunAsk(context.Background(), "   check A-1001 deposits over the last hour   "); err == nil {
		t.Fatal("a run without a report must return an error")
	}
	all := r.Sessions.All()
	if len(all) != 1 || all[0].Title != "check A-1001 deposits over the last hour" {
		t.Fatalf("session: %+v", all)
	}
}

func TestShortenKeepsWholeLetters(t *testing.T) {
	if got := Shorten(strings.Repeat("é", 60)); got != strings.Repeat("é", 48)+"…" {
		t.Fatal(got)
	}
}
