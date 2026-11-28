package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"

	"github.com/croncompose/croncompose/control-plane/internal/auth"
)

type fakeTokens struct{}

func (fakeTokens) ResolveToken(_ context.Context, raw string) (auth.TokenIdentity, error) {
	switch raw {
	case "ccpat_viewer":
		return auth.TokenIdentity{UserID: "u1", Role: "viewer", TokenID: "t1"}, nil
	case "ccpat_operator":
		return auth.TokenIdentity{UserID: "u1", Role: "operator", TokenID: "t2"}, nil
	}
	return auth.TokenIdentity{}, errors.New("invalid")
}

// testApp mounts the MCP handler next to a few fake REST routes it loops back into.
// It also records what those routes received so tests can assert on paths and bodies.
type testApp struct {
	app      *fiber.App
	lastPath string
	lastBody string
}

func newTestApp() *testApp {
	ta := &testApp{app: fiber.New()}
	record := func(c fiber.Ctx) {
		ta.lastPath = string(c.Request().URI().RequestURI())
		ta.lastBody = string(c.Body())
	}
	authed := ta.app.Group("/api/v1", auth.RequireAuthOrToken([]byte("0123456789abcdef0123"), nil, nil, fakeTokens{}))
	authed.Get("/servers", func(c fiber.Ctx) error {
		record(c)
		return c.JSON(fiber.Map{"items": []fiber.Map{{"id": "s1", "enrollment_token": "SECRET-1"}}})
	})
	authed.Get("/deploys/:id", func(c fiber.Ctx) error {
		record(c)
		return c.JSON(fiber.Map{"id": c.Params("id"), "env": fiber.Map{"DB_URL": "SECRET-2"}, "webhook_secret": "SECRET-3"})
	})
	authed.Get("/jobs", func(c fiber.Ctx) error { record(c); return c.JSON(fiber.Map{"items": []any{}}) })
	authed.Get("/runs/:id/logs", func(c fiber.Ctx) error {
		record(c)
		return c.SendString("l1\nl2\nl3\nl4\nl5\n")
	})
	authed.Post("/jobs/:id/run", auth.RequireRole("operator"), func(c fiber.Ctx) error {
		record(c)
		return c.JSON(fiber.Map{"run_id": "r1"})
	})
	authed.Post("/deploys/:id/runs", func(c fiber.Ctx) error { record(c); return c.JSON(fiber.Map{"id": "dr1"}) })
	// Simulates a signed-in browser session on a separate group.
	session := ta.app.Group("/session", func(c fiber.Ctx) error {
		auth.AttachIdentity(c, "u1", "admin")
		return c.Next()
	})
	Register(authed, ta.app, slog.New(slog.NewTextHandler(io.Discard, nil)))
	Register(session, ta.app, slog.New(slog.NewTextHandler(io.Discard, nil)))
	return ta
}

type rawResp struct {
	status int
	body   string
	header http.Header
}

func (ta *testApp) send(t *testing.T, method, path, token, body string, headers ...string) rawResp {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	resp, err := ta.app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	return rawResp{status: resp.StatusCode, body: string(b), header: resp.Header}
}

func (ta *testApp) rpc(t *testing.T, token, body string) rpcResponse {
	t.Helper()
	r := ta.send(t, http.MethodPost, "/api/v1/mcp", token, body)
	if r.status != 200 {
		t.Fatalf("status=%d body=%s", r.status, r.body)
	}
	var out rpcResponse
	if err := json.Unmarshal([]byte(r.body), &out); err != nil {
		t.Fatalf("decode %s: %v", r.body, err)
	}
	return out
}

func (ta *testApp) call(t *testing.T, token, tool string, args map[string]any) callResult {
	t.Helper()
	params, _ := json.Marshal(map[string]any{"name": tool, "arguments": args})
	resp := ta.rpc(t, token, `{"jsonrpc":"2.0","id":7,"method":"tools/call","params":`+string(params)+`}`)
	if resp.Error != nil {
		t.Fatalf("rpc error: %+v", resp.Error)
	}
	b, _ := json.Marshal(resp.Result)
	var out callResult
	_ = json.Unmarshal(b, &out)
	if len(out.Content) != 1 {
		t.Fatalf("content=%+v", out.Content)
	}
	return out
}

