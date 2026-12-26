package investigation

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"risk-monitor/internal/alerts"
	"risk-monitor/internal/fake"
	"risk-monitor/internal/harness"
	"risk-monitor/internal/tools"
)

// countDB counts the queries that reach the database.
type countDB struct {
	fake.DB
	n *int
}

func (c countDB) Query(ctx context.Context, q string, max int) ([]map[string]string, bool, error) {
	*c.n++
	return c.DB.Query(ctx, q, max)
}

func last(s *fake.Script, back int) harness.ToolResult { // the result that the model saw in an earlier call
	m := s.Seen[len(s.Seen)-back]
	return m[len(m)-1].Results[0]
}

func TestNoDataBeforeThePlanIsApproved(t *testing.T) {
	queries := 0
	s := &fake.Script{}
	inv := Investigator{
		Model: s, DB: countDB{"14", &queries}, Rules: tools.RuleTool(alerts.App{}), Sandbox: true, // planning must not need Docker
		Memory: &Memory{Path: t.TempDir() + "/m.json"}, Skills: "../../skills", Log: t.Logf,
		Approve: func(string, json.RawMessage) bool { return true },
	}
	talk := &Talk{}
	c := Case{Ask: "Check A-1001", Talk: talk}
	kit, err := inv.agent(func(Report) {})
	if err != nil {
		t.Fatal(err)
	}
	tried := 0
	for _, tool := range kit.Tools {
		if planPolicy[tool.Name] == harness.Allow {
			continue
		}
		s.Replies = append(s.Replies, fake.Call(tool.Name, `{"sql":"SELECT 1","name":"rapid-deposit","subject":"A","command":"ls"}`))
		tried++
	}
	s.Replies = append(s.Replies, fake.Call("submit_plan", `{"steps":["Check the age","Count the senders"]}`), fake.Finished)
	plan, _, err := inv.Propose(context.Background(), c, nil, "")
	if err != nil || len(plan.Steps) != 2 || plan.Approved {
		t.Fatal(plan, err)
	}
	refused := 0
	for _, m := range talk.History {
		for _, r := range m.Results {
			if r.IsError {
				refused++
			}
		}
	}
	if refused != tried || tried < 7 || queries != 0 {
		t.Fatalf("%d of %d tools refused, %d queries", refused, tried, queries)
	}
	if _, err := inv.Follow(context.Background(), talk, *plan, func(Plan) {}); err == nil {
		t.Fatal("a plan nobody approved was followed")
	}
}

func TestEveryStepIsClosedBeforeTheReport(t *testing.T) {
	step := func(in string) harness.Reply { return fake.Call("finish_step", in) }
	s := &fake.Script{Replies: []harness.Reply{
		step(`{"step":1,"status":"done","why":""}`),
		fake.ReportWith("14"), // too early
		step(`{"step":2,"status":"skipped","why":""}`),
		step(`{"step":2,"status":"skipped","why":"The account is new."}`),
		fake.ReportWith("99"), // the number check still works
		fake.ReportWith("14"), fake.Finished,
	}}
	inv := Investigator{
		Model: s, DB: fake.DB("14"), Rules: tools.RuleTool(alerts.App{}),
		Memory: &Memory{Path: t.TempDir() + "/m.json"}, Skills: "../../skills", Log: t.Logf,
	}
	plan, _ := NewPlan([]string{"Count deposits", "Compare with last month"})
	plan.Approved = true
	talk := &Talk{History: []harness.Message{{Role: "user", Text: "goal"}, {Role: "assistant", Text: "planned"}}}
	var seen []Plan
	report, err := inv.Follow(context.Background(), talk, plan, func(p Plan) { seen = append(seen, p) })
	if err != nil || len(report.Findings) != 1 {
		t.Fatal(report, err)
	}
	for back, want := range map[int]string{5: "step 2 is still open", 4: "say why", 2: "database says 14"} {
		if r := last(s, back); !r.IsError || !strings.Contains(r.Content, want) {
			t.Error(want, r)
		}
	}
	if len(seen) != 2 || seen[0].Steps[1].Status != "todo" || seen[1].Steps[1].Why != "The account is new." {
		t.Fatal("the page must see each version", seen)
	}
	if !strings.Contains(s.Seen[0][2].Text, "2. Compare with last month") || len(talk.History) < 5 {
		t.Fatal("the agent must continue the same conversation")
	}
}

func TestNewPlan(t *testing.T) {
	for _, bad := range [][]string{nil, {" "}, {strings.Repeat("x", 201)}, make([]string, 9)} {
		if _, err := NewPlan(bad); err == nil {
			t.Error("accepted", bad)
		}
	}
}
