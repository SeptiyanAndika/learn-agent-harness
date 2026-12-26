package investigation

import (
	"fmt"
)

// Scan is one thing the agent looks for. The skill with the same name says how.
type Scan struct {
	Scenario string `json:"scenario"`
	Title    string `json:"title"`
}

// To detect something new, add a line here and write its skill.
var Scans = []Scan{
	{"price-gap", "Wrong or frozen prices"},
	{"rapid-deposit", "Too many deposits in a short time"},
	{"rapid-payment", "Too many payments in a short time"},
	{"linked-accounts", "Accounts that may belong to one person"},
}

func FindScan(scenario string) (Scan, error) {
	for _, s := range Scans {
		if s.Scenario == scenario {
			return s, nil
		}
	}
	return Scan{}, fmt.Errorf("unknown scenario %q", scenario)
}
