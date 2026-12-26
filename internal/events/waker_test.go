package events

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

// start returns a Waker without its loop, so a test decides when an account is checked.
func start(w *Waker) chan string {
	started := make(chan string, 100)
	w.line, w.slots, w.last = make(chan string, lineLength), make(chan struct{}, atOnce), map[string]time.Time{}
	w.soon = map[string]bool{}
	if w.Start == nil {
		w.Start = func(_ context.Context, a string) { started <- a }
	}
	return started
}

func TestOneRunPerAccount(t *testing.T) {
	deposits, checks := map[string]int{}, 0
	w := &Waker{Wait: 10 * time.Minute, MaxPerDay: 2,
		Busy: func(_ context.Context, a string) (bool, error) { checks++; return deposits[a] >= 10, nil }}
	start(w)
	send := func(a string) { deposits[a]++; w.check(t.Context(), a) }
	for range 14 {
		send("A-1")
	}
	for range 9 {
		send("A-2") // never busy
	}
	if w.runs != 1 || checks != 10+9 {
		t.Fatal("runs", w.runs, "checks", checks)
	}
	w.last["A-1"] = time.Now().Add(-w.Wait)
	send("A-1") // still busy, and the wait is over
	send("A-2") // the 10th, but over the daily limit
	if w.runs != 2 || !w.last["A-2"].IsZero() {
		t.Fatal("went over the daily limit")
	}
	w.day = "yesterday"
	send("A-2")
	if w.runs != 1 || w.last["A-2"].IsZero() {
		t.Fatal("a new day starts a new limit")
	}
}

func TestOnlyAFewAgentsAtOnce(t *testing.T) {
	working, leave := make(chan bool, 100), make(chan bool)
	w := &Waker{Wait: time.Minute, MaxPerDay: 50,
		Busy:  func(context.Context, string) (bool, error) { return true, nil },
		Start: func(context.Context, string) { working <- true; <-leave }}
	start(w)
	for i := range atOnce + 2 {
		w.check(t.Context(), fmt.Sprint("A-", i))
	}
	for range atOnce {
		<-working
	}
	select {
	case <-working:
		t.Fatal("too many agents at once")
	case <-time.After(50 * time.Millisecond):
	}
	leave <- true // one is done, so the next one may start
	<-working
	close(leave)
}

func TestAFailedCheckStartsNothing(t *testing.T) {
	w := &Waker{Wait: time.Minute, MaxPerDay: 5,
		Busy: func(context.Context, string) (bool, error) { return true, errors.New("no database") }}
	start(w)
	w.check(t.Context(), "A-1")
	if w.runs != 0 {
		t.Fatal("started without a check")
	}
}

func TestTheLoopAndTheFullLine(t *testing.T) {
	w := &Waker{Wait: time.Minute, MaxPerDay: 5, Busy: func(context.Context, string) (bool, error) { return true, nil }}
	started := make(chan string)
	w.Start = func(_ context.Context, a string) { started <- a }
	w.Listen(t.Context())
	if !w.Seen("A-1") || <-started != "A-1" {
		t.Fatal("the event did not start the agent")
	}
	w = &Waker{} // no loop now, so nobody empties the line
	start(w)
	for range lineLength {
		w.Seen("A-1")
	}
	if w.Seen("A-1") {
		t.Fatal("a full line must say no")
	}
}

func TestASecondLook(t *testing.T) {
	again := make(chan string, 9)
	w := &Waker{Wait: time.Minute, MaxPerDay: 1, Again: func(_ context.Context, a, why string) { again <- a + ": " + why }}
	start(w)
	if err := w.Later(t.Context(), "A-1", 20*time.Millisecond, "did the money leave?"); err != nil {
		t.Fatal(err)
	}
	if w.Later(t.Context(), "A-1", time.Millisecond, "again") == nil {
		t.Fatal("planned two looks at one account")
	}
	if got := <-again; got != "A-1: did the money leave?" {
		t.Fatal(got)
	}
	w.LookAfter = time.Millisecond
	w.Later(t.Context(), "A-2", time.Hour, "over the daily limit")
	select {
	case got := <-again:
		t.Fatal("went over the daily limit", got)
	case <-time.After(50 * time.Millisecond):
	}
}
