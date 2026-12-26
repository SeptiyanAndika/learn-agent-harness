package investigation

import (
	"slices"

	"risk-monitor/internal/harness"
	"risk-monitor/internal/sandbox"
	"risk-monitor/internal/tools"
)

// Setup is how the agent is built, for a page to show. It has no keys.
type Setup struct {
	Model      string        `json:"model"`
	Server     string        `json:"server"`
	Reviewer   string        `json:"reviewer"` // its model; empty when there is no reviewer
	Prompt     string        `json:"prompt"`
	ChatPrompt string        `json:"chatPrompt"` // added when a person continues a session
	MaxTurns   int           `json:"maxTurns"`
	Sandbox    bool          `json:"sandbox"`
	CanApprove bool          `json:"canApprove"` // is somebody there to answer an "ask" tool?
	Tools      []ToolInfo    `json:"tools"`
	Skills     []tools.Skill `json:"skills"`
}

type ToolInfo struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Permission  string `json:"permission"` // allow, ask or deny
	ChatOnly    bool   `json:"chatOnly"`   // only when a person continues a session
	PlanOnly    bool   `json:"planOnly"`   // only in plan mode
	EventOnly   bool   `json:"eventOnly"`  // only when an event woke the agent
	CheckOnly   bool   `json:"checkOnly"`  // not in a chat, a plan or after an event
	Planning    bool   `json:"planning"`   // also before a person approves the plan
}

// Setup builds the real agent and describes it. A list written by hand would be
// wrong the first time somebody adds a tool.
func (inv Investigator) Setup() (Setup, error) {
	check, err := inv.agent(func(Report) {})
	if err != nil {
		return Setup{}, err
	}
	chat, err := inv.agent(func(Report) {}, noteTool(inv.DB, board{}))
	if err != nil {
		return Setup{}, err
	}
	skills, err := tools.Skills(inv.Skills)
	if err != nil {
		return Setup{}, err
	}
	s := Setup{
		Prompt: chat.System, ChatPrompt: talkPrompt, MaxTurns: chat.MaxTurns,
		Sandbox: inv.Sandbox, CanApprove: inv.Approve != nil, Skills: skills,
	}
	// Optional, so a Model still needs only one method.
	if m, ok := inv.Model.(interface{ Info() (model, server string) }); ok {
		s.Model, s.Server = m.Info()
	}
	if inv.Reviewer != nil {
		s.Reviewer = "unknown"
		if m, ok := inv.Reviewer.(interface{ Info() (model, server string) }); ok {
			s.Reviewer, _ = m.Info()
		}
	}
	for _, t := range chat.Tools {
		s.Tools = append(s.Tools, ToolInfo{
			Name: t.Name, Description: t.Description, Permission: permission(t.Name),
			ChatOnly: !slices.ContainsFunc(check.Tools, func(c harness.Tool) bool { return c.Name == t.Name }),
			Planning: planPolicy[t.Name] == harness.Allow,
		})
	}
	for _, t := range []harness.Tool{askTool(nil), planTool(nil), stepTool(nil, nil)} {
		s.Tools = append(s.Tools, ToolInfo{
			Name: t.Name, Description: t.Description, Permission: "allow",
			PlanOnly: true, Planning: planPolicy[t.Name] == harness.Allow,
		})
	}
	later := laterTool(nil)
	s.Tools = append(s.Tools, ToolInfo{Name: later.Name, Description: later.Description, Permission: permission(later.Name), EventOnly: true})
	help := inv.helperTool("")
	s.Tools = append(s.Tools, ToolInfo{Name: help.Name, Description: help.Description, Permission: permission(help.Name), CheckOnly: true})
	return s, nil
}

func permission(tool string) string {
	switch {
	case policy[tool] == harness.Allow, tool == sandbox.CLITool.Name: // it runs inside the container
		return "allow"
	case policy[tool] == harness.Ask:
		return "ask"
	}
	return "deny"
}
