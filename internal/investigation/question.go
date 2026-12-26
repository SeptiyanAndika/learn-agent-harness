package investigation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"risk-monitor/internal/harness"
)

// Question is something the agent must know before it can plan. The options are
// suggestions: a person can always type something else, or leave it open.
type Question struct {
	Text    string   `json:"text"`
	Options []string `json:"options"`
}

func checkQuestions(qs []Question) error {
	if len(qs) < 1 || len(qs) > 3 {
		return errors.New("ask 1 to 3 questions")
	}
	for _, q := range qs {
		if n := len([]rune(strings.TrimSpace(q.Text))); n == 0 || n > 200 {
			return errors.New("a question needs 1 to 200 letters")
		}
		if len(q.Options) < 2 || len(q.Options) > 4 {
			return errors.New("give 2 to 4 options for each question")
		}
		for _, o := range q.Options {
			if n := len([]rune(strings.TrimSpace(o))); n == 0 || n > 100 {
				return errors.New("an option needs 1 to 100 letters")
			}
		}
	}
	return nil
}

// Answers puts the questions and the answers in one text. An empty answer means
// that the agent decides.
func Answers(qs []Question, answers []string) (string, error) {
	if len(answers) != len(qs) {
		return "", fmt.Errorf("send %d answers", len(qs))
	}
	var b strings.Builder
	for i, q := range qs {
		a := strings.TrimSpace(answers[i])
		if len([]rune(a)) > 300 {
			return "", errors.New("an answer can have at most 300 letters")
		}
		if a == "" {
			a = "You decide."
		}
		fmt.Fprintf(&b, "%s\n→ %s\n", q.Text, a)
	}
	return strings.TrimSpace(b.String()), nil
}

func askTool(done func([]Question)) harness.Tool {
	question := harness.Object(map[string]any{
		"text":    harness.Text("one short question in plain words"),
		"options": map[string]any{"type": "array", "items": harness.Text("a possible answer, a few words")},
	})
	return harness.Tool{
		Name: "ask_person",
		Description: "Ask the person 1 to 3 questions before you plan, each with 2 to 4 options. You can do this once. " +
			"Use it when the request names no subject and no single kind of problem. " +
			"Each option must be a complete answer. The page adds a box to type something else, such as an account, so never offer 'I will name it'.",
		Schema: harness.Object(map[string]any{"questions": map[string]any{"type": "array", "items": question}}),
		Run: func(_ context.Context, in json.RawMessage) (string, error) {
			var a struct{ Questions []Question }
			if err := json.Unmarshal(in, &a); err != nil {
				return "", err
			}
			if err := checkQuestions(a.Questions); err != nil {
				return "", err
			}
			done(a.Questions)
			return "The person can see your questions now. Stop here and wait for the answers.", nil
		},
	}
}
