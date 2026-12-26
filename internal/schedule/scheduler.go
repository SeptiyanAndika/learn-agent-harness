package schedule

import (
	"context"
	"log"
	"time"

	"risk-monitor/internal/api"
	"risk-monitor/internal/investigation"
)

// Scheduler wakes the agent, so nobody has to press a button.
type Scheduler struct {
	Runner     *api.Runner
	LastChange func(ctx context.Context, scenario string) (string, error) // tells if there is new data, no tokens
	Missed     func(ctx context.Context, scenario string, found []string) ([]string, error)
	Notify     func(investigation.Scan, investigation.Finding)
	MaxPerDay  int // a limit on automatic agent runs, to protect your bill

	// These are lost on restart; use a table in production.
	told    map[string]bool   // findings already sent today
	scanned map[string]string // the data at the last check of each scan
	day     string
	runs    int
}

// Start wakes the agent now and then every interval.
func (s *Scheduler) Start(ctx context.Context, every time.Duration) {
	s.wake(ctx)
	tick := time.NewTicker(every)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			s.wake(ctx)
		}
	}
}

// wake runs the scans one at a time. It skips a scan that has no new data.
func (s *Scheduler) wake(ctx context.Context) {
	if s.scanned == nil {
		s.scanned = map[string]string{}
	}
	for _, scan := range investigation.Scans {
		now, err := s.LastChange(ctx, scan.Scenario)
		if err != nil {
			log.Printf("%s: %v", scan.Scenario, err)
			continue
		}
		if now == s.scanned[scan.Scenario] {
			log.Printf("%s: no new data, the agent stays asleep", scan.Scenario)
			continue
		}
		if s.run(ctx, scan) {
			s.scanned[scan.Scenario] = now
		}
	}
}

// run reports whether the agent finished with a report.
func (s *Scheduler) run(ctx context.Context, scan investigation.Scan) bool {
	if today := time.Now().UTC().Format(time.DateOnly); today != s.day {
		s.day, s.runs, s.told = today, 0, map[string]bool{}
	}
	if s.runs >= s.MaxPerDay {
		log.Printf("daily limit of %d agent runs reached, skipping %s", s.MaxPerDay, scan.Scenario)
		return false
	}
	if err := s.Runner.Begin(scan.Scenario); err != nil {
		log.Printf("%s: %v", scan.Scenario, err)
		return false
	}
	s.runs++
	job := s.Runner.Run(ctx, scan)
	if job.Report == nil {
		return false // it failed; the next wake-up tries again
	}
	var found []string
	for _, f := range job.Report.Findings {
		found = append(found, f.Subject)
		key := scan.Scenario + "|" + f.Subject + "|" + f.Verdict
		if f.Verdict != "cleared" && !s.told[key] { // tell people once a day, not every hour
			s.told[key] = true
			s.Notify(scan, f)
		}
	}
	missed, err := s.Missed(ctx, scan.Scenario, found)
	if err != nil {
		log.Print("old rules: ", err)
	}
	for _, subject := range missed {
		log.Printf("MISSED %s: the old %s rule found it, the agent did not", subject, scan.Scenario)
	}
	return true
}
