package investigation

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"time"
)

// Feedback is what a person said about one message: was it useful?
type Feedback struct {
	Time    time.Time `json:"time"`
	Session string    `json:"session"`
	Subject string    `json:"subject"`
	Verdict string    `json:"verdict"`
	Useful  bool      `json:"useful"`
	Reason  string    `json:"reason"`
}

const maxReason = 200 // letters: the agent reads this, so keep it short

// file is next to the memory: memory.json and memory-feedback.json.
func (m *Memory) file() string { return strings.TrimSuffix(m.Path, ".json") + "-feedback.json" }

func (m *Memory) loadFeedback() ([]Feedback, error) {
	raw, err := os.ReadFile(m.file())
	if errors.Is(err, os.ErrNotExist) {
		return []Feedback{}, nil
	}
	if err != nil {
		return nil, err
	}
	var all []Feedback
	return all, json.Unmarshal(raw, &all)
}

// Feedback returns every answer, oldest first.
func (m *Memory) Feedback() ([]Feedback, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.loadFeedback()
}

// SaveFeedback keeps one answer per finding. A new answer replaces the old one.
func (m *Memory) SaveFeedback(f Feedback) error {
	f.Reason = strings.Join(strings.Fields(f.Reason), " ")
	if len([]rune(f.Reason)) > maxReason {
		return errors.New("the reason is too long, use 200 letters at most")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	all, err := m.loadFeedback()
	if err != nil {
		return err
	}
	kept := []Feedback{}
	for _, old := range all {
		if old.Session != f.Session || old.Subject != f.Subject {
			kept = append(kept, old)
		}
	}
	b, err := json.MarshalIndent(append(kept, f), "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(m.file()+".tmp", b, 0o600); err != nil {
		return err
	}
	return os.Rename(m.file()+".tmp", m.file())
}

// said returns the last three answers about one subject, as the agent reads them.
// The caller holds the lock.
func (m *Memory) said(subject string) ([]string, error) {
	all, err := m.loadFeedback()
	out := []string{}
	for _, f := range all {
		if f.Subject != subject {
			continue
		}
		text := f.Time.Format(time.DateOnly) + " a person said about " + f.Verdict + ": "
		if f.Useful {
			text += "useful"
		} else {
			text += "false alarm"
		}
		if f.Reason != "" {
			text += ", because: " + f.Reason
		}
		out = append(out, text)
	}
	return out[max(0, len(out)-3):], err
}
