package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"risk-monitor/internal/alerts"
	"risk-monitor/internal/harness"
	"risk-monitor/internal/investigation"
)

const maxChanges = 10 // per plan: every change is another run of the agent

// decide reserves a session that waits for a person. With a change, the agent
// plans again. Without one, this is the approval.
func (s *Sessions) decide(id string, plan investigation.Plan, change string) (*Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, sess := range s.list {
		if sess.ID != id {
			continue
		}
		if sess.Status != "waiting" || sess.Plan == nil { // an answer is not an approval
			return nil, errors.New("this session has no plan to approve")
		}
		step := Step{At: time.Now().UTC(), Kind: "ask", Text: change}
		if change == "" {
			step.Kind, step.Text = "plan", plan.String()
			plan.Approved = true
		} else {
			changes := 0
			for _, st := range sess.Steps {
				if st.Kind == "ask" {
					changes++
				}
			}
			if changes >= maxChanges {
				return nil, errors.New("this plan has enough changes: edit the steps yourself, or start again")
			}
		}
		sess.Status, sess.Plan = "running", &plan
		sess.Steps = append(sess.Steps, step)
		s.save(sess)
		return sess, nil
	}
	return nil, errNoSession
}

// reply records the answers to the agent's questions. It never approves a plan.
func (s *Sessions) reply(id string, answers []string) (*Session, string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, sess := range s.list {
		if sess.ID != id {
			continue
		}
		if sess.Status != "waiting" || sess.Plan != nil || sess.Questions == nil {
			return nil, "", errors.New("this session has no open questions")
		}
		text, err := investigation.Answers(sess.Questions, answers)
		if err != nil {
			return nil, "", err
		}
		sess.Status = "running"
		sess.Steps = append(sess.Steps, Step{At: time.Now().UTC(), Kind: "ask", Text: text})
		s.save(sess)
		return sess, text, nil
	}
	return nil, "", errNoSession
}

func (s *Sessions) setQuestions(sess *Session, q []investigation.Question) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sess.Questions = q
	s.save(sess)
}

// setPlan shows a new version of the plan on the page.
func (s *Sessions) setPlan(sess *Session, p investigation.Plan) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sess.Plan = &p
	s.save(sess)
}

// wait gives the session back to the person. After a problem the plan is still
// there, not approved, so they can try again.
func (s *Sessions) wait(sess *Session, problem string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sess.wait(problem)
	s.save(sess)
}

func (sess *Session) wait(problem string) {
	sess.Status = "waiting"
	if problem == "" {
		return
	}
	sess.Steps = append(sess.Steps, Step{At: time.Now().UTC(), Kind: "error", Text: problem})
	if sess.Plan == nil { // the questions are still open
		return
	}
	fresh := investigation.Plan{Steps: append([]investigation.PlanStep{}, sess.Plan.Steps...)}
	for i := range fresh.Steps {
		fresh.Steps[i].Status, fresh.Steps[i].Why = "todo", ""
	}
	sess.Plan = &fresh
}

// Propose lets the agent write a plan, or ask questions first. say holds the
// person's answers, or the change they want.
func (r *Runner) Propose(ctx context.Context, sess *Session, ask, say string) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	inv := r.Investigator
	inv.OnEvent = func(e harness.Event) { r.Sessions.step(sess, e) }
	c := investigation.Case{Ask: ask, Tables: investigation.Tables, From: alerts.WindowFrom, To: alerts.WindowTo, Talk: sess.talk}
	plan, questions, err := inv.Propose(ctx, c, sess.Plan, say)
	switch {
	case err == nil && questions != nil:
		r.Sessions.setQuestions(sess, questions)
		r.Sessions.wait(sess, "")
		return
	case err == nil:
		r.Sessions.setPlan(sess, *plan)
		r.Sessions.wait(sess, "")
		return
	case sess.Plan == nil && sess.Questions == nil:
		r.Sessions.finish(sess, nil, err)
	default:
		r.Sessions.wait(sess, "The agent could not write the plan. Please try again.")
	}
	r.Investigator.Log("plan failed: %v", err)
}

// Follow does the work of the approved plan. Call Sessions.decide first.
func (r *Runner) Follow(ctx context.Context, sess *Session) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	inv := r.Investigator
	inv.OnEvent = func(e harness.Event) { r.Sessions.step(sess, e) }
	report, err := inv.Follow(ctx, sess.talk, *sess.Plan, func(p investigation.Plan) { r.Sessions.setPlan(sess, p) })
	if err != nil {
		r.Investigator.Log("plan failed: %v", err)
		r.Sessions.wait(sess, "The agent could not finish. Approve the plan to try again.")
		return
	}
	r.Sessions.finish(sess, report, nil)
}

// planSession is the person's answer: approve these steps, or ask for a change.
func (r *Runner) planSession(w http.ResponseWriter, req *http.Request) {
	var body struct {
		Steps   []string
		Approve bool
		Change  string
	}
	if err := json.NewDecoder(io.LimitReader(req.Body, 16384)).Decode(&body); err != nil {
		http.Error(w, "send the steps", http.StatusBadRequest)
		return
	}
	change := strings.TrimSpace(body.Change)
	if n := len([]rune(change)); body.Approve == (n > 0) || n > maxQuestion { // never approve by accident
		http.Error(w, "approve the plan, or say what to change", http.StatusBadRequest)
		return
	}
	plan, err := investigation.NewPlan(body.Steps) // the steps this person sees, with their edits
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	sess, err := r.Sessions.decide(req.PathValue("id"), plan, change)
	if err != nil {
		code := http.StatusConflict
		if errors.Is(err, errNoSession) {
			code = http.StatusNotFound
		}
		http.Error(w, err.Error(), code)
		return
	}
	if body.Approve {
		go r.Follow(context.Background(), sess)
	} else {
		go r.Propose(context.Background(), sess, "", change)
	}
	writeJSON(w, http.StatusAccepted, map[string]string{"status": "running"})
}

// answerSession takes one answer for each question. An empty one means "you decide".
func (r *Runner) answerSession(w http.ResponseWriter, req *http.Request) {
	var body struct{ Answers []string }
	if err := json.NewDecoder(io.LimitReader(req.Body, 8192)).Decode(&body); err != nil {
		http.Error(w, "send the answers", http.StatusBadRequest)
		return
	}
	sess, text, err := r.Sessions.reply(req.PathValue("id"), body.Answers)
	if err != nil {
		code := http.StatusConflict
		if errors.Is(err, errNoSession) {
			code = http.StatusNotFound
		}
		http.Error(w, err.Error(), code)
		return
	}
	go r.Propose(context.Background(), sess, "", text)
	writeJSON(w, http.StatusAccepted, map[string]string{"status": "running"})
}
