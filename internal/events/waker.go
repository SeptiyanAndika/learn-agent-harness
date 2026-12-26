// Package events wakes the agent when something happens. There is no AI in this
// file: it only decides who gets a look.
package events

import (
	"context"
	"log"
	"time"
)

// Waker receives accounts with a new payment and starts the agent for the busy ones.
type Waker struct {
	Busy      func(ctx context.Context, account string) (bool, error) // a cheap SQL check, no tokens
	Start     func(ctx context.Context, account string)               // runs the agent, and returns when it is done
	Wait      time.Duration                                           // one run per account in this time
	MaxPerDay int                                                     // its own limit, apart from the schedule

	line  chan string
	slots chan struct{}

	// These are lost on restart; use a table in production.
	last map[string]time.Time // when each account was last checked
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
	if time.Since(w.last[account]) < w.Wait {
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
		return
	}
	w.runs++
	w.last[account] = time.Now()
	log.Printf("EVENT %s is busier than normal, waking the agent", account)
	go func() {
		w.slots <- struct{}{} // wait for a free place
		defer func() { <-w.slots }()
		w.Start(ctx, account)
	}()
}
