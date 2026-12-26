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

// SkillTool reads skills/<name>/SKILL.md. The model always sees each name and
// description, and loads the full text only when it needs it.
func SkillTool(dir string) (harness.Tool, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*", "SKILL.md"))
	if err != nil {
		return harness.Tool{}, err
	}
	bodies := map[string]string{}
	menu := "Load a fraud playbook by name. Available:"
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			return harness.Tool{}, err
		}
		name := filepath.Base(filepath.Dir(f))
		first, _, _ := strings.Cut(string(raw), "\n") // line 1 is the description
		bodies[name] = string(raw)
		menu += "\n- " + name + ": " + strings.TrimPrefix(first, "description: ")
	}
	if len(bodies) == 0 {
		return harness.Tool{}, fmt.Errorf("no skills found in %s", dir)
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
