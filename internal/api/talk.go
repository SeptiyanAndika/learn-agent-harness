package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"risk-monitor/internal/harness"
	"risk-monitor/internal/investigation"
)

const (
	maxQuestions = 20   // per session: every question sends the whole conversation again
	maxQuestion  = 1000 // letters
)

var (
	errNoSession = errors.New("this session is gone")
	errWorking   = errors.New("the agent is still working on this session")
	errEnough    = errors.New("this session has enough questions, start a new one")
)

// question reserves the session, so it answers one question at a time.
func (s *Sessions) question(id, text string) (*Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, sess := range s.list {
		switch {
		case sess.ID != id:
			continue
		case sess.Status == "running":
			return nil, errWorking
		case sess.Status == "waiting":
			return nil, errors.New("the agent is waiting for you: answer its questions or approve the plan first")
		case sess.Status == "failed":
			return nil, errors.New("this run failed, so there is nothing to continue")
		case sess.asked >= maxQuestions:
			return nil, errEnough
		}
		sess.asked++
		sess.Status = "running"
		sess.Steps = append(sess.Steps, Step{At: time.Now().UTC(), Kind: "ask", Text: text})
		s.save(sess)
		return sess, nil
	}
	return nil, errNoSession
}

// answer closes the question. A failed one leaves the session open for another.
func (s *Sessions) answer(sess *Session, text string, r *investigation.Report, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	defer s.save(sess)
	sess.Status = "done"
	if r != nil {
		sess.Verdicts = update(sess.Verdicts, r.Findings)
	}
	if err != nil {
		sess.Steps = append(sess.Steps, Step{At: time.Now().UTC(), Kind: "error", Text: "The agent could not answer. Ask again, or see the server log."})
		return
	}
	// The last thing the agent wrote is the answer, not a thought.
	if n := len(sess.Steps); n > 0 && sess.Steps[n-1].Kind == "think" {
		sess.Steps = append([]Step{}, sess.Steps[:n-1]...) // a new list: the page may be reading the old one
	}
	sess.Steps = append(sess.Steps, Step{At: time.Now().UTC(), Kind: "answer", Text: text})
}

// update replaces the verdicts that changed and keeps the others.
func update(old, changed []investigation.Finding) []investigation.Finding {
	out := append([]investigation.Finding{}, old...)
next:
	for _, f := range changed {
		for i := range out {
			if out[i].Subject == f.Subject {
				out[i] = f
				continue next
			}
		}
		out = append(out, f)
	}
	return out
}

// Discuss answers one question about a session. Call Sessions.question first.
func (r *Runner) Discuss(ctx context.Context, sess *Session, question string) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	inv := r.Investigator
	inv.OnEvent = func(e harness.Event) { r.Sessions.step(sess, e) }
	text, report, err := inv.Discuss(ctx, sess.talk, question)
	if err != nil {
		r.Investigator.Log("question failed: %v", err)
	}
	r.Sessions.answer(sess, text, report, err)
}

func (r *Runner) askSession(w http.ResponseWriter, req *http.Request) {
	var body struct{ Question string }
	err := json.NewDecoder(io.LimitReader(req.Body, 8192)).Decode(&body)
	question := strings.TrimSpace(body.Question)
	if n := len([]rune(question)); err != nil || n < 2 || n > maxQuestion {
		http.Error(w, "type a short question", http.StatusBadRequest)
		return
	}
	sess, err := r.Sessions.question(req.PathValue("id"), question)
	if err != nil {
		code := http.StatusConflict
		if errors.Is(err, errNoSession) {
			code = http.StatusNotFound
		}
		http.Error(w, err.Error(), code)
		return
	}
	go r.Discuss(context.Background(), sess, question)
	writeJSON(w, http.StatusAccepted, map[string]string{"status": "running"})
}
