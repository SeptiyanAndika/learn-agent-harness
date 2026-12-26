// Package events wakes the agent when something happens. There is no AI in this
// file: it only decides who gets a look.
package events

import (
	"context"
	"errors"
	"log"
	"sync"
	"time"
)

// Waker receives accounts with a new payment and starts the agent for the busy ones.
type Waker struct {
	Busy      func(ctx context.Context, account string) (bool, error) // a cheap SQL check, no tokens
	Start     func(ctx context.Context, account string)               // runs the agent, and returns when it is done
	Wait      time.Duration                                           // one run per account in this time
	MaxPerDay int                                                     // its own limit, apart from the schedule
	Again     func(ctx context.Context, account, why string)          // runs the second look
	LookAfter time.Duration                                           // for a demo: the second look comes after this time, whatever the agent asked

	line  chan string
	slots chan struct{}

	// These are lost on restart; use a table in production.
	mu   sync.Mutex
	last map[string]time.Time // when each account was last checked
	soon map[string]bool      // accounts with a second look planned
	day  string
	runs int
}

const (
	lineLength = 100 // accounts that may wait for the SQL check
	atOnce     = 3   // agents that may work at the same time
)

// Listen starts the loop that checks the accounts one by one. Call it once,
// before Seen.
func (w *Waker) Listen(ctx context.Context) {
	w.line, w.slots, w.last = make(chan string, lineLength), make(chan struct{}, atOnce), map[string]time.Time{}
	w.soon = map[string]bool{}
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case account := <-w.line:
				w.check(ctx, account)
			}
		}
	}()
}

// Seen puts an account in the line and returns at once, so a payment never waits
// for the agent. It reports false when the line is full.
func (w *Waker) Seen(account string) bool {
	select {
	case w.line <- account:
		return true
	default:
		return false
	}
}

func (w *Waker) check(ctx context.Context, account string) {
	w.mu.Lock()
	last := w.last[account]
	w.mu.Unlock()
	if time.Since(last) < w.Wait {
		return // the agent just looked at this account
	}
	busy, err := w.Busy(ctx, account)
	if err != nil {
		log.Printf("event %s: %v", account, err)
		return
	}
	if !busy {
		return
	}
	if w.count(account) {
		log.Printf("EVENT %s is busier than normal, waking the agent", account)
		go w.run(func() { w.Start(ctx, account) })
	}
}

// Later plans one more look at an account. The agent asks for it, and this code
// decides: there is only one at a time, and it uses up the same daily limit.
func (w *Waker) Later(ctx context.Context, account string, after time.Duration, why string) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.soon[account] {
		return errors.New("a second look is already planned")
	}
	w.soon[account] = true
	if w.LookAfter > 0 {
		after = w.LookAfter
	}
	log.Printf("LATER %s: looking again in %s", account, after)
	go func() {
		select {
		case <-ctx.Done():
			return
		case <-time.After(after):
		}
		w.mu.Lock()
		delete(w.soon, account)
		w.mu.Unlock()
		if w.count(account) {
			w.run(func() { w.Again(ctx, account, why) })
		}
	}()
	return nil
}

// count uses up one run of today. It reports false when there are none left.
func (w *Waker) count(account string) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	if today := time.Now().UTC().Format(time.DateOnly); today != w.day {
		w.day, w.runs = today, 0
		for a, at := range w.last { // forget old accounts, so the list stays small
			if time.Since(at) >= w.Wait {
				delete(w.last, a)
			}
		}
	}
	if w.runs >= w.MaxPerDay {
		log.Printf("daily limit of %d event runs reached, skipping %s", w.MaxPerDay, account)
		return false
	}
	w.runs++
	w.last[account] = time.Now()
	return true
}

// run waits for a free place, so only a few agents work at the same time.
func (w *Waker) run(agent func()) {
	w.slots <- struct{}{}
	defer func() { <-w.slots }()
	agent()
}