func TestRequiresToken(t *testing.T) {
	ta := newTestApp()
	if r := ta.send(t, http.MethodPost, "/api/v1/mcp", "", `{}`); r.status != 401 {
		t.Fatalf("no token: %d", r.status)
	}
	if r := ta.send(t, http.MethodPost, "/api/v1/mcp", "ccpat_bad", `{}`); r.status != 401 {
		t.Fatalf("bad token: %d", r.status)
	}
	r := ta.send(t, http.MethodPost, "/session/mcp", "", `{"jsonrpc":"2.0","id":1,"method":"ping"}`)
	if r.status != 401 || !strings.Contains(r.body, "token_required") || r.header.Get("WWW-Authenticate") == "" {
		t.Fatalf("session caller: %d %s", r.status, r.body)
	}
}

func TestOriginCheck(t *testing.T) {
	ta := newTestApp()
	ping := `{"jsonrpc":"2.0","id":1,"method":"ping"}`
	if r := ta.send(t, http.MethodPost, "/api/v1/mcp", "ccpat_viewer", ping, "Origin", "https://evil.example"); r.status != 403 {
		t.Fatalf("foreign origin: %d", r.status)
	}
	if r := ta.send(t, http.MethodPost, "/api/v1/mcp", "ccpat_viewer", ping, "Origin", "http://example.com"); r.status != 200 {
		t.Fatalf("same origin: %d %s", r.status, r.body)
	}
}

func TestGetAndDeleteAreNotAllowed(t *testing.T) {
	ta := newTestApp()
	for _, m := range []string{http.MethodGet, http.MethodDelete} {
		r := ta.send(t, m, "/api/v1/mcp", "ccpat_viewer", "")
		if r.status != 405 || r.header.Get("Allow") != "POST" {
			t.Fatalf("%s: %d allow=%q", m, r.status, r.header.Get("Allow"))
		}
	}
}

func TestInitializeNegotiatesVersion(t *testing.T) {
	ta := newTestApp()
	for requested, want := range map[string]string{
		"2025-03-26": "2025-03-26",
		"2024-11-05": "2024-11-05",
		"1999-01-01": latestProtocol,
	} {
		resp := ta.rpc(t, "ccpat_viewer", `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"`+requested+`"}}`)
		res := resp.Result.(map[string]any)
		if res["protocolVersion"] != want {
			t.Fatalf("requested %s got %v", requested, res["protocolVersion"])
		}
		if _, ok := res["capabilities"].(map[string]any)["tools"]; !ok {
			t.Fatal("tools capability missing")
		}
	}
}

func TestNotificationsGet202(t *testing.T) {
	ta := newTestApp()
	r := ta.send(t, http.MethodPost, "/api/v1/mcp", "ccpat_viewer", `{"jsonrpc":"2.0","method":"notifications/initialized"}`)
	if r.status != 202 {
		t.Fatalf("status=%d", r.status)
	}
}

func TestBatch(t *testing.T) {
	ta := newTestApp()
	r := ta.send(t, http.MethodPost, "/api/v1/mcp", "ccpat_viewer",
		`[{"jsonrpc":"2.0","id":1,"method":"ping"},{"jsonrpc":"2.0","method":"notifications/initialized"},{"jsonrpc":"2.0","id":2,"method":"nope"}]`)
	var out []rpcResponse
	if err := json.Unmarshal([]byte(r.body), &out); err != nil || len(out) != 2 {
		t.Fatalf("body=%s err=%v", r.body, err)
	}
	if out[0].Error != nil || out[1].Error == nil || out[1].Error.Code != codeMethodNotFound {
		t.Fatalf("out=%+v", out)
	}
}

