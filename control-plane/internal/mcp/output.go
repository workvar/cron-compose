package mcp

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

const (
	// maxTailLines caps log tails so one call can't flood the model's context.
	maxTailLines = 2000
	// defaultTailLines is used when a log tool is called without tail_lines.
	defaultTailLines = 200
	// maxOutputBytes caps any single tool result.
	maxOutputBytes = 100_000
	redacted       = "[redacted]"
)

var errInvalidAction = errors.New("action must be one of: " + strings.Join(connectorActions, ", "))

func contains(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}

// tailPost keeps the last tail_lines lines of a text (or JSON-wrapped) log body.
func tailPost(a args, body []byte) []byte {
	n, _ := a.integer("tail_lines", defaultTailLines, 1, maxTailLines)
	text := string(body)
	var wrapped map[string]any
	if json.Unmarshal(body, &wrapped) == nil {
		for _, k := range []string{"logs", "log", "output", "content"} {
			if s, ok := wrapped[k].(string); ok {
				text = s
				break
			}
		}
	}
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	if len(lines) <= n {
		return []byte(text)
	}
	head := fmt.Sprintf("[showing last %d of %d lines]\n", n, len(lines))
	return []byte(head + strings.Join(lines[len(lines)-n:], "\n"))
}

// isSensitiveKey matches JSON keys whose values must never reach a model.
func isSensitiveKey(k string) bool {
	k = strings.ToLower(k)
	if k == "env" || k == "value_enc" {
		return true
	}
	for _, frag := range []string{"secret", "token", "password", "private_key", "api_key", "credential"} {
		if strings.Contains(k, frag) {
			return true
		}
	}
	return false
}

// redact walks decoded JSON replacing sensitive values.
func redact(v any) any {
	switch t := v.(type) {
	case map[string]any:
		for k, val := range t {
			if isSensitiveKey(k) && val != nil && val != "" {
				t[k] = redacted
				continue
			}
			t[k] = redact(val)
		}
		return t
	case []any:
		for i := range t {
			t[i] = redact(t[i])
		}
		return t
	default:
		return v
	}
}

// render turns a REST body into tool text: redacted, indented JSON when possible,
// otherwise the raw text, capped at maxOutputBytes.
func render(body []byte) string {
	out := string(body)
	var decoded any
	if len(bytes.TrimSpace(body)) > 0 && json.Unmarshal(body, &decoded) == nil {
		if pretty, err := json.MarshalIndent(redact(decoded), "", "  "); err == nil {
			out = string(pretty)
		}
	}
	if strings.TrimSpace(out) == "" {
		out = "OK"
	}
	if len(out) > maxOutputBytes {
		out = out[:maxOutputBytes] + "\n[output truncated]"
	}
	return out
}

// apiErrorText extracts {error:{message}} from a failed REST response.
func apiErrorText(status int, body []byte) string {
	var e struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if json.Unmarshal(body, &e) == nil && e.Error.Message != "" {
		return fmt.Sprintf("HTTP %d %s: %s", status, e.Error.Code, e.Error.Message)
	}
	return fmt.Sprintf("HTTP %d: %s", status, strings.TrimSpace(string(body)))
}
