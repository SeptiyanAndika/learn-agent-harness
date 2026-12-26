package investigation

import (
	"context"
	"strings"
	"testing"

	"risk-monitor/internal/alerts"
	"risk-monitor/internal/fake"
	"risk-monitor/internal/harness"
	"risk-monitor/internal/tools"
)

var testScan = Scan{"rapid-deposit", "Too many deposits"}

func scan(t *testing.T, s *fake.Script) (*Report, error) {
	f := Investigator{
		Model: s, DB: fake.DB("14"), Rules: tools.RuleTool(alerts.App{}), Memory: &Memory{Path: t.TempDir() + "/m.json"}, Skills: "../../skills", Log: t.Logf,
		Hold: func(string, string) error { t.Error("hold ran without approval"); return nil },
	}
	return f.Investigate(context.Background(), Case{Scan: testScan})
}

func TestWrongNumberIsRejectedThenFixed(t *testing.T) {
	s := &fake.Script{Replies: []harness.Reply{fake.ReportWith("99"), fake.ReportWith("14"), fake.Finished}}
	r, err := scan(t, s)
	if err != nil || r.Findings[0].Evidence[0].Value != 14 {
		t.Fatal(r, err)
	}
	res := s.Seen[1][2].Results[0]
	if !res.IsError || !strings.Contains(res.Content, "the database says 14") {
		t.Fatal(res)
	}
}

func TestNaNProvesNothing(t *testing.T) {
	r := Report{Findings: []Finding{{Subject: "A-1001", Verdict: "suspicious", Evidence: []Evidence{{Claim: "c", SQL: "s", Value: 999}}}}}
	if verify(context.Background(), fake.DB("NaN"), r) == nil {
		t.Fatal("NaN must not match a number")
	}
}

func TestHoldNeedsApproval(t *testing.T) {
	s := &fake.Script{Replies: []harness.Reply{fake.Call("request_hold", `{"account":"A-1001","reason":"r"}`), fake.ReportWith("14"), fake.Finished}}
	if _, err := scan(t, s); err != nil {
		t.Fatal(err)
	}
}

func TestNoReportIsAnError(t *testing.T) {
	if _, err := scan(t, &fake.Script{Replies: []harness.Reply{fake.Finished}}); err == nil {
		t.Fatal("expected an error")
	}
}

func TestAskBecomesTheGoal(t *testing.T) {
	goal := Case{Ask: "check A-1001 deposits", Tables: []string{"transactions"}}.goal()
	if !strings.Contains(goal, "A person asked") || !strings.Contains(goal, "check A-1001 deposits") {
		t.Fatalf("goal did not use the instruction: %q", goal)
	}
}
