package tools

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"risk-monitor/internal/harness"
)

// HTTPTool describes one GET request. The model fills in the values, but you
// fix the address, so it can never choose which server to call.
type HTTPTool struct {
	Name        string
	Description string
	URL         string           // {name} marks a value from the model
	Required    map[string]Param // go into the {name} parts of the URL
	Optional    map[string]Param // go into the query string
	Header      http.Header      // API keys go here; the model never sees them
}

type Param struct {
	Help    string
	Pattern *regexp.Regexp // a value that does not match is refused
}

var (
	code = regexp.MustCompile(`^[A-Z0-9]{2,10}$`)
	day  = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
)

// To add a tool, add an entry here.
var HTTPTools = []HTTPTool{{
	Name:        "crypto_price",
	Description: "Spot price of one coin. Leave out date for the current price.",
	URL:         "https://api.coinbase.com/v2/prices/{coin}-{currency}/spot",
	Required: map[string]Param{
		"coin":     {"coin symbol, such as BTC or ETH", code},
		"currency": {"currency for the price, such as USD", code},
	},
	Optional: map[string]Param{"date": {"YYYY-MM-DD in UTC", day}},
}, {
	Name:        "exchange_rate",
	Description: "Reference exchange rate between two normal currencies, not crypto. Not a live trading rate.",
	URL:         "https://api.frankfurter.dev/v2/rate/{from}/{to}",
	Required: map[string]Param{
		"from": {"currency code, such as USD", code},
		"to":   {"currency code, such as EUR", code},
	},
	Optional: map[string]Param{"date": {"YYYY-MM-DD", day}},
}}

var apiClient = &http.Client{
	Timeout: 10 * time.Second,
	// Following a redirect could send the request, and your key, to another server.
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

// Tool turns the description into a tool for the agent.
func (h HTTPTool) Tool() harness.Tool {
	props, required := map[string]any{}, []string{}
	for name, p := range h.Required {
		props[name] = harness.Text(p.Help)
		required = append(required, name)
	}
	for name, p := range h.Optional {
		props[name] = harness.Text(p.Help)
	}
	return harness.Tool{
		Name: h.Name, Description: h.Description,
		Schema: map[string]any{"type": "object", "properties": props, "required": required},
		Run: func(ctx context.Context, in json.RawMessage) (string, error) {
			var args map[string]string
			if err := json.Unmarshal(in, &args); err != nil {
				return "", err
			}
			return h.get(ctx, args)
		},
	}
}

func (h HTTPTool) get(ctx context.Context, args map[string]string) (string, error) {
	address, query := h.URL, url.Values{}
	for name, p := range h.Required {
		if !p.Pattern.MatchString(args[name]) {
			return "", fmt.Errorf("bad %s %q; expected %s", name, args[name], p.Help)
		}
		address = strings.ReplaceAll(address, "{"+name+"}", url.PathEscape(args[name]))
	}
	for name, p := range h.Optional {
		if args[name] == "" {
			continue
		}
		if !p.Pattern.MatchString(args[name]) {
			return "", fmt.Errorf("bad %s %q; expected %s", name, args[name], p.Help)
		}
		query.Set(name, args[name])
	}
	if len(query) > 0 {
		address += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, "GET", address, nil)
	if err != nil {
		return "", err
	}
	if h.Header != nil {
		req.Header = h.Header.Clone()
	}
	resp, err := apiClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("%s is not reachable right now", h.Name)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 20_001))
	if err != nil {
		return "", err
	}
	if len(body) > 20_000 {
		return "", errors.New("the reply is too large")
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("%s returned %d: %.300s", h.Name, resp.StatusCode, body)
	}
	return string(body), nil
}
