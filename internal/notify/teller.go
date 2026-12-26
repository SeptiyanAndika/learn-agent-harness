// Package notify decides when a person gets a message. An agent that says too
// much is soon ignored.
package notify

import (
	"encoding/json"
	"errors"
	"log"
	"os"
	"sync"
	"time"

	"risk-monitor/internal/investigation"
)

const quiet = 24 * time.Hour // the same case with the same result is news once a day

// Teller sends a finding to a person, but only when it is new and not cleared.
type Teller struct {
	Path string // a JSON file; use a table in production
	Send func(investigation.Finding)

	mu sync.Mutex
}

// Tell reports whether the person got a message.
func (t *Teller) Tell(f investigation.Finding) bool {
	if f.Verdict == "cleared" {
		return false
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	told := map[string]time.Time{}
	raw, err := os.ReadFile(t.Path)
	if err == nil {
		err = json.Unmarshal(raw, &told)
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Printf("%s: %v", t.Path, err) // better one message too many than none
		told = map[string]time.Time{}
	}
	for k, at := range told {
		if time.Since(at) >= quiet {
			delete(told, k)
		}
	}
	key := f.Subject + "|" + f.Verdict
	if _, ok := told[key]; ok {
		return false
	}
	// Save first, then send. The other way around, a crash in between would send
	// the same message again and again. The case is always under Findings.
	told[key] = time.Now().UTC()
	if err := t.save(told); err != nil {
		log.Printf("%s: %v", t.Path, err)
	}
	t.Send(f)
	return true
}

func (t *Teller) save(told map[string]time.Time) error {
	b, err := json.MarshalIndent(told, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(t.Path+".tmp", b, 0o600); err != nil {
		return err
	}
	return os.Rename(t.Path+".tmp", t.Path)
}
