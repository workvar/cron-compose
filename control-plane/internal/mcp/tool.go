package mcp

import (
	"fmt"
	"net/url"
	"strings"
)

// apiCall is the REST request a tool invocation turns into.
type apiCall struct {
	Method string
	Path   string // relative to /api/v1, already escaped
	Query  url.Values
	Body   any
}

// Tool is one MCP tool backed by a REST endpoint.
type Tool struct {
	Name        string
	Title       string
	Description string
	ReadOnly    bool
	Destructive bool
	Schema      map[string]any
	// Build maps validated arguments to the REST call.
	Build func(a args) (apiCall, error)
	// Post optionally reshapes a successful response body before redaction.
	Post func(a args, body []byte) []byte
}

// descriptor is the shape tools/list returns for a Tool.
func (t Tool) descriptor() map[string]any {
	return map[string]any{
		"name":        t.Name,
		"title":       t.Title,
		"description": t.Description,
		"inputSchema": t.Schema,
		"annotations": map[string]any{
			"title":           t.Title,
			"readOnlyHint":    t.ReadOnly,
			"destructiveHint": t.Destructive,
			"openWorldHint":   false,
		},
	}
}

// args wraps tool arguments with typed, validating accessors.
type args map[string]any

// str returns a string argument. Required arguments must be non-empty.
func (a args) str(key string, required bool) (string, error) {
	v, ok := a[key]
	if !ok || v == nil {
		if required {
			return "", fmt.Errorf("missing required argument %q", key)
		}
		return "", nil
	}
	s, ok := v.(string)
	if !ok {
		return "", fmt.Errorf("argument %q must be a string", key)
	}
	s = strings.TrimSpace(s)
	if required && s == "" {
		return "", fmt.Errorf("argument %q must not be empty", key)
	}
	return s, nil
}

// pathID returns a required id argument escaped for use as a path segment.
func (a args) pathID(key string) (string, error) {
	s, err := a.str(key, true)
	if err != nil {
		return "", err
	}
	return url.PathEscape(s), nil
}

// integer returns a numeric argument clamped to [lo, hi], or def when absent.
func (a args) integer(key string, def, lo, hi int) (int, error) {
	v, ok := a[key]
	if !ok || v == nil {
		return def, nil
	}
	f, ok := v.(float64)
	if !ok {
		return 0, fmt.Errorf("argument %q must be a number", key)
	}
	n := int(f)
	if n < lo {
		n = lo
	}
	if n > hi {
		n = hi
	}
	return n, nil
}

// boolean returns a required boolean argument.
func (a args) boolean(key string) (bool, error) {
	v, ok := a[key].(bool)
	if !ok {
		return false, fmt.Errorf("argument %q must be true or false", key)
	}
	return v, nil
}

// strList returns an optional list of strings.
func (a args) strList(key string) ([]string, error) {
	v, ok := a[key]
	if !ok || v == nil {
		return nil, nil
	}
	raw, ok := v.([]any)
	if !ok {
		return nil, fmt.Errorf("argument %q must be an array of strings", key)
	}
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		s, ok := item.(string)
		if !ok {
			return nil, fmt.Errorf("argument %q must be an array of strings", key)
		}
		out = append(out, s)
	}
	return out, nil
}
