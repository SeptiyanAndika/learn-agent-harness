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
	box := func(in string) harness.Reply { return fake.Call("note", in) }
	s := &fake.Script{Replies: []harness.Reply{
		box(`{"id":"A-1001","kind":"case","from":"","text":"x"}`), // no pen during a check
		fake.ReportWith("14"), fake.Finished,
		{Stop: "stop", Text: "Because it is a shop."},
		box(`{"id":"A-1001","kind":"case","from":"","text":"x"}`), fake.Finished,
		box(`{"id":"i1","kind":"idea","from":"A-1001","text":"Who paid?"}`), fake.Finished,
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
	if r := s.Seen[1][2].Results[0]; !r.IsError || !strings.Contains(r.Content, "unknown tool") {
		t.Fatal("a check must not draw", r)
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
	for _, q := range []string{"Draw the graph.", "Add who paid."} { // the second one uses a box of the first
		if _, _, err := inv.Discuss(ctx, talk, q); err != nil {
			t.Fatal(err)
		}
	}
	if len(talk.Board) != 2 {
		t.Fatal("both questions must share one graph", talk.Board)
	}
}

func TestAFailedQuestionKeepsOldResults(t *testing.T) {
	s := &fake.Script{Replies: []harness.Reply{{Stop: "length"}}}
	inv := Investigator{Model: s, DB: fake.DB("14"), Memory: &Memory{Path: t.TempDir() + "/m.json"}, Skills: "../../skills", Log: t.Logf}
	long := strings.Repeat("x", 70_000) // enough to make Trim clear it
	talk := &Talk{History: []harness.Message{
		{Role: "user", Text: "goal"},
		{Role: "tool", Results: []harness.ToolResult{{Content: long}}},
		{Role: "assistant", Text: "done"},
	}}
	if _, _, err := inv.Discuss(context.Background(), talk, "first"); err == nil {
		t.Fatal("expected an error")
	}
	if s.Seen[0][1].Results[0].Content == long {
		t.Fatal("Trim did not run, so this test proves nothing")
	}
	if talk.History[1].Results[0].Content != long {
		t.Fatal("a failed question changed the saved conversation")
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
