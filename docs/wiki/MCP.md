# MCP and AI tools

CronCompose ships a [Model Context Protocol](https://modelcontextprotocol.io) server inside the control plane.
Connect Cursor, Claude Code, Codex, Claude Desktop, VS Code (Copilot), Windsurf, or any other MCP client and the
assistant can list servers, read job and deploy logs, run jobs, trigger deploys, and restart processes for you.

There is nothing extra to install on the control plane. The endpoint is part of the Go API.

## Quick start

1. Sign in and open **MCP & AI tools** in the sidebar (`/app/mcp`).
2. Create a token. Pick a name (where it will be used), an access level and an expiry.
3. Copy the token. It is shown once; CronCompose only keeps a SHA-256 hash.
4. Pick your editor's tab. The snippets already contain your endpoint and the new token.
5. Ask the assistant something like "Which jobs failed today?" or "Show me the last deploy log for shop-api".

## Endpoint

| | |
|---|---|
| URL | `https://<your-control-plane>/api/v1/mcp` |
| Transport | Streamable HTTP (JSON responses, no SSE stream) |
| Auth | `Authorization: Bearer ccpat_…` (required on every request) |
| Protocol versions | `2025-06-18`, `2025-03-26`, `2024-11-05` |

Check a token before touching an editor:

```bash
curl -s https://cc.example.com/api/v1/mcp \
  -H "Authorization: Bearer ccpat_…" \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/list"}'
```

## Access levels

A token acts as the user who created it, capped at the access level chosen at creation:

| Token access | What the assistant can do |
|---|---|
| **viewer** | Read only: servers, jobs, runs, logs, deploys, connectors, spec validation |
| **operator** | Also run jobs, enable/disable schedules, trigger/cancel deploys, start/stop/restart processes, read process logs |
| **admin** | Everything the user can do through the REST API |

The effective role is always the lower of the token's level and the user's **current** role, so demoting a user
immediately weakens their tokens. Owner access is never delegated to a token.

## Tools

| Tool | Access | What it does |
|---|---|---|
| `list_servers`, `get_server` | viewer | Fleet status, host facts, last seen |
| `list_server_connectors` | viewer | Service managers on one server |
| `list_jobs`, `get_job` | viewer | Jobs, schedules, current script |
| `list_job_runs`, `get_run` | viewer | Run history, exit codes |
| `get_run_logs` | viewer | Last `tail_lines` lines (default 200, max 2000) of a run |
| `run_job` | operator | Run a job now |
| `set_job_enabled` | operator | Turn a schedule on or off |
| `list_deploys`, `get_deploy` | viewer | Deploy projects (env and secrets redacted) |
| `list_deploy_runs`, `get_deploy_run` | viewer | Deploy history and step progress |
| `get_deploy_run_logs` | viewer | Tail of build/install output |
| `validate_spec` | viewer | Validate a `croncompose.yml` |
| `trigger_deploy` | operator | Start a deploy (optional `branch`, `commit`, `apps`) |
| `cancel_deploy_run` | operator | Cancel a running deploy |
| `list_connectors`, `list_connector_resources` | viewer | pm2, systemd, Docker... and what they manage |
| `get_connector_object_logs` | operator | Recent logs of one process |
| `connector_action` | operator | `start`, `stop`, `restart`, `reload`, `enable`, `disable` |

Write tools are annotated so clients can ask for confirmation before calling them. Any field named like `env`,
`*secret*`, `*token*`, `*password*`, `*api_key*` or `*credential*` is replaced with `[redacted]` before it
reaches the model.

## Editor setup

The in-app page generates these for you. They are listed here for reference.

### Cursor

`~/.cursor/mcp.json` (all projects) or `.cursor/mcp.json` (one repo):

```json
{
  "mcpServers": {
    "croncompose": {
      "url": "https://cc.example.com/api/v1/mcp",
      "headers": { "Authorization": "Bearer ccpat_…" }
    }
  }
}
```

The in-app page also has an **Add to Cursor** one-click link. Check **Cursor Settings > MCP & Integrations** for a green dot.

### Claude Code

```bash
claude mcp add --transport http --scope user croncompose https://cc.example.com/api/v1/mcp \
  --header "Authorization: Bearer ccpat_…"
```

Verify with `claude mcp list` or `/mcp` inside a session. With `--scope project` the server goes into `.mcp.json`;
keep the token out of git.

### Codex (CLI and IDE extension)

Codex reads the token from an environment variable, so it never lands in `config.toml`:

```bash
export CRONCOMPOSE_TOKEN="ccpat_…"     # add to ~/.zshrc or ~/.bashrc
codex mcp add croncompose --url https://cc.example.com/api/v1/mcp --bearer-token-env-var CRONCOMPOSE_TOKEN
```

or in `~/.codex/config.toml`:

```toml
[mcp_servers.croncompose]
url = "https://cc.example.com/api/v1/mcp"
bearer_token_env_var = "CRONCOMPOSE_TOKEN"
```

Older Codex builds also need `experimental_use_rmcp_client = true` at the top of the file. On Windows, set the
variable with `[Environment]::SetEnvironmentVariable("CRONCOMPOSE_TOKEN", "ccpat_…", "User")`.

### Claude Desktop

Claude Desktop connects through the [`mcp-remote`](https://www.npmjs.com/package/mcp-remote) bridge (needs Node.js 18+).
Edit the config file (Settings > Developer > Edit Config):

```json
{
  "mcpServers": {
    "croncompose": {
      "command": "npx",
      "args": ["-y", "mcp-remote", "https://cc.example.com/api/v1/mcp",
               "--header", "Authorization:${CRONCOMPOSE_AUTH}"],
      "env": { "CRONCOMPOSE_AUTH": "Bearer ccpat_…" }
    }
  }
}
```

Add `"--allow-http"` to `args` if the control plane is plain HTTP on a non-localhost address. Restart Claude Desktop fully.

### VS Code (GitHub Copilot)

`.vscode/mcp.json`. VS Code prompts for the token once and keeps it in its secret storage:

```json
{
  "inputs": [
    { "type": "promptString", "id": "croncompose-token", "description": "CronCompose API token", "password": true }
  ],
  "servers": {
    "croncompose": {
      "type": "http",
      "url": "https://cc.example.com/api/v1/mcp",
      "headers": { "Authorization": "Bearer ${input:croncompose-token}" }
    }
  }
}
```

### Windsurf

`~/.codeium/windsurf/mcp_config.json`:

```json
{
  "mcpServers": {
    "croncompose": {
      "serverUrl": "https://cc.example.com/api/v1/mcp",
      "headers": { "Authorization": "Bearer ccpat_…" }
    }
  }
}
```

## Security notes

- **Tokens are REST tokens too.** A `ccpat_` token works on every `/api/v1` route its role allows, not only `/mcp`.
  An admin token can do what the admin can, including opening the web terminal. Prefer viewer or operator tokens for assistants.
- **Browser sessions cannot use `/mcp`.** The endpoint only accepts bearer tokens, and requests carrying an `Origin`
  header from another host are refused (DNS-rebinding guard).
- **Tokens cannot mint tokens.** Creating a token requires a signed-in UI session.
- **Passkey step-up still applies.** Actions behind a passkey challenge cannot be completed with a token.
- **Everything is audited.** Tool calls go through the normal REST routes, so mutations land in the audit log under
  the token owner. Token creation and revocation are audited as `api_token.create` / `api_token.revoke`.
- **Use TLS.** The UI warns when the control plane is plain HTTP, because tokens would cross the network unencrypted.
- **Revoke when a machine is lost.** Revocation is immediate. `last used` on the MCP page helps spot stale tokens.

## Troubleshooting

| Symptom | Fix |
|---|---|
| `401 unauthenticated: invalid or expired api token` | Token revoked, expired, or mistyped. Create a new one. |
| `401 token_required` | The client sent no `Authorization` header (or a session cookie only). Check the header config. |
| `403 bad_origin` | A browser-based client sent a foreign `Origin`. Use a desktop/CLI client. |
| Tool returns `HTTP 403 forbidden: insufficient role` | The token's access level is too low for that tool. |
| Claude Desktop shows no tools | Run `npx -y mcp-remote <url> --header "Authorization:Bearer …"` in a terminal to see the error. |
| Codex says the token is missing | The env var is not set in the shell or IDE that launched Codex. Restart it after exporting. |
