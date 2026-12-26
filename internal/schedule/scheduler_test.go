package schedule

import (
	"context"
	"testing"

	"risk-monitor/internal/alerts"
	"risk-monitor/internal/api"
	"risk-monitor/internal/fake"
	"risk-monitor/internal/investigation"
	"risk-monitor/internal/tools"
)

func TestAgentWakesOnlyForNewData(t *testing.T) {
	s := &fake.Script{}
	for range 2 * len(investigation.Scans) {
		s.Replies = append(s.Replies, fake.ReportWith("14"), fake.Finished)
	}
	data, told := "1", 0
	sch := &Scheduler{
		Runner: &api.Runner{Investigator: investigation.Investigator{
			Model: s, DB: fake.DB("14"), Rules: tools.RuleTool(alerts.App{}), Memory: &investigation.Memory{Path: t.TempDir() + "/m.json"}, Skills: "../../skills", Log: t.Logf,
		}},
		MaxPerDay:  2 * len(investigation.Scans),
		LastChange: func(context.Context, string) (string, error) { return data, nil },
		Missed:     func(context.Context, string, []string) ([]string, error) { return nil, nil },
		Notify:     func(investigation.Scan, investigation.Finding) { told++ },
	}
	ctx := context.Background()
	sch.wake(ctx)
	sch.wake(ctx) // nothing new: no tokens
	if sch.runs != len(investigation.Scans) || told != len(investigation.Scans) || len(s.Seen) != 2*len(investigation.Scans) {
		t.Fatal("runs", sch.runs, "told", told, "model calls", len(s.Seen))
	}
	data = "2"
	sch.wake(ctx) // new data, same findings: check again, but tell nobody twice
	if sch.runs != 2*len(investigation.Scans) || told != len(investigation.Scans) {
		t.Fatal("runs", sch.runs, "told", told)
	}
	data = "3"
	sch.wake(ctx)
	if sch.runs != 2*len(investigation.Scans) {
		t.Fatal("went over the daily limit")
	}
}
