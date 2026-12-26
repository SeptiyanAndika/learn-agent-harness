package api

import (
	"os"
	"strings"
	"testing"

	"risk-monitor/internal/fake"
	"risk-monitor/internal/harness"
	"risk-monitor/internal/investigation"
)

func TestASessionContinuesAfterARestart(t *testing.T) {
	dir := t.TempDir()
	open := func() *Sessions {
		s, err := LoadSessions(dir)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	script := &fake.Script{Replies: []harness.Reply{
		fake.Call("run_sql", `{"sql":`), // broken arguments must not stop the saving
		fake.ReportWith("14"), {Stop: "stop", Text: "done", Reasoning: []byte(`"secret thoughts"`)},
		{Stop: "stop", Text: "It is new."},
	}}
	r := testRunner(t, script)
	r.Sessions = open()
	scan := investigation.Scan{Scenario: "rapid-deposit", Title: "Too many deposits"}
	r.Begin(scan.Scenario)
	r.Run(t.Context(), scan)

	r.Sessions = open() // the app starts again
	all := r.Sessions.All()
	if len(all) != 1 || all[0].Status != "done" || len(all[0].Verdicts) != 1 {
		t.Fatal("the session is gone", all)
	}
	sess, err := r.Sessions.question(all[0].ID, "Why?")
	if err != nil {
		t.Fatal(err)
	}
	if got := open().All()[0]; got.Status != "done" || got.Steps[len(got.Steps)-1].Kind != "error" {
		t.Fatal("a question cut off by a restart must leave the session open", got.Status)
	}
	r.Discuss(t.Context(), sess, "Why?")
	seen := script.Seen[len(script.Seen)-1]
	if !strings.Contains(seen[0].Text, "Too many deposits") || seen[len(seen)-1].Text != "Why?" {
		t.Fatal("the model must see the conversation from before the restart")
	}
	for _, m := range seen {
		if m.Reasoning != nil {
			t.Fatal("reasoning must not survive a restart")
		}
	}
	again := open()
	steps := again.All()[0].Steps
	if steps[len(steps)-1].Text != "It is new." || again.list[0].asked != 1 {
		t.Fatal("the answer was not saved")
	}
	if b := again.Brief()[0]; len(b.Steps) != 0 || b.Verdicts != nil {
		t.Fatal("the list must be short")
	}
}

func TestBadFilesAndUnfinishedRuns(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(dir+"/bad.json", []byte(`{"Session":`), 0o600)
	os.WriteFile(dir+"/other.json", []byte(`{"Session":{"id":"../../x"},"Talk":{}}`), 0o600)
	s, err := LoadSessions(dir)
	if err != nil || len(s.All()) != 0 {
		t.Fatal(err, s.All())
	}
	s.begin("x", "x") // the app stops during this check
	s, _ = LoadSessions(dir)
	if got := s.All()[0].Status; got != "failed" {
		t.Fatal(got)
	}
	for range keepSessions + 5 {
		s.begin("x", "x")
	}
	if files, _ := os.ReadDir(dir); len(files) != keepSessions+2 { // and the two bad ones
		t.Fatal("old files must be removed", len(files))
	}
}
