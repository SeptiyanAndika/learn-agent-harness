package api

import (
	"context"
	"encoding/json"
	"testing"

	"risk-monitor/internal/alerts"
	"risk-monitor/internal/fake"
	"risk-monitor/internal/harness"
	"risk-monitor/internal/investigation"
	"risk-monitor/internal/tools"
)

func TestPageReadsACopy(t *testing.T) {
	s := &Sessions{}
	sess := s.begin("x", "x")
	before := s.All()[0]
	s.step(sess, "", harness.Event{Kind: "think", Text: "later"})
	if len(before.Steps) != 0 || len(s.All()[0].Steps) != 1 {
		t.Fatal("the page must read a copy")
	}
	inv := investigation.Investigator{}
	s.watch(&inv, sess)
	inv.OnEvent(harness.Event{Kind: "exec", Tool: "run_sql"})
	inv.OnHelper("Helper 1", harness.Event{Kind: "exec", Tool: "run_sql"})
	if got := s.All()[0].Steps; got[1].By != "" || got[2].By != "Helper 1" {
		t.Fatal("the page must know who did a step", got)
	}
}

// A run records a think step, every tool as an exec step, and the verdict.
func TestRunnerRecordsASession(t *testing.T) {
	plan := fake.ReportWith("14")
	s := &fake.Script{Replies: []harness.Reply{
		{Stop: "tool_calls", Text: "I will load the skill.",
			Calls: []harness.ToolCall{{ID: "a", Name: "load_skill", Input: json.RawMessage(`{"name":"rapid-deposit"}`)}}},
		plan,          // submit_report with the right number
		fake.Finished, // "done"
	}}
	runner := &Runner{Sessions: &Sessions{}, Investigator: investigation.Investigator{
		Model: s, DB: fake.DB("14"), Rules: tools.RuleTool(alerts.App{}),
		Memory: &investigation.Memory{Path: t.TempDir() + "/m.json"}, Skills: "../../skills", Log: t.Logf,
	}}
	scan := investigation.Scan{Scenario: "rapid-deposit", Title: "Too many deposits"}
	if err := runner.Begin(scan.Scenario); err != nil {
		t.Fatal(err)
	}
	runner.Run(context.Background(), scan)

	all := runner.Sessions.All()
	if len(all) != 1 {
		t.Fatalf("want 1 session, got %d", len(all))
	}
	got := all[0]
	if got.Status != "done" || len(got.Verdicts) != 1 {
		t.Fatalf("status %q verdicts %d", got.Status, len(got.Verdicts))
	}
	var think, loaded, review bool
	for _, st := range got.Steps {
		think = think || (st.Kind == "think" && st.Text == "I will load the skill.")
		loaded = loaded || (st.Kind == "exec" && st.Tool == "load_skill")
		review = review || (st.Kind == "exec" && st.Tool == "submit_report" && !st.IsError)
	}
	if !think || !loaded || !review {
		t.Fatalf("missing steps: think=%v loaded=%v review=%v in %+v", think, loaded, review, got.Steps)
	}
}
