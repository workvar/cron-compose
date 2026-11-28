package mcp

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/url"
	"runtime/debug"
	"strings"

	"github.com/gofiber/fiber/v3"

	"github.com/croncompose/croncompose/control-plane/internal/auth"
)

const instructions = "CronCompose deploys apps and runs scheduled shell jobs across a fleet of servers. " +
	"Start with list_servers, list_jobs or list_deploys to find ids, then drill in. " +
	"Write tools (run_job, set_job_enabled, trigger_deploy, cancel_deploy_run, connector_action) " +
	"change real machines: confirm with the user before calling them. Secret values are always redacted."

type handler struct {
	log     *slog.Logger
	calls   loopback
	version string
}

// Register mounts POST /mcp on an authenticated router. app is the root Fiber app
// used for loopback REST calls.
func Register(r fiber.Router, app *fiber.App, log *slog.Logger) {
	h := &handler{log: log, calls: loopback{app: app}, version: buildVersion()}
	r.Post("/mcp", requireToken, checkOrigin, h.post)
	r.Get("/mcp", methodNotAllowed)
	r.Delete("/mcp", methodNotAllowed)
}

// requireToken limits MCP to personal access tokens. Browser sessions are refused
// so a page in the user's browser can never drive the fleet through this route.
func requireToken(c fiber.Ctx) error {
	if auth.ViaToken(c) {
		return c.Next()
	}
	c.Set("WWW-Authenticate", `Bearer realm="croncompose"`)
	return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
		"error": fiber.Map{"code": "token_required", "message": "MCP requires Authorization: Bearer ccpat_…"},
	})
}

// checkOrigin guards against DNS rebinding, as the Streamable HTTP spec requires:
// a request that carries an Origin must come from this same host.
func checkOrigin(c fiber.Ctx) error {
	origin := c.Get("Origin")
	if origin == "" {
		return c.Next()
	}
	u, err := url.Parse(origin)
	if err != nil || !strings.EqualFold(u.Host, c.Hostname()) {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": fiber.Map{"code": "bad_origin", "message": "cross-origin MCP requests are not allowed"},
		})
	}
	return c.Next()
}

// buildVersion reports the module version stamped by the Go toolchain, or "dev".
func buildVersion() string {
	if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
		return bi.Main.Version
	}
	return "dev"
}

func methodNotAllowed(c fiber.Ctx) error {
	c.Set("Allow", "POST")
	return c.SendStatus(fiber.StatusMethodNotAllowed)
}

// post handles one JSON-RPC message or a batch.
func (h *handler) post(c fiber.Ctx) error {
	body := bytes.TrimSpace(c.Body())
	if len(body) > 0 && body[0] == '[' {
		return h.batch(c, body)
	}
	var req rpcRequest
	if err := json.Unmarshal(body, &req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(failure(nil, codeParseError, "invalid JSON"))
	}
	resp, ok := h.dispatch(c, req)
	if !ok {
		return c.SendStatus(fiber.StatusAccepted)
	}
	return c.JSON(resp)
}

func (h *handler) batch(c fiber.Ctx, body []byte) error {
	var reqs []rpcRequest
	if err := json.Unmarshal(body, &reqs); err != nil || len(reqs) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(failure(nil, codeInvalidRequest, "invalid batch"))
	}
	out := []rpcResponse{}
	for _, req := range reqs {
		if resp, ok := h.dispatch(c, req); ok {
			out = append(out, resp)
		}
	}
	if len(out) == 0 {
		return c.SendStatus(fiber.StatusAccepted)
	}
	return c.JSON(out)
}

// dispatch returns ok=false for notifications, which never get a response.
func (h *handler) dispatch(c fiber.Ctx, req rpcRequest) (rpcResponse, bool) {
	if req.isNotification() {
		return rpcResponse{}, false
	}
	if req.JSONRPC != "2.0" || req.Method == "" {
		return failure(req.ID, codeInvalidRequest, "expected a JSON-RPC 2.0 request"), true
	}
	switch req.Method {
	case "initialize":
		return success(req.ID, h.initialize(req.Params)), true
	case "ping":
		return success(req.ID, map[string]any{}), true
	case "tools/list":
		return success(req.ID, map[string]any{"tools": toolList()}), true
	case "tools/call":
		return h.toolsCall(c, req), true
	case "resources/list":
		return success(req.ID, map[string]any{"resources": []any{}}), true
	case "prompts/list":
		return success(req.ID, map[string]any{"prompts": []any{}}), true
	default:
		return failure(req.ID, codeMethodNotFound, "method not found: "+req.Method), true
	}
}

func (h *handler) initialize(raw json.RawMessage) map[string]any {
	var p initializeParams
	_ = json.Unmarshal(raw, &p)
	version := latestProtocol
	if supportedProtocols[p.ProtocolVersion] {
		version = p.ProtocolVersion
	}
	return map[string]any{
		"protocolVersion": version,
		"capabilities":    map[string]any{"tools": map[string]any{"listChanged": false}},
		"serverInfo":      map[string]any{"name": "croncompose", "title": "CronCompose", "version": h.version},
		"instructions":    instructions,
	}
}

func (h *handler) toolsCall(c fiber.Ctx, req rpcRequest) rpcResponse {
	var p callParams
	if err := json.Unmarshal(req.Params, &p); err != nil {
		return failure(req.ID, codeInvalidParams, "invalid tools/call params")
	}
	tool, ok := catalog[p.Name]
	if !ok {
		return failure(req.ID, codeInvalidParams, "unknown tool: "+p.Name)
	}
	a := args(p.Arguments)
	if a == nil {
		a = args{}
	}
	call, err := tool.Build(a)
	if err != nil {
		return success(req.ID, textResult(err.Error(), true))
	}
	return success(req.ID, h.execute(c, tool, a, call))
}

// execute performs the REST call and shapes the result for the model.
func (h *handler) execute(c fiber.Ctx, tool Tool, a args, call apiCall) callResult {
	status, body, err := h.calls.do(c.Context(), c.Get("Authorization"), call)
	if err != nil {
		h.log.Warn("mcp tool call failed", "tool", tool.Name, "err", err)
		return textResult("request failed: "+err.Error(), true)
	}
	if status >= 400 {
		return textResult(apiErrorText(status, body), true)
	}
	if tool.Post != nil {
		body = tool.Post(a, body)
	}
	return textResult(render(body), false)
}
