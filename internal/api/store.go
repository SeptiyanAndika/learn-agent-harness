package api

import (
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"
	"slices"
	"time"

	"risk-monitor/internal/investigation"
)

// saved is one session on disk: what the page shows, plus the conversation that
// lets a person continue it. The page never gets the conversation itself.
type saved struct {
	Session *Session
	Talk    *investigation.Talk
	Asked   int
}

// LoadSessions reads the sessions of earlier runs. Each one is a JSON file. For
// a real product, replace save, remove and this function with a table.
func LoadSessions(dir string) (*Sessions, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	s := &Sessions{dir: dir}
	files, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return nil, err
	}
	for _, file := range files {
		raw, err := os.ReadFile(file)
		if err != nil {
			return nil, err
		}
		var f saved
		if err := json.Unmarshal(raw, &f); err != nil || f.Session == nil || f.Talk == nil || s.path(f.Session.ID) != file {
			log.Printf("skipped %s: not a saved session", file) // one bad file must not stop the app
			continue
		}
		sess := f.Session
		sess.talk, sess.asked = f.Talk, f.Asked
		sess.talk.Reopen()
		if sess.Status == "running" && (sess.Plan != nil || sess.Questions != nil) && sess.asked == 0 { // stopped before the report
			sess.wait("The app stopped before the agent finished. Nothing is lost: try again.")
		}
		if sess.Status == "running" { // the app stopped in the middle
			sess.Status = "failed"
			if sess.talk.Ready() { // only a question was lost, so the session can go on
				sess.Status = "done"
			}
			sess.Steps = append(sess.Steps, Step{At: time.Now().UTC(), Kind: "error", Text: "The app stopped before the agent finished."})
		}
		s.list = append(s.list, sess)
	}
	slices.SortFunc(s.list, func(a, b *Session) int { return b.Started.Compare(a.Started) })
	return s, nil
}

func (s *Sessions) path(id string) string { return filepath.Join(s.dir, id+".json") }

// save writes one session. Without a folder, sessions live only in memory.
func (s *Sessions) save(sess *Session) {
	if s.dir == "" {
		return
	}
	b, err := json.MarshalIndent(saved{sess, sess.talk, sess.asked}, "", " ")
	if err == nil {
		tmp := s.path(sess.ID) + ".tmp" // write, then rename: a crash never leaves half a file
		if err = os.WriteFile(tmp, b, 0o600); err == nil {
			err = os.Rename(tmp, s.path(sess.ID))
		}
	}
	if err != nil {
		log.Printf("session %s was not saved: %v", sess.ID, err)
	}
}

func (s *Sessions) remove(sess *Session) {
	if s.dir == "" {
		return
	}
	if err := os.Remove(s.path(sess.ID)); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Print(err)
	}
}
