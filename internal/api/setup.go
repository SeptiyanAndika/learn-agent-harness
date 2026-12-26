package api

import (
	"net/http"
	"time"

	"risk-monitor/internal/investigation"
)

// FoundView is one verdict, with the session it came from.
type FoundView struct {
	Session  string    `json:"session"`
	Scenario string    `json:"scenario"`
	Title    string    `json:"title"`
	Started  time.Time `json:"started"`
	investigation.Finding
}

// setupRoutes shows how the agent is built and what it found. These routes only
// read: changing the agent from a page needs a login first.
func (r *Runner) setupRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/setup", fromApp(func(w http.ResponseWriter, _ *http.Request) {
		setup, err := r.Investigator.Setup()
		if err != nil {
			r.Investigator.Log("setup: %v", err)
			http.Error(w, "could not read the setup, see the server log", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"agent":    setup,
			"schedule": map[string]any{"on": r.AddWatch != nil, "everyMin": int(r.WakeEvery / time.Minute), "maxPerDay": r.MaxPerDay, "events": r.EventLimits},
		})
	}))
	mux.HandleFunc("GET /api/findings", fromApp(func(w http.ResponseWriter, _ *http.Request) {
		list := []FoundView{}
		for _, s := range r.Sessions.All() { // newest first
			for _, f := range s.Verdicts {
				list = append(list, FoundView{s.ID, s.Scenario, s.Title, s.Started, f})
			}
		}
		writeJSON(w, http.StatusOK, list)
	}))
	mux.HandleFunc("GET /api/memory", fromApp(func(w http.ResponseWriter, _ *http.Request) {
		list, err := r.Investigator.Memory.Latest(500)
		if err != nil {
			r.Investigator.Log("memory: %v", err)
			http.Error(w, "could not read the memory, see the server log", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, list)
	}))
}
