# CronCompose v0.0.67

Connect your AI coding tools to your fleet. The control plane now has a built-in
MCP server, so Cursor, Claude Code, Codex, Claude Desktop, VS Code and Windsurf
can list servers, read job and deploy logs, run jobs, trigger deploys and restart
processes for you. A new **MCP & AI tools** page creates the tokens and walks
through setup for each editor.

## Highlights

- **Built-in MCP server**: `POST /api/v1/mcp` speaks the Model Context Protocol
  over Streamable HTTP. There is nothing extra to install; it is part of the Go
  API. 22 tools cover servers, jobs, job runs, deploys, deploy runs, `croncompose.yml`
  validation and connectors (pm2, systemd, Docker, ...).
- **Personal access tokens**: Create `ccpat_…` tokens from the new page. Each one
  has a name, an access level (viewer, operator or admin) and an optional expiry
  (30 days, 90 days, 1 year or never). The token is shown once; only a SHA-256
  hash is stored. The list shows when each token was last used, and revoking is
  immediate.
- **Editor setup guides**: Step-by-step tabs for Cursor (with a one-click
  **Add to Cursor** link), Claude Code, Codex, Claude Desktop, VS Code, Windsurf
  and a curl check. Right after you create a token, every snippet is filled in
  with your endpoint and token, ready to copy.
- **Same rules as the UI**: Every tool call runs as the matching REST request
  with your token, so role checks, validation and the audit log are exactly
  what you get in the UI. A token never has more access than its owner, and
  demoting a user lowers their tokens straight away.
- **Secrets stay out of the model**: `env`, webhook secrets, tokens, passwords
  and similar fields are replaced with `[redacted]` before results reach the
  assistant. Log tools return only the last lines you ask for (200 by default).
- **Tokens work on the REST API too**: Scripts and CI can call any `/api/v1`
  route with `Authorization: Bearer ccpat_…`, within the token's access level.

## Security

- `/api/v1/mcp` accepts tokens only. Browser sessions are refused, and requests
  with an `Origin` from another host are rejected.
- A token cannot create more tokens, and cannot pass a passkey step-up.
- Token creation and revocation are audited as `api_token.create` and
  `api_token.revoke`.
- The setup page warns when the control plane is served over plain HTTP.
- Give assistants viewer or operator tokens where you can. An admin token can do
  everything its owner can through the API, including the web terminal.

## Upgrade

Only the control plane changed. Agents do not need an update.

1. Pull this tag on the control plane.
2. Apply migrations. `0027_api_tokens_mcp.sql` adds `prefix`, `role` and
   `expires_at` to `api_tokens` (plus a unique index on `token_hash`). The
   installer and `update.sh` apply it for you.
3. Restart the control plane, open **MCP & AI tools** in the sidebar and create
   a token.

Docs: [MCP and AI tools](docs/wiki/MCP.md), [REST API](docs/api.md#api-tokens).
