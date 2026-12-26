package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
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
	Sessions     *Sessions                                           // Bonus: a record of what each run did
	AddWatch     func(instruction string, every time.Duration) error // Bonus: set in auto mode
	Watches      func() []WatchView
	StopWatch    func(id string) bool
	WakeEvery    time.Duration // Bonus: only for the page
	MaxPerDay    int
	Seen         func(account string) bool                           // set in auto mode: an account has a new payment
	RulesFor     func(from, to time.Time) harness.Tool               // the saved rules, for another hour
	Later        func(account string, look investigation.Look) error // plans a second look
	EventLimits  *EventLimits                                        // only for the page

	mu   sync.Mutex
	jobs map[string]Job // lost on restart; use a table in production
}

// WatchView is what the page shows for one active repeat.
type WatchView struct {
	ID          string `json:"id"`
	Instruction string `json:"instruction"`
	EveryMin    int    `json:"everyMin"`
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
	c := investigation.Case{Scan: scan, Tables: investigation.Tables, From: alerts.WindowFrom, To: alerts.WindowTo}
	if sess != nil {
		c.Talk = sess.talk // keep the conversation, so a person can continue it
	}
	report, err := inv.Investigate(ctx, c)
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

// RunAsk starts a one-off session from a person's instruction. It does not use
// the per-scenario slots, so many asks can run at once.
func (r *Runner) RunAsk(ctx context.Context, instruction string) error {
	_, err := r.once(ctx, r.Investigator, investigation.Case{
		Scan: investigation.Scan{Scenario: "ask", Title: Shorten(instruction)}, Ask: instruction,
		Tables: investigation.Tables, From: alerts.WindowFrom, To: alerts.WindowTo,
	})
	return err
}

// once runs one case in its own session. A question and an event both use it.
func (r *Runner) once(ctx context.Context, inv investigation.Investigator, c investigation.Case) (*investigation.Report, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	var sess *Session
	if r.Sessions != nil {
		sess = r.Sessions.begin(c.Scan.Scenario, c.Scan.Title)
		inv.OnEvent = func(e harness.Event) { r.Sessions.step(sess, e) }
		c.Talk = sess.talk
	}
	report, err := inv.Investigate(ctx, c)
	if r.Sessions != nil {
		r.Sessions.finish(sess, report, err)
	}
	if err != nil {
		r.Investigator.Log("%s failed: %v", c.Scan.Scenario, err)
	}
	return report, err
}

func Shorten(s string) string {
	s = strings.TrimSpace(s)
	if r := []rune(s); len(r) > 48 { // runes, so a letter is never cut in half
		return string(r[:48]) + "…"
	}
	return s
}

// fromApp refuses calls from other websites. Your app's login check belongs here too.
func fromApp(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		if req.Header.Get("X-App") == "" {
			http.Error(w, "call this from the app", http.StatusForbidden)
			return
		}
		next(w, req)
	}
}

// Routes adds the agent to an existing app: list the scans, start
// one, and read the latest results.
func (r *Runner) Routes(mux *http.ServeMux) {
	r.setupRoutes(mux)
	mux.HandleFunc("GET /api/scans", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, investigation.Scans)
	})
	mux.HandleFunc("GET /api/sessions", fromApp(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, r.Sessions.Brief())
	}))
	mux.HandleFunc("GET /api/sessions/{id}", fromApp(func(w http.ResponseWriter, req *http.Request) {
		sess := r.Sessions.Get(req.PathValue("id"))
		if sess == nil {
			http.NotFound(w, req)
			return
		}
		writeJSON(w, http.StatusOK, sess)
	}))
	mux.HandleFunc("POST /api/ask", fromApp(func(w http.ResponseWriter, req *http.Request) {
		var body struct {
			Instruction string
			EveryMin    int
			Plan        bool // Bonus: agree on a plan first
		}
		if err := json.NewDecoder(io.LimitReader(req.Body, 4096)).Decode(&body); err != nil ||
			len(strings.TrimSpace(body.Instruction)) < 4 {
			http.Error(w, "type a short instruction", http.StatusBadRequest)
			return
		}
		if body.Plan {
			if body.EveryMin > 0 {
				http.Error(w, "a plan needs a person to approve it, so it cannot repeat", http.StatusBadRequest)
				return
			}
			sess := r.Sessions.begin("ask", Shorten(body.Instruction))
			go r.Propose(context.Background(), sess, body.Instruction, "")
			writeJSON(w, http.StatusAccepted, map[string]string{"status": "planning", "session": sess.ID})
			return
		}
		if body.EveryMin > 0 { // repeat on a schedule, like Lesson 7 but with your words
			if r.AddWatch == nil {
				http.Error(w, "start the server with \"auto\" to repeat a check", http.StatusBadRequest)
				return
			}
			if err := r.AddWatch(body.Instruction, time.Duration(body.EveryMin)*time.Minute); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			writeJSON(w, http.StatusAccepted, map[string]string{"status": "watching"})
			return
		}
		go r.RunAsk(context.Background(), body.Instruction)
		writeJSON(w, http.StatusAccepted, map[string]string{"status": "running"})
	}))
	mux.HandleFunc("POST /api/events", fromApp(r.event))
	r.feedbackRoutes(mux)
	mux.HandleFunc("POST /api/sessions/{id}/ask", fromApp(r.askSession))
	mux.HandleFunc("POST /api/sessions/{id}/plan", fromApp(r.planSession))
	mux.HandleFunc("POST /api/sessions/{id}/answers", fromApp(r.answerSession))
	mux.HandleFunc("GET /api/watches", fromApp(func(w http.ResponseWriter, _ *http.Request) {
		list := []WatchView{}
		if r.Watches != nil {
			list = r.Watches()
		}
		writeJSON(w, http.StatusOK, list)
	}))
	mux.HandleFunc("POST /api/watches/{id}/stop", fromApp(func(w http.ResponseWriter, req *http.Request) {
		if r.StopWatch == nil || !r.StopWatch(req.PathValue("id")) {
			http.NotFound(w, req)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "stopped"})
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
