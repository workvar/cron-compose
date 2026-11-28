package mcp

import (
	"strings"
	"testing"
)

func TestRedactNested(t *testing.T) {
	in := map[string]any{
		"name":         "web",
		"env":          map[string]any{"A": "1"},
		"apps":         []any{map[string]any{"deploy_token": "x", "port": 3000.0}},
		"value":        "kept",
		"empty_secret": "",
	}
	out := redact(in).(map[string]any)
	if out["env"] != redacted || out["name"] != "web" || out["value"] != "kept" {
		t.Fatalf("out=%+v", out)
	}
	app := out["apps"].([]any)[0].(map[string]any)
	if app["deploy_token"] != redacted || app["port"] != 3000.0 {
		t.Fatalf("app=%+v", app)
	}
	if out["empty_secret"] != "" {
		t.Fatal("empty values should stay empty so the model sees they are unset")
	}
}

func TestIsSensitiveKey(t *testing.T) {
	for _, k := range []string{"env", "Webhook_Secret", "api_key", "password_hash", "git_credential", "value_enc", "enrollment_token"} {
		if !isSensitiveKey(k) {
			t.Errorf("%s should be sensitive", k)
		}
	}
	for _, k := range []string{"name", "port", "status", "environment_name", "value"} {
		if isSensitiveKey(k) {
			t.Errorf("%s should not be sensitive", k)
		}
	}
}

func TestRender(t *testing.T) {
	if got := render(nil); got != "OK" {
		t.Fatalf("empty body=%q", got)
	}
	if got := render([]byte("plain text")); got != "plain text" {
		t.Fatalf("text=%q", got)
	}
	big := []byte(strings.Repeat("a", maxOutputBytes+10))
	if got := render(big); !strings.HasSuffix(got, "[output truncated]") || len(got) > maxOutputBytes+30 {
		t.Fatalf("truncation len=%d", len(got))
	}
}

func TestTailPost(t *testing.T) {
	body := []byte(`{"logs":"a\nb\nc"}`)
	if got := string(tailPost(args{"tail_lines": 1.0}, body)); got != "[showing last 1 of 3 lines]\nc" {
		t.Fatalf("json logs=%q", got)
	}
	if got := string(tailPost(args{}, []byte("x\ny"))); got != "x\ny" {
		t.Fatalf("short log=%q", got)
	}
}

func TestAPIErrorText(t *testing.T) {
	if got := apiErrorText(404, []byte(`{"error":{"code":"not_found","message":"job not found"}}`)); got != "HTTP 404 not_found: job not found" {
		t.Fatalf("got %q", got)
	}
	if got := apiErrorText(502, []byte("bad gateway")); got != "HTTP 502: bad gateway" {
		t.Fatalf("got %q", got)
	}
}
