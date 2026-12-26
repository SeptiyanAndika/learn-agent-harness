package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"risk-monitor/internal/harness"
)

// Skill is one playbook: skills/<name>/SKILL.md.
type Skill struct {
	Name        string `json:"name"`
	Description string `json:"description"` // line 1 of the file
	Text        string `json:"text"`        // the whole file
}

// Skills reads every playbook in the folder.
func Skills(dir string) ([]Skill, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*", "SKILL.md"))
	if err != nil {
		return nil, err
	}
	var all []Skill
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		first, _, _ := strings.Cut(string(raw), "\n")
		all = append(all, Skill{filepath.Base(filepath.Dir(f)), strings.TrimPrefix(first, "description: "), string(raw)})
	}
	if len(all) == 0 {
		return nil, fmt.Errorf("no skills found in %s", dir)
	}
	return all, nil
}

// SkillTool lets the model load a skill. It always sees each name and
// description, and loads the full text only when it needs it.
func SkillTool(dir string) (harness.Tool, error) {
	all, err := Skills(dir)
	if err != nil {
		return harness.Tool{}, err
	}
	bodies := map[string]string{}
	menu := "Load a fraud playbook by name. Available:"
	for _, s := range all {
		bodies[s.Name] = s.Text
		menu += "\n- " + s.Name + ": " + s.Description
	}
	return harness.Tool{
		Name: "load_skill", Description: menu, Keep: true,
		Schema: harness.Object(map[string]any{"name": harness.Text("skill name")}),
		Run: func(_ context.Context, in json.RawMessage) (string, error) {
			var a struct{ Name string }
			if err := json.Unmarshal(in, &a); err != nil {
				return "", err
			}
			body, ok := bodies[a.Name]
			if !ok {
				return "", fmt.Errorf("no skill named %q", a.Name)
			}
			return body, nil
		},
	}, nil
}
