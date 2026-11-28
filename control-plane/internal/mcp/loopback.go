package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v3"
)

// callTimeout bounds one tool's REST call. Agent-backed endpoints (connector
// actions, logs) can take a few seconds when a host is slow.
const callTimeout = 60 * time.Second

// maxBodyBytes caps how much of a REST response we read.
const maxBodyBytes = 4 << 20

// loopback executes REST calls in-process against the control plane's own Fiber
// app, so tools reuse every route's auth, RBAC, validation and audit logging.
type loopback struct {
	app *fiber.App
}

// do runs call with the caller's Authorization header and returns status and body.
func (l loopback) do(ctx context.Context, authz string, call apiCall) (int, []byte, error) {
	var body io.Reader = http.NoBody
	if call.Body != nil {
		buf, err := json.Marshal(call.Body)
		if err != nil {
			return 0, nil, err
		}
		body = bytes.NewReader(buf)
	}
	target := "http://croncompose.internal/api/v1" + call.Path
	if len(call.Query) > 0 {
		target += "?" + call.Query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, call.Method, target, body)
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Authorization", authz)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "croncompose-mcp")
	if call.Body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := l.app.Test(req, fiber.TestConfig{Timeout: callTimeout, FailOnTimeout: true})
	if err != nil {
		return 0, nil, fmt.Errorf("%s %s: %w", call.Method, call.Path, err)
	}
	defer resp.Body.Close()
	out, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes))
	return resp.StatusCode, out, err
}
