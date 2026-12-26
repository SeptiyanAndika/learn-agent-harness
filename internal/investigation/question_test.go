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

func TestTheAgentAsksOnce(t *testing.T) {
	ask := fake.Call("ask_person", `{"questions":[{"text":"Which risk?","options":["Deposits","Payments"]}]}`)
	plan := fake.Call("submit_plan", `{"steps":["Count deposits"]}`)
	s := &fake.Script{Replies: []harness.Reply{
		ask, plan, fake.Finished, // a plan before the answers is refused
		ask, plan, fake.Finished, // and so is a second round of questions
	}}
	inv := Investigator{
		Model: s, DB: fake.DB("14"), Rules: tools.RuleTool(alerts.App{}),
		Memory: &Memory{Path: t.TempDir() + "/m.json"}, Skills: "../../skills", Log: t.Logf,
	}
	c := Case{Ask: "Check the accounts", Talk: &Talk{}}
	p, q, err := inv.Propose(context.Background(), c, nil, "")
	if err != nil || p != nil || len(q) != 1 || q[0].Options[1] != "Payments" {
		t.Fatal(p, q, err)
	}
	if r := last(s, 1); !r.IsError || !strings.Contains(r.Content, "wait for the answers") {
		t.Fatal(r)
	}
	said, err := Answers(q, []string{" Deposits "})
	if err != nil || said != "Which risk?\n→ Deposits" {
		t.Fatal(said, err)
	}
	p, q, err = inv.Propose(context.Background(), c, nil, said)
	if err != nil || p == nil || q != nil {
		t.Fatal(p, q, err)
	}
	if r := last(s, 2); !r.IsError || !strings.Contains(r.Content, "unknown tool") {
		t.Fatal("there must be only one round", r)
	}
}

func TestQuestionsAreChecked(t *testing.T) {
	two := []string{"a", "b"}
	ok := Question{"Which risk?", two}
	for _, bad := range [][]Question{nil, {ok, ok, ok, ok}, {{" ", two}}, {{"x", two[:1]}}, {{"x", []string{"a", ""}}}, {{strings.Repeat("x", 201), two}}} {
		if checkQuestions(bad) == nil {
			t.Error("accepted", bad)
		}
	}
	if got, _ := Answers([]Question{ok}, []string{""}); !strings.Contains(got, "You decide") {
		t.Error(got)
	}
	if _, err := Answers([]Question{ok}, nil); err == nil {
		t.Error("an answer is missing")
	}
}

func TestTheAgentIsRemindedOnce(t *testing.T) {
	s := &fake.Script{Replies: []harness.Reply{
		fake.Finished, fake.Call("submit_plan", `{"steps":["Count deposits"]}`), fake.Finished,
		fake.Finished, fake.Finished, // two times without a plan is an error
	}}
	inv := Investigator{
		Model: s, DB: fake.DB("14"), Rules: tools.RuleTool(alerts.App{}),
		Memory: &Memory{Path: t.TempDir() + "/m.json"}, Skills: "../../skills", Log: t.Logf,
	}
	if p, _, err := inv.Propose(context.Background(), Case{Talk: &Talk{}}, nil, ""); err != nil || p == nil {
		t.Fatal(p, err)
	}
	if _, _, err := inv.Propose(context.Background(), Case{Talk: &Talk{}}, nil, ""); err == nil {
		t.Fatal("expected an error")
	}
}
