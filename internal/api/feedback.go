package api

import (
	"encoding/json"
	"io"
	"net/http"
	"time"

	"risk-monitor/internal/investigation"
)

// feedbackRoutes let a person say if a message was useful. The agent reads the
// answer next time, but only as a hint. Only people who work on fraud should
// reach this, so put your login check in fromApp.
func (r *Runner) feedbackRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/feedback", fromApp(func(w http.ResponseWriter, _ *http.Request) {
		list, err := r.Investigator.Memory.Feedback()
		if err != nil {
			r.Investigator.Log("feedback: %v", err)
			http.Error(w, "could not read the feedback, see the server log", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, list)
	}))
	mux.HandleFunc("POST /api/feedback", fromApp(func(w http.ResponseWriter, req *http.Request) {
		var body struct {
			Session, Subject, Reason string
			Useful                   *bool // a pointer, so a missing answer is not "false alarm"
		}
		if err := json.NewDecoder(io.LimitReader(req.Body, 4096)).Decode(&body); err != nil || body.Useful == nil {
			http.Error(w, "say if the message was useful", http.StatusBadRequest)
			return
		}
		sess := r.Sessions.Get(body.Session)
		if sess == nil {
			http.Error(w, errNoSession.Error(), http.StatusNotFound)
			return
		}
		for _, f := range sess.Verdicts {
			if f.Subject != body.Subject || f.Verdict == "cleared" { // nobody got a message about a cleared case
				continue
			}
			if err := r.Investigator.Memory.SaveFeedback(investigation.Feedback{
				Time: time.Now().UTC(), Session: sess.ID, Subject: f.Subject, Verdict: f.Verdict, Useful: *body.Useful, Reason: body.Reason,
			}); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			writeJSON(w, http.StatusOK, map[string]string{"status": "saved"})
			return
		}
		http.Error(w, "there was no message about this case", http.StatusNotFound)
	}))
}