func TestProtocolErrors(t *testing.T) {
	ta := newTestApp()
	r := ta.send(t, http.MethodPost, "/api/v1/mcp", "ccpat_viewer", `{not json`)
	if r.status != 400 || !strings.Contains(r.body, "-32700") {
		t.Fatalf("parse error: %d %s", r.status, r.body)
	}
	resp := ta.rpc(t, "ccpat_viewer", `{"jsonrpc":"1.0","id":1,"method":"ping"}`)
	if resp.Error == nil || resp.Error.Code != codeInvalidRequest {
		t.Fatalf("bad version: %+v", resp.Error)
	}
	resp = ta.rpc(t, "ccpat_viewer", `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"no_such_tool"}}`)
	if resp.Error == nil || resp.Error.Code != codeInvalidParams {
		t.Fatalf("unknown tool: %+v", resp.Error)
	}
}

func TestToolsListIsComplete(t *testing.T) {
	ta := newTestApp()
	resp := ta.rpc(t, "ccpat_viewer", `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	tools := resp.Result.(map[string]any)["tools"].([]any)
	if len(tools) != len(catalog) {
		t.Fatalf("listed %d of %d tools", len(tools), len(catalog))
	}
}

func TestToolCallRedactsSecrets(t *testing.T) {
	ta := newTestApp()
	for _, tc := range []struct {
		tool string
		args map[string]any
	}{
		{"list_servers", nil},
		{"get_deploy", map[string]any{"deploy_id": "d1"}},
	} {
		res := ta.call(t, "ccpat_viewer", tc.tool, tc.args)
		if res.IsError || strings.Contains(res.Content[0].Text, "SECRET") || !strings.Contains(res.Content[0].Text, redacted) {
			t.Fatalf("%s: %+v", tc.tool, res)
		}
	}
}

func TestToolCallEnforcesRole(t *testing.T) {
	ta := newTestApp()
	res := ta.call(t, "ccpat_viewer", "run_job", map[string]any{"job_id": "j1"})
	if !res.IsError || !strings.Contains(res.Content[0].Text, "403") {
		t.Fatalf("viewer run_job: %+v", res)
	}
	res = ta.call(t, "ccpat_operator", "run_job", map[string]any{"job_id": "j1"})
	if res.IsError || ta.lastPath != "/api/v1/jobs/j1/run" {
		t.Fatalf("operator run_job: %+v path=%s", res, ta.lastPath)
	}
}

func TestToolCallBuildsRequests(t *testing.T) {
	ta := newTestApp()
	ta.call(t, "ccpat_viewer", "list_jobs", map[string]any{"server_id": "s 1"})
	if ta.lastPath != "/api/v1/jobs?server=s+1" {
		t.Fatalf("list_jobs path=%s", ta.lastPath)
	}
	ta.call(t, "ccpat_operator", "trigger_deploy", map[string]any{"deploy_id": "d1", "branch": "main", "apps": []any{"web"}})
	if ta.lastPath != "/api/v1/deploys/d1/runs" ||
		!strings.Contains(ta.lastBody, `"branch":"main"`) || !strings.Contains(ta.lastBody, `"trigger":"mcp"`) {
		t.Fatalf("trigger_deploy path=%s body=%s", ta.lastPath, ta.lastBody)
	}
	res := ta.call(t, "ccpat_viewer", "get_run_logs", map[string]any{"run_id": "r1", "tail_lines": 2})
	if res.Content[0].Text != "[showing last 2 of 5 lines]\nl4\nl5" {
		t.Fatalf("logs=%q", res.Content[0].Text)
	}
}

func TestToolCallValidatesArguments(t *testing.T) {
	ta := newTestApp()
	res := ta.call(t, "ccpat_viewer", "get_deploy", map[string]any{})
	if !res.IsError || !strings.Contains(res.Content[0].Text, "deploy_id") {
		t.Fatalf("missing arg: %+v", res)
	}
	res = ta.call(t, "ccpat_viewer", "get_deploy", map[string]any{"deploy_id": 42})
	if !res.IsError || !strings.Contains(res.Content[0].Text, "must be a string") {
		t.Fatalf("wrong type: %+v", res)
	}
}
