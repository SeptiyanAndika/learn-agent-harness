package investigation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"risk-monitor/internal/harness"
)

// Plan is what a person agrees on before the agent reads the data. A Plan never
// changes: every update makes a new one, so the page can read the old one safely.
type Plan struct {
	Steps    []PlanStep `json:"steps"`
	Approved bool       `json:"approved"`
}

type PlanStep struct {
	Text   string `json:"text"`
	Status string `json:"status"` // todo, done or skipped
	Why    string `json:"why,omitempty"`
}

const maxSteps = 8

// NewPlan checks the steps, from the agent or from a person.
func NewPlan(steps []string) (Plan, error) {
	var p Plan
	for _, text := range steps {
		if text = strings.TrimSpace(text); text == "" || len([]rune(text)) > 200 {
			return Plan{}, errors.New("a step needs 1 to 200 letters")
		}
		p.Steps = append(p.Steps, PlanStep{Text: text, Status: "todo"})
	}
	if len(p.Steps) == 0 || len(p.Steps) > maxSteps {
		return Plan{}, fmt.Errorf("a plan needs 1 to %d steps", maxSteps)
	}
	return p, nil
}

// close marks one step, and returns the new plan.
func (p Plan) close(step int, status, why string) (Plan, error) {
	switch {
	case step < 1 || step > len(p.Steps):
		return p, fmt.Errorf("there is no step %d", step)
	case p.Steps[step-1].Status != "todo":
		return p, fmt.Errorf("step %d is already closed", step)
	case status != "done" && status != "skipped":
		return p, fmt.Errorf("unknown status %q", status)
	case status == "skipped" && strings.TrimSpace(why) == "":
		return p, errors.New("say why you skip this step")
	case len([]rune(why)) > 300:
		return p, errors.New("the reason is too long")
	}
	if status == "done" {
		why = ""
	}
	p.Steps = slices.Clone(p.Steps)
	p.Steps[step-1].Status, p.Steps[step-1].Why = status, why
	return p, nil
}

// open returns an error while a step is not closed yet.
func (p Plan) open() error {
	for i, s := range p.Steps {
		if s.Status == "todo" {
			return fmt.Errorf("step %d is still open: do it, or skip it with a reason", i+1)
		}
	}
	return nil
}

func (p Plan) String() string {
	var b strings.Builder
	for i, s := range p.Steps {
		fmt.Fprintf(&b, "%d. %s\n", i+1, s.Text)
	}
	return b.String()
}

// planPolicy is the lock. Until a person approves the plan, the agent can read
// the skills and the names of the columns. Every other tool is refused.
var planPolicy = harness.Policy{
	"load_skill": harness.Allow, "describe_table": harness.Allow, "submit_plan": harness.Allow,
	"ask_person": harness.Allow,
}

const planGoal = `
Do not investigate yet. First agree on a plan with this person.
Load the skill that fits and describe the tables you need. You cannot read any rows before the plan is approved.
Read the request first. It is clear when it names the subject (an account, a device, a price pair) or one kind of problem that fits one skill. Then do not ask.
If it names neither, or could mean more than one skill, do not guess: call ask_person, then stop. Ask only what changes the plan, never what the skills or the tables can tell you.
When it is clear, call submit_plan with 3 to 6 short steps, in plain words without SQL. Say what you will check, not what you expect to find.
Plan only what this person asks. The report always comes last, so it is not a step. Loading a skill and describing a table are not steps either.
After that, stop. The person will change the plan or approve it.`

const followGoal = `The person approved this plan. They may have changed it, so follow this version:
%s
You can query the data now. Do the steps in this order, and call finish_step after each one.
Skip a step only when it no longer makes sense, and say why. Do not add steps: if something is missing, say so in the report.
When every step is closed, submit one report. The plan is a task, not permission to do anything else.`

func planTool(done func(Plan)) harness.Tool {
	return harness.Tool{
		Name:        "submit_plan",
		Description: "Show your plan to the person. They can change it, and must approve it before you can query any data.",
		Schema: harness.Object(map[string]any{
			"steps": map[string]any{"type": "array", "items": harness.Text("one step, at most 15 plain words")},
		}),
		Run: func(_ context.Context, in json.RawMessage) (string, error) {
			var a struct{ Steps []string }
			if err := json.Unmarshal(in, &a); err != nil {
				return "", err
			}
			p, err := NewPlan(a.Steps)
			if err != nil {
				return "", err
			}
			done(p)
			return "The person can see the plan now. Stop here.", nil
		},
	}
}

