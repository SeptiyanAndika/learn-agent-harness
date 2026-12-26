package schedule

import (
	"context"
	"crypto/rand"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"risk-monitor/internal/api"
	"risk-monitor/internal/investigation"
)

func newID() string { return strings.ToLower(rand.Text()[:8]) }

// Scheduler wakes the agent, so nobody has to press a button.
type Scheduler struct {
	Runner     *api.Runner
	LastChange func(ctx context.Context, scenario string) (string, error) // tells if there is new data, no tokens
	Missed     func(ctx context.Context, scenario string, found []string) ([]string, error)
	Notify     func(investigation.Scan, investigation.Finding)
	MaxPerDay  int // a limit on scans, and the same limit on repeated asks, to protect your bill

	// These are lost on restart; use a table in production.
	told    map[string]bool   // findings already sent today
	scanned map[string]string // the data at the last check of each scan
	day     string
	runs    int
	asks    int // repeated asks count apart, so they cannot use up the scans' runs

	wmu     sync.Mutex
	watches []*watch // a person's instructions, repeated on a timer
}

// watch is a free instruction a person asked to run again and again.
type watch struct {
	id          string
	instruction string
	every       time.Duration
	last        time.Time
}

// AddWatch registers a repeating instruction. The person typed it, so it sets
// the goal, not the agent's powers.
func (s *Scheduler) AddWatch(instruction string, every time.Duration) error {
	if every < time.Minute {
		return fmt.Errorf("a watch must repeat every minute at most")
	}
	s.wmu.Lock()
	defer s.wmu.Unlock()
	if len(s.watches) >= 20 {
		return fmt.Errorf("too many watches")
	}
	s.watches = append(s.watches, &watch{id: newID(), instruction: instruction, every: every})
	log.Printf("watching %q every %s", api.Shorten(instruction), every)
	return nil
}

// Watches lists the active repeats, newest first.
func (s *Scheduler) Watches() []api.WatchView {
	s.wmu.Lock()
	defer s.wmu.Unlock()
	out := make([]api.WatchView, 0, len(s.watches))
	for i := len(s.watches) - 1; i >= 0; i-- {
		w := s.watches[i]
		out = append(out, api.WatchView{ID: w.id, Instruction: w.instruction, EveryMin: int(w.every / time.Minute)})
	}
	return out
}

// StopWatch cancels one repeat. It reports whether it was found.
func (s *Scheduler) StopWatch(id string) bool {
	s.wmu.Lock()
	defer s.wmu.Unlock()
	for i, w := range s.watches {
		if w.id == id {
			s.watches = append(s.watches[:i], s.watches[i+1:]...)
			return true
		}
	}
	return false
}

// runDueWatches starts any watch whose time has come. Each run is a session.
func (s *Scheduler) runDueWatches(ctx context.Context) {
	now := time.Now()
	s.wmu.Lock()
	var due []string
	for _, w := range s.watches {
		if now.Sub(w.last) >= w.every {
			w.last = now
			due = append(due, w.instruction)
		}
	}
	s.wmu.Unlock()
	s.newDay()
	for _, instruction := range due {
		if s.asks >= s.MaxPerDay {
			log.Printf("daily limit of %d repeated asks reached, skipping %q", s.MaxPerDay, api.Shorten(instruction))
			continue
		}
		s.asks++
		go s.Runner.RunAsk(ctx, instruction)
	}
}

// Start wakes the agent now and then every interval.
func (s *Scheduler) Start(ctx context.Context, every time.Duration) {
	s.wake(ctx)
	tick := time.NewTicker(every)
	defer tick.Stop()
	watchTick := time.NewTicker(time.Minute) // check the person's watches often
	defer watchTick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			s.wake(ctx)
		case <-watchTick.C:
			s.runDueWatches(ctx)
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

// newDay resets the daily limits when the date changes.
func (s *Scheduler) newDay() {
	if today := time.Now().UTC().Format(time.DateOnly); today != s.day {
		s.day, s.runs, s.asks, s.told = today, 0, 0, map[string]bool{}
	}
}

// run reports whether the agent finished with a report.
func (s *Scheduler) run(ctx context.Context, scan investigation.Scan) bool {
	s.newDay()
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
