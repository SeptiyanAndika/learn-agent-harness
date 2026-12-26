package api

import (
	"crypto/rand"
	"strings"
	"sync"
	"time"

	"risk-monitor/internal/harness"
	"risk-monitor/internal/investigation"
)

// Step is one thing the agent did, in order. The page shows these as a timeline.
type Step struct {
	At      time.Time `json:"at"`
	Kind    string    `json:"kind"` // "think" or "exec"; Bonus: "ask", "answer", "plan" or "error"; "task" for a helper; "guard" for a guardrail that did something
	Text    string    `json:"text,omitempty"`
	Tool    string    `json:"tool,omitempty"`
	Input   string    `json:"input,omitempty"`
	Output  string    `json:"output,omitempty"`
	IsError bool      `json:"isError,omitempty"`
	Millis  int64     `json:"millis,omitempty"`
	By      string    `json:"by,omitempty"` // the helper that did it; empty for the main agent
}

// Session is one run of the agent, with every step it took.
type Session struct {
	ID       string                  `json:"id"`
	Scenario string                  `json:"scenario"`
	Title    string                  `json:"title"`
	Status   string                  `json:"status"` // running, done or failed; Bonus: waiting, for a person
	Started  time.Time               `json:"started"`
	Steps    []Step                  `json:"steps"`
	Count    int                     `json:"count"` // all steps, so the page knows when to load them again
	Verdicts []investigation.Finding `json:"verdicts,omitempty"`
	Plan     *investigation.Plan     `json:"plan,omitempty"` // Bonus: only in plan mode
	// Bonus: what the agent wants to know before it plans
	Questions []investigation.Question `json:"questions,omitempty"`

	talk  *investigation.Talk // Bonus: lets a person continue the conversation
	asked int
}

// Sessions keeps the most recent runs, so a page can show them and a person can
// continue them. LoadSessions also keeps them on disk.
type Sessions struct {
	mu   sync.Mutex
	list []*Session // newest first
	dir  string     // Bonus: one JSON file per session; empty keeps them in memory
}

const keepSessions = 200

func (s *Sessions) begin(scenario, title string) *Session {
	s.mu.Lock()
	defer s.mu.Unlock()
	sess := &Session{
		ID: strings.ToLower(rand.Text()[:8]), Scenario: scenario, Title: title,
		Status: "running", Started: time.Now().UTC(), Steps: []Step{}, talk: &investigation.Talk{},
	}
	s.list = append([]*Session{sess}, s.list...)
	for len(s.list) > keepSessions {
		s.remove(s.list[len(s.list)-1])
		s.list = s.list[:len(s.list)-1]
	}
	s.save(sess)
	return sess
}

// step records one event. It never trusts the size of model output.
func (s *Sessions) step(sess *Session, by string, e harness.Event) {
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
		Input: cut(string(e.Input)), Output: cut(e.Output), IsError: e.IsError, Millis: e.Millis, By: by,
	})
}

// watch writes down every step of the agent and its helpers. Helpers work at the
// same time, and step has a lock.
func (s *Sessions) watch(inv *investigation.Investigator, sess *Session) {
	inv.OnEvent = func(e harness.Event) { s.step(sess, "", e) }
	inv.OnHelper = func(name string, e harness.Event) { s.step(sess, name, e) }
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
	s.save(sess)
}

// All returns a copy of every session, newest first. The page reads the copies
// while a running agent still adds steps to the originals.
func (s *Sessions) All() []*Session {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]*Session, len(s.list)) // never nil, so the page always gets a list
	for i, sess := range s.list {
		c := *sess
		c.Count = len(c.Steps)
		out[i] = &c
	}
	return out
}

// Brief is All without the long parts. The list on the page only needs to know
// which skills each session loaded.
func (s *Sessions) Brief() []*Session {
	out := s.All()
	for _, sess := range out {
		var steps []Step
		for _, st := range sess.Steps {
			if st.Tool == "load_skill" {
				st.Output = ""
				steps = append(steps, st)
			}
		}
		sess.Steps, sess.Verdicts, sess.Plan, sess.Questions = steps, nil, nil, nil
	}
	return out
}

// Get returns a copy of one session with everything the page shows.
func (s *Sessions) Get(id string) *Session {
	for _, sess := range s.All() {
		if sess.ID == id {
			return sess
		}
	}
	return nil
}
