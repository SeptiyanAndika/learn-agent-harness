package investigation

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"

	"risk-monitor/internal/alerts"
	"risk-monitor/internal/fake"
	"risk-monitor/internal/harness"
	"risk-monitor/internal/tools"
)

// team is a model that plays the main agent and its helpers.
type team struct {
	main *fake.Script
	help func(tools []harness.Tool, msgs []harness.Message) (*harness.Reply, error)
}

func (m team) Call(ctx context.Context, system string, t []harness.Tool, msgs []harness.Message) (*harness.Reply, error) {
	if system == investigatorPrompt {
		return m.main.Call(ctx, system, t, msgs)
	}
	return m.help(t, msgs)
}

func testTeam(t *testing.T, m harness.Model) Investigator {
	return Investigator{Model: m, DB: fake.DB("14"), Rules: tools.RuleTool(alerts.App{}), draft: &draft{},
		Memory: &Memory{Path: t.TempDir() + "/m.json"}, Skills: "../../skills", Log: t.Logf}
}

const twoTasks = `{"mode":"answer","cases":["A-1","A-2"],"tasks":["Check account A-1 with the skill rapid-deposit","Check account A-2 with the skill rapid-deposit"]}`

func TestHelpersWorkAtTheSameTime(t *testing.T) {
	main := &fake.Script{Replies: []harness.Reply{fake.Call("ask_helpers", twoTasks), fake.ReportWith("14"), fake.ReportWith("14"), fake.Finished}}
	var both sync.WaitGroup
	both.Add(2)
	inv := testTeam(t, team{main, func(kit []harness.Tool, msgs []harness.Message) (*harness.Reply, error) {
		both.Done()
		both.Wait() // hangs when the second helper waits for the first
		for _, tool := range kit {
			if slices.Contains([]string{"ask_helpers", "submit_report", "request_hold", "past_findings"}, tool.Name) {
				t.Error("a helper has the tool", tool.Name)
			}
		}
		if len(msgs) != 1 || !strings.Contains(msgs[0].Text, "Window: from") || !strings.Contains(msgs[0].Text, "Tables: accounts") {
			t.Error("a helper must start with only its task, the tables and the time", msgs)
		}
		if strings.Contains(msgs[0].Text, "A-2") {
			return nil, errors.New("no network")
		}
		return &harness.Reply{Stop: "stop", Text: "A-1 is a shop"}, nil
	}})
	var mu sync.Mutex
	steps := map[string]int{}
	inv.OnHelper = func(name string, _ harness.Event) { mu.Lock(); steps[name]++; mu.Unlock() }
	if _, err := inv.Investigate(t.Context(), Case{Ask: "check A-1 and A-2", Tables: []string{"accounts"}}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(main.Seen[0][0].Text, "more than 10") {
		t.Error("the agent does not read when to ask for help")
	}
	got := main.Seen[1][2].Results[0]
	if got.IsError || !strings.HasPrefix(got.Content, "Helper 1:\nA-1 is a shop") || !strings.Contains(got.Content, "Helper 2:\nThis helper failed: no network") {
		t.Fatal("one failed helper must not stop the others", got)
	}
	if steps["Helper 1"] != 2 || steps["Helper 2"] != 1 {
		t.Fatal(steps)
	}
}

func TestHelperLimits(t *testing.T) {
	calls := 0
	var mu sync.Mutex
	inv := testTeam(t, team{nil, func([]harness.Tool, []harness.Message) (*harness.Reply, error) {
		mu.Lock()
		defer mu.Unlock()
		calls++
		return &harness.Reply{Stop: "stop", Text: strings.Repeat("x", maxAnswer*2)}, nil
	}})
	tool := inv.helperTool("")
	for _, bad := range []string{`{"mode":"answer","tasks":[]}`, `{"mode":"answer","tasks":["A-1 too"]}`, strings.Replace(twoTasks, "answer", "", 1),
		`{"mode":"answer","tasks":["` + strings.Repeat(`a complete task for a helper","`, 4) + `a complete task for a helper"]}`} {
		if _, err := tool.Run(t.Context(), []byte(bad)); err == nil {
			t.Error("accepted", bad)
		}
	}
	many := `{"mode":"answer","cases":["` + strings.Repeat(`x","`, 11) + `x"],"tasks":["Check all the accounts for deposits"]}`
	if _, err := tool.Run(t.Context(), []byte(many)); err == nil {
		t.Error("one helper for many cases makes the others wait")
	}
	for range 2 {
		if out, err := tool.Run(t.Context(), []byte(twoTasks)); err != nil || len(out) > 2*maxAnswer+200 {
			t.Fatal(len(out), err)
		}
	}
	if _, err := tool.Run(t.Context(), []byte(twoTasks)); err == nil || calls != maxHelpers {
		t.Fatal("went over the limit", calls, err)
	}
	if err := helperPolicy.Check(nil)("request_hold", nil); err == nil {
		t.Fatal("a helper may hold an account")
	}
}

func TestAnEmptyAnswerIsAFailure(t *testing.T) {
	inv := testTeam(t, team{nil, func([]harness.Tool, []harness.Message) (*harness.Reply, error) {
		return &harness.Reply{Stop: "stop", Text: " "}, nil
	}})
	out, err := inv.helperTool("").Run(t.Context(), []byte(twoTasks))
	if err != nil || strings.Count(out, "This helper failed: it gave no answer") != 2 {
		t.Fatal(out, err)
	}
}

// Two helpers write one report. The main agent changes one case and adds one.
func TestHelpersWriteOneReport(t *testing.T) {
	finding := func(id, verdict, value string) string {
		return `{"subject":"` + id + `","verdict":"` + verdict + `","reason":"r","by":"nobody","evidence":[{"claim":"deposits","sql":"SELECT 14","value":` + value + `}]}`
	}
	var mu sync.Mutex
	refused := 0
	main := &fake.Script{Replies: []harness.Reply{
		fake.Call("ask_helpers", strings.Replace(twoTasks, "answer", "write", 1)),
		fake.Call("submit_report", `{"findings":[`+finding("A-2", "cleared", "14")+`,`+finding("A-3", "cleared", "99")+`]}`), // a wrong number
		fake.Call("submit_report", `{"findings":[`+finding("A-3", "cleared", "14")+`]}`),
		fake.Finished,
	}}
	inv := testTeam(t, team{main, func(_ []harness.Tool, msgs []harness.Message) (*harness.Reply, error) {
		id, value := "A-1", "15" // the first number is wrong
		if strings.Contains(msgs[0].Text, "A-2") {
			id = "A-2"
		}
		if len(msgs) > 1 {
			value = "14"
			mu.Lock()
			if msgs[2].Results[0].IsError {
				refused++
			}
			mu.Unlock()
		}
		if len(msgs) > 3 {
			return &harness.Reply{Stop: "stop"}, nil // no last words: the report counts
		}
		r := fake.Call("write_findings", `{"findings":[`+finding(id, "suspicious", value)+`]}`)
		return &r, nil
	}})
	r, err := inv.Investigate(t.Context(), Case{Ask: "check them"})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, f := range r.Findings {
		got[f.Subject] = f.Verdict + " " + f.By
	}
	if len(r.Findings) != 3 || got["A-1"] != "suspicious Helper 1" || got["A-2"] != "cleared " || got["A-3"] != "cleared " {
		t.Fatal(got)
	}
	if refused == 0 {
		t.Fatal("a helper wrote a wrong number")
	}
	if out := main.Seen[1][2].Results[0].Content; !strings.Contains(out, "- A-1: suspicious") || strings.Contains(out, "SELECT") {
		t.Fatal("the main agent must see the cases, without the SQL", out)
	}
}

func TestAHelperCannotChangeTheCaseOfAnother(t *testing.T) {
	d := &draft{}
	if err := d.write("Helper 1", []Finding{{Subject: "A-1", Verdict: "suspicious"}}); err != nil {
		t.Fatal(err)
	}
	if err := d.write("Helper 2", []Finding{{Subject: "A-2"}, {Subject: "A-1", Verdict: "cleared"}}); err == nil {
		t.Fatal("overwritten")
	}
	if err := d.write("Helper 1", []Finding{{Subject: "A-1", Verdict: "needs_review"}}); err != nil {
		t.Fatal("a helper may correct its own case", err)
	}
	if len(d.findings) != 1 || d.findings[0].Verdict != "needs_review" {
		t.Fatal(d.findings)
	}
}

// The main agent forgets A-3 two times. It hears about it once, then a person must look.
func TestNoCaseGetsLost(t *testing.T) {
	d := &draft{}
	d.expect([]string{"A-1", "A-2", "A-3"})
	got := []Finding{{Subject: "A-1"}, {Subject: "account A-2"}, {Subject: "A-3001"}}
	if _, err := d.complete(got); err == nil || !strings.HasSuffix(err.Error(), ": A-3") {
		t.Fatal(err)
	}
	all, err := d.complete(got)
	if err != nil || len(all) != 4 || all[3].Subject != "A-3" || all[3].Verdict != "needs_review" {
		t.Fatal(all, err)
	}
}

// A long report can come in parts, and a wrong part is not kept.
func TestReportInParts(t *testing.T) {
	part := func(id, value string) harness.Reply {
		return fake.Call("submit_report", `{"findings":[{"subject":"`+id+`","verdict":"cleared","reason":"r","evidence":[{"claim":"c","sql":"SELECT 14","value":`+value+`}]}]}`)
	}
	main := &fake.Script{Replies: []harness.Reply{part("A-1", "14"), part("A-9", "99"), part("A-2", "14"), fake.Finished}}
	r, err := testTeam(t, team{main, nil}).Investigate(t.Context(), Case{Ask: "check them"})
	if err != nil || len(r.Findings) != 2 || r.Findings[0].Subject != "A-1" || r.Findings[1].Subject != "A-2" {
		t.Fatal(r, err)
	}
}
