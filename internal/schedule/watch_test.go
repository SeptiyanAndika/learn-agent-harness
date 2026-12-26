package schedule

import (
	"context"
	"testing"
	"time"

	"risk-monitor/internal/alerts"
	"risk-monitor/internal/api"
	"risk-monitor/internal/fake"
	"risk-monitor/internal/harness"
	"risk-monitor/internal/investigation"
	"risk-monitor/internal/tools"
)

func TestWatchFiresOnlyWhenDue(t *testing.T) {
	calls := 0
	r := &api.Runner{Sessions: &api.Sessions{}, Investigator: investigation.Investigator{
		Model: &countingModel{&calls}, DB: fake.DB("1"), Rules: tools.RuleTool(alerts.App{}),
		Memory: &investigation.Memory{Path: t.TempDir() + "/m.json"}, Skills: "../../skills", Log: t.Logf,
	}}
	s := &Scheduler{Runner: r, MaxPerDay: 5}
	if err := s.AddWatch("check for new mule accounts", time.Hour); err != nil {
		t.Fatal(err)
	}
	s.runDueWatches(context.Background()) // first time: due
	s.runDueWatches(context.Background()) // right away: not due again
	time.Sleep(20 * time.Millisecond)
	if n := len(r.Sessions.All()); n != 1 {
		t.Fatalf("want 1 run, got %d", n)
	}
	if err := s.AddWatch("too often", time.Second); err == nil {
		t.Fatal("should refuse a sub-minute watch")
	}
}

func TestRepeatedAsksHaveADailyLimit(t *testing.T) {
	calls := 0
	s := &Scheduler{MaxPerDay: 1, Runner: &api.Runner{Investigator: investigation.Investigator{
		Model: &countingModel{&calls}, DB: fake.DB("1"), Rules: tools.RuleTool(alerts.App{}),
		Memory: &investigation.Memory{Path: t.TempDir() + "/m.json"}, Skills: "../../skills", Log: func(string, ...any) {},
	}}}
	s.AddWatch("first check", time.Hour)
	s.AddWatch("second check", time.Hour)
	s.runDueWatches(context.Background())
	if s.asks != 1 || s.runs != 0 {
		t.Fatal("asks", s.asks, "runs", s.runs)
	}
}

// countingModel just stops, so a watch run finishes fast.
type countingModel struct{ n *int }

func (c countingModel) Call(context.Context, string, []harness.Tool, []harness.Message) (*harness.Reply, error) {
	*c.n++
	return &fake.Finished, nil
}