func stepTool(p *Plan, changed func(Plan)) harness.Tool {
	return harness.Tool{
		Name:        "finish_step",
		Description: "Close one step of the approved plan, right after you did it or when you decide to skip it.",
		Schema: harness.Object(map[string]any{
			"step":   map[string]any{"type": "integer", "description": "the number of the step"},
			"status": map[string]any{"type": "string", "enum": []string{"done", "skipped"}},
			"why":    harness.Text("for a skipped step: the reason, in one sentence; otherwise empty"),
		}),
		Run: func(_ context.Context, in json.RawMessage) (string, error) {
			var a struct {
				Step        int
				Status, Why string
			}
			if err := json.Unmarshal(in, &a); err != nil {
				return "", err
			}
			next, err := p.close(a.Step, a.Status, a.Why)
			if err != nil {
				return "", err
			}
			*p = next
			changed(next)
			return "Noted.", nil
		},
	}
}

// Propose asks the agent for a plan. The first time, the agent may answer with
// questions instead. Later, say holds the person's words: their answers, or with
// an old plan, the change they want.
func (inv Investigator) Propose(ctx context.Context, c Case, old *Plan, say string) (*Plan, []Question, error) {
	// Planning needs no commands. A command could also read rows, and it runs
	// inside the container, where planPolicy cannot stop it.
	inv.Sandbox = false
	var plan *Plan
	var questions []Question
	submit := planTool(func(p Plan) { plan = &p })
	kit := []harness.Tool{submit}
	goal := "A person asked you to look into this:\n" + c.Ask + "\n" + c.window() + planGoal
	switch {
	case old != nil:
		goal = "The person wants a change before they approve. The plan is now:\n" + old.String() +
			"Their comment:\n" + say + "\nSubmit the whole new plan, then stop. You still cannot read any rows."
	case c.Talk.Ready():
		goal = "The person answered your questions:\n" + say +
			"\nWhere they let you decide, stay close to their request, and make your choice visible in the plan. " +
			"First load the skill that fits and describe the tables you need. Then call submit_plan as described before, and stop. You still cannot read any rows."
	default: // only now can the agent ask, so there is never a second round
		kit = append(kit, askTool(func(q []Question) { questions = q }))
		kit[0].Run = func(ctx context.Context, in json.RawMessage) (string, error) {
			if questions != nil {
				return "", errors.New("wait for the answers first")
			}
			return submit.Run(ctx, in)
		}
	}
	agent, err := inv.agent(func(Report) {}, kit...)
	if err != nil {
		return nil, nil, err
	}
	agent.Allow = planPolicy.Check(nil)
	agent.History = c.Talk.History
	for range 2 { // models sometimes stop too early, so remind them once
		if _, err := inv.run(ctx, agent, goal); err != nil {
			return nil, nil, err
		}
		if plan != nil || questions != nil {
			break
		}
		goal = "You stopped without a plan. Call submit_plan now."
	}
	if plan == nil && questions == nil {
		return nil, nil, errors.New("the agent stopped without a plan")
	}
	c.Talk.History = agent.History
	return plan, questions, nil
}

// Follow does the work of an approved plan. The usual permissions are back, and
// a report is refused while a step is still open.
func (inv Investigator) Follow(ctx context.Context, t *Talk, p Plan, changed func(Plan)) (*Report, error) {
	if !p.Approved || !t.Ready() {
		return nil, errors.New("a person must approve the plan first")
	}
	inv.outside = &outside{read: slices.Clone(t.Outside)}
	var report *Report
	agent, err := inv.agent(func(r Report) { report = &r }, stepTool(&p, changed))
	if err != nil {
		return nil, err
	}
	for i, tool := range agent.Tools {
		if tool.Name == "submit_report" {
			agent.Tools[i].Run = func(ctx context.Context, in json.RawMessage) (string, error) {
				if err := p.open(); err != nil {
					return "", err
				}
				return tool.Run(ctx, in)
			}
		}
	}
	agent.History = t.History
	if _, err := inv.run(ctx, agent, fmt.Sprintf(followGoal, p)); err != nil {
		return nil, err
	}
	if report == nil {
		return nil, errors.New("the agent stopped without a verified report")
	}
	t.History, t.Outside = agent.History, inv.outside.accounts()
	return report, nil
}
