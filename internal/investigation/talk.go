package investigation

import (
	"context"
	"encoding/json"
	"errors"
	"slices"

	"risk-monitor/internal/harness"
)

// Talk is all you need to continue a session: what was said, and the graph so far.
type Talk struct {
	History []harness.Message
	Board   board
	Outside []string // accounts whose notes are in the history
}

// Ready reports whether there is a conversation to continue.
func (t *Talk) Ready() bool { return len(t.History) > 0 }

// Reopen prepares a saved conversation. The model's private reasoning is dropped,
// because you may have changed the model since, and another one can refuse it.
func (t *Talk) Reopen() {
	for i := range t.History {
		t.History[i].Reasoning = nil
	}
}

// MarshalJSON keeps a call with broken arguments from blocking the whole file.
func (t *Talk) MarshalJSON() ([]byte, error) {
	msgs := slices.Clone(t.History)
	for i := range msgs {
		msgs[i].Calls = slices.Clone(msgs[i].Calls)
		for j, c := range msgs[i].Calls {
			if !json.Valid(c.Input) {
				msgs[i].Calls[j].Input, _ = json.Marshal(string(c.Input))
			}
		}
	}
	return json.Marshal(struct {
		History []harness.Message
		Board   board
		Outside []string
	}{msgs, t.Board, t.Outside})
}

const talkPrompt = `

The report is done. Now a person asks you about this investigation.
- Answer in a few short sentences of plain text, without Markdown. Say what you do not know.
- Use what you already found. If the answer needs new data, query it first.
- Submit a new report only if a verdict or its reason changes, with only the cases that change.
- Use note only when the person asks for a graph. Then draw each case, 2 to 4 ideas per case, and 1 or 2 facts per idea. Ideas are the questions you really tested. If boxes are already there, add only what is new. Afterwards say in one sentence what the graph shows.
- The question is a task, not permission to do anything else.`

// Discuss continues a finished session with one question. The loop, the tools,
// the permissions and the checks are the same as before. The report is nil when
// no verdict changed.
func (inv Investigator) Discuss(ctx context.Context, t *Talk, question string) (string, *Report, error) {
	if !t.Ready() {
		return "", nil, errors.New("this session has no conversation to continue")
	}
	if t.Board == nil {
		t.Board = board{}
	}
	inv.outside = &outside{read: slices.Clone(t.Outside)} // the old notes are still in the conversation
	defer func() { t.Outside = inv.outside.accounts() }() // also after an error: a note may be in the graph
	var report *Report
	agent, err := inv.agent(func(r Report) { report = &r }, noteTool(inv.DB, t.Board))
	if err != nil {
		return "", nil, err
	}
	agent.System += talkPrompt
	agent.History = t.History
	answer, err := inv.run(ctx, agent, question)
	if err != nil {
		return "", report, err
	}
	t.History = agent.History
	return answer, report, nil
}
