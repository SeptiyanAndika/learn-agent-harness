package api

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"time"

	"risk-monitor/internal/alerts"
	"risk-monitor/internal/harness"
	"risk-monitor/internal/investigation"
)

// Job is the latest result of one scan.
type Job struct {
	Status  string                `json:"status"` // running, done or failed
	Started time.Time             `json:"started"`
	Error   string                `json:"error,omitempty"`
	Report  *investigation.Report `json:"report,omitempty"`
}

// Runner runs scans and remembers the latest one of each.
type Runner struct {
	Investigator investigation.Investigator
	Sessions     *Sessions // Bonus: a record of what each run did

	mu   sync.Mutex
	jobs map[string]Job // lost on restart; use a table in production
}

var errBusy = errors.New("this agent is already running")

// Begin reserves a place. Each scenario is its own agent, so they can all run
// at once, but one agent never runs twice at the same time.
func (r *Runner) Begin(scenario string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.jobs[scenario].Status == "running" {
		return errBusy
	}
	if r.jobs == nil {
		r.jobs = map[string]Job{}
	}
	r.jobs[scenario] = Job{Status: "running", Started: time.Now().UTC()}
	return nil
}

// Run does the work. Call begin first.
func (r *Runner) Run(ctx context.Context, scan investigation.Scan) Job {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	// The app decides the scan, tables and time. The model does not.
	inv := r.Investigator
	var sess *Session
	if r.Sessions != nil {
		sess = r.Sessions.begin(scan.Scenario, scan.Title)
		inv.OnEvent = func(e harness.Event) { r.Sessions.step(sess, e) }
	}
	report, err := inv.Investigate(ctx, investigation.Case{Scan: scan, Tables: investigation.Tables, From: alerts.WindowFrom, To: alerts.WindowTo})
	if r.Sessions != nil {
		r.Sessions.finish(sess, report, err)
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	job := r.jobs[scan.Scenario]
	job.Status, job.Report = "done", report
	if err != nil {
		r.Investigator.Log("%s failed: %v", scan.Scenario, err)
		job.Status, job.Error = "failed", "the scan failed, see the server log"
	}
	r.jobs[scan.Scenario] = job
	return job
}

// Routes adds the agent to an existing app: list the scans, start
// one, and read the latest results.
func (r *Runner) Routes(mux *http.ServeMux) {
	// Your app's login check belongs here too.
	fromApp := func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, req *http.Request) {
			if req.Header.Get("X-App") == "" {
				http.Error(w, "call this from the app", http.StatusForbidden)
				return
			}
			next(w, req)
		}
	}

	mux.HandleFunc("GET /api/scans", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, investigation.Scans)
	})
	mux.HandleFunc("GET /api/sessions", fromApp(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, r.Sessions.All())
	}))
	mux.HandleFunc("GET /api/jobs", fromApp(func(w http.ResponseWriter, _ *http.Request) {
		r.mu.Lock()
		jobs := make(map[string]Job, len(r.jobs))
		for k, j := range r.jobs {
			jobs[k] = j
		}
		r.mu.Unlock()
		writeJSON(w, http.StatusOK, jobs)
	}))
	mux.HandleFunc("POST /api/scans/{scenario}/run", fromApp(func(w http.ResponseWriter, req *http.Request) {
		scan, err := investigation.FindScan(req.PathValue("scenario"))
		if err != nil {
			http.NotFound(w, req)
			return
		}
		if err := r.Begin(scan.Scenario); err != nil {
			http.Error(w, err.Error(), http.StatusTooManyRequests)
			return
		}
		go r.Run(context.Background(), scan)
		writeJSON(w, http.StatusAccepted, map[string]string{"status": "running"})
	}))
}
