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

func TestAQuestionContinuesTheConversation(t *testing.T) {
	s := &fake.Script{Replies: []harness.Reply{
		fake.ReportWith("14"), fake.Finished,
		{Stop: "stop", Text: "Because it is a shop."},
	}}
	inv := Investigator{
		Model: s, DB: fake.DB("14"), Rules: tools.RuleTool(alerts.App{}),
		Memory: &Memory{Path: t.TempDir() + "/m.json"}, Skills: "../../skills", Log: t.Logf,
	}
	ctx, talk := context.Background(), &Talk{}
	if _, _, err := inv.Discuss(ctx, talk, "too early"); err == nil {
		t.Fatal("there is nothing to continue yet")
	}
	if _, err := inv.Investigate(ctx, Case{Scan: testScan, Talk: talk}); err != nil {
		t.Fatal(err)
	}
	before := len(talk.History)
	answer, report, err := inv.Discuss(ctx, talk, "Why did you clear it?")
	if err != nil || answer != "Because it is a shop." || report != nil {
		t.Fatal(answer, report, err)
	}
	seen := s.Seen[len(s.Seen)-1]
	if len(seen) != before+1 || !strings.Contains(seen[0].Text, "Too many deposits") || seen[before].Text != "Why did you clear it?" {
		t.Fatal("the model must see the whole conversation", len(seen), before)
	}
}

func TestAFailedQuestionIsForgotten(t *testing.T) {
	s := &fake.Script{Replies: []harness.Reply{{Stop: "length"}, fake.Finished}}
	inv := Investigator{Model: s, DB: fake.DB("14"), Memory: &Memory{Path: t.TempDir() + "/m.json"}, Skills: "../../skills", Log: t.Logf}
	talk := &Talk{History: []harness.Message{{Role: "user", Text: "goal"}, {Role: "assistant", Text: "done"}}}
	if _, _, err := inv.Discuss(context.Background(), talk, "first"); err == nil {
		t.Fatal("expected an error")
	}
	if _, _, err := inv.Discuss(context.Background(), talk, "second"); err != nil || len(talk.History) != 4 {
		t.Fatal(err, talk.History)
	}
}
