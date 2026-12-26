package api

import (
	"crypto/rand"
	"encoding/json"
	"strings"
	"sync"
	"time"

	"risk-monitor/internal/harness"
	"risk-monitor/internal/investigation"
)

// Step is one thing the agent did, in order. The page shows these as a timeline.
type Step struct {
	At      time.Time `json:"at"`
	Kind    string    `json:"kind"` // "think" or "exec"
	Text    string    `json:"text,omitempty"`
	Tool    string    `json:"tool,omitempty"`
	Input   string    `json:"input,omitempty"`
	Output  string    `json:"output,omitempty"`
	IsError bool      `json:"isError,omitempty"`
	Millis  int64     `json:"millis,omitempty"`
}

// Session is one run of the agent, with every step it took.
type Session struct {
	ID       string                  `json:"id"`
	Scenario string                  `json:"scenario"`
	Title    string                  `json:"title"`
	Status   string                  `json:"status"` // running, done or failed
	Started  time.Time               `json:"started"`
	Steps    []Step                  `json:"steps"`
	Verdicts []investigation.Finding `json:"verdicts,omitempty"`
}

// Sessions keeps the most recent runs so a page can show them. Lost on
// restart; use a table in production.
type Sessions struct {
	mu   sync.Mutex
	list []*Session // newest first
}

const keepSessions = 20

func (s *Sessions) begin(scenario, title string) *Session {
	s.mu.Lock()
	defer s.mu.Unlock()
	sess := &Session{
		ID: strings.ToLower(rand.Text()[:8]), Scenario: scenario, Title: title,
		Status: "running", Started: time.Now().UTC(), Steps: []Step{},
	}
	s.list = append([]*Session{sess}, s.list...)
	if len(s.list) > keepSessions {
		s.list = s.list[:keepSessions]
	}
	return sess
}

// step records one event. It never trusts the size of model output.
func (s *Sessions) step(sess *Session, e harness.Event) {
	cut := func(t string) string {
		if len(t) > 2000 {
			return strings.ToValidUTF8(t[:2000], "") + "…"
		}
		return t
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	sess.Steps = append(sess.Steps, Step{
		At: time.Now().UTC(), Kind: e.Kind, Text: cut(e.Text), Tool: e.Tool,
		Input: cut(string(e.Input)), Output: cut(e.Output), IsError: e.IsError, Millis: e.Millis,
	})
}

func (s *Sessions) finish(sess *Session, r *investigation.Report, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sess.Status = "done"
	if err != nil {
		sess.Status = "failed"
	}
	if r != nil {
		sess.Verdicts = r.Findings
	}
}

// All returns a copy of every session, newest first. The page reads the copies
// while a running agent still adds steps to the originals.
func (s *Sessions) All() []*Session {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]*Session, len(s.list)) // never nil, so the page always gets a list
	for i, sess := range s.list {
		c := *sess
		out[i] = &c
	}
	return out
}

var _ = json.Marshal // sessions are sent as JSON by the routes
