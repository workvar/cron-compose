# REST API

The Fiber v3 control plane exposes a REST API under `/api/v1` for the Next.js UI and for
external callers. Agents do **not** use this API; they use the gRPC channel in
[agent-protocol.md](agent-protocol.md).

- Auth: browser uses a session cookie; external callers use a personal access token as
  `Authorization: Bearer ccpat_…` (see [API tokens](#api-tokens)).
- Content type: JSON.
- Live data (run logs, status) uses SSE endpoints noted below.
- All mutating endpoints write an `audit_log` entry.

## Auth

| Method | Path                | Purpose                              |
|--------|---------------------|--------------------------------------|
| POST   | `/auth/login`       | Email + password, sets session.      |
| POST   | `/auth/logout`      | Clears session.                      |
| GET    | `/auth/config`      | Password / OIDC / GitHub / GitLab flags. |

## Deploys

GitHub/GitLab import: connect a git grant, pick a repo, clone onto a chosen agent, run the install script.

| Method | Path | Role | Notes |
|--------|------|------|-------|
| GET | `/git/connections` | viewer | Linked git grants (no tokens). |
| DELETE | `/git/connections/:provider` | viewer | Drop a git grant. |
| GET | `/git/repos?provider=` | viewer | Repos visible to the git grant. GitHub listings include `language` when the API reports it. |
| GET | `/git/inspect?provider=&repo=[&branch=][&path=][&public=1]` | viewer | Language/install/workspace detection, plus `spec` (the repo's own `croncompose.yml`, parsed and validated) when present. Optional `path=` scopes detection to a monorepo subfolder (no `spec` on scoped inspects). `public=1` reads a public repo anonymously when the user has no grant. |
| GET | `/git/dirs?provider=&repo=&branch=&path=&recursive=` | viewer | List directories (shallow or recursive, capped). |
| GET | `/git/branches?provider=&repo=` | viewer | List branches (`name`, `default`) for the import wizard's searchable branch picker. |
| GET | `/git/specs?provider=&repo=&branch=` | viewer | List `croncompose.yml` / `.yaml` paths anywhere in the repo tree (capped). |
| GET | `/git/spec?provider=&repo=&branch=&path=` | viewer | Fetch and parse one croncompose.yml (`SpecResult`). |
| GET | `/deploy-settings` | viewer | Per-language clone path defaults. |
| PUT | `/deploy-settings` | admin | `{language_paths}`. |
| POST | `/deploys/spec/validate` | viewer | Body `{"yaml": "…"}`. Parses a `croncompose.yml` and returns `{spec, issues[], valid}`. Schema: the public `/docs` page. |
| GET | `/deploys` | viewer | Imported projects. |
| POST | `/deploys` | operator | Import + start a run. Returns `deploy_token` once. Creates the provider push webhook and commits `croncompose.yml` plus GHA/GitLab CI when the git grant allows; failures land in `warnings`. `spec_from_repo: true` leaves an existing `croncompose.yml` untouched. Also accepts `auto_rollback`, `health_path`, `health_port`, `health_timeout_seconds`, `deploy_timeout_seconds`. |
| GET | `/deploys/:id` | viewer | Project plus webhook URL/secret. |
| PATCH | `/deploys/:id` | operator | Edit clone/install/process manager. Changing `process_manager` away from `none` starts a run. |
| DELETE | `/deploys/:id` | operator | Delete the project and its runs. |
| GET | `/deploys/:id/workflow` | viewer | `croncompose.yml` and GitHub Actions or GitLab CI. |
| GET | `/deploys/:id/runs` | viewer | Run history. |
| POST | `/deploys/:id/runs` | operator or bearer | Session (manual) or `Authorization: Bearer ccdep_…`. |
| GET | `/deploy-runs/:runId` | viewer | Run detail. |
| GET | `/deploy-runs/:runId/logs/stream` | viewer | **SSE** live installer output. |
| POST | `/deploy-runs/:runId/stdin` | operator | Forward bytes into the installer PTY. |
| POST | `/deploys/webhooks/github` | public | `X-Hub-Signature-256`. |
| POST | `/deploys/webhooks/gitlab` | public | `X-Gitlab-Token`. |

OAuth start URLs (public): `GET /auth/github/start`, `GET /auth/gitlab/start`. Pass `purpose=login` (default) or `purpose=git`. Git connect requires an existing session.

## Servers

| Method | Path                              | Purpose                                  |
|--------|-----------------------------------|------------------------------------------|
| GET    | `/servers`                        | List servers with status and last seen.  |
| POST   | `/servers`                        | Create a server, returns enrollment token + install command. |
| GET    | `/servers/:id`                    | Server detail.                           |
| PATCH  | `/servers/:id`                    | Rename, edit description/labels.         |
| DELETE | `/servers/:id`                    | Remove server (and its jobs).            |
| POST   | `/servers/:id/enrollment-token`   | Re-issue a one-time enrollment token.    |
| POST   | `/servers/:id/update`             | Offer a connected agent a self-update to the latest release (admin). |
| GET    | `/updates`                        | Latest agent release and per-server update status. |
| POST   | `/updates/check`                 | Re-poll GitHub immediately and return update status (admin). |
| POST   | `/servers/:id/revoke`             | Revoke the agent cert; forces re-enroll. |

## Jobs

| Method | Path                  | Purpose                                          |
|--------|-----------------------|--------------------------------------------------|
| GET    | `/jobs?server=:id`    | List jobs, optionally filtered by server.        |
| POST   | `/jobs`               | Create a job (creates version 1). Body: server_id, name, interpreter, script_body, schedule_cron, timezone, options. |
| GET    | `/jobs/:id`           | Job detail incl. current version.                |
| PATCH  | `/jobs/:id`           | Edit metadata/schedule/options. Editing `script_body` creates a new `job_version`. |
| DELETE | `/jobs/:id`           | Delete a job.                                    |
| POST   | `/jobs/:id/enable`    | Enable scheduling.                              |
| POST   | `/jobs/:id/disable`   | Disable scheduling.                            |
| POST   | `/jobs/:id/run`       | Trigger a manual run now (sends `RunNow` to agent). |

## Job versions

| Method | Path                          | Purpose                            |
|--------|-------------------------------|------------------------------------|
| GET    | `/jobs/:id/versions`          | List version history.              |
| GET    | `/jobs/:id/versions/:n`       | Get a specific version's script.   |
| POST   | `/jobs/:id/versions/:n/restore` | Make an old version current (creates a new version from it). |

## Runs and logs

| Method | Path                          | Purpose                                  |
|--------|-------------------------------|------------------------------------------|
| GET    | `/jobs/:id/runs`              | Run history for a job (paginated).       |
| GET    | `/runs/:id`                   | Run detail: status, timing, exit code.   |
| GET    | `/runs/:id/logs`             | Full captured log (text), for finished runs. |
| GET    | `/runs/:id/logs/stream`      | **SSE** live log stream for an in-progress run. |
| POST   | `/runs/:id/cancel`           | Cancel a running job (sends `CancelRun`). |

## Secrets

| Method | Path             | Purpose                                          |
|--------|------------------|--------------------------------------------------|
| GET    | `/secrets`       | List secret names and scopes (never values).     |
| POST   | `/secrets`       | Create a secret (name, scope, value). Value is encrypted at rest. |
| DELETE | `/secrets/:id`   | Delete a secret.                                 |

## API tokens

Personal access tokens (`ccpat_…`) authenticate every route under `/api/v1` as their owner. The effective role is
the lower of the token's `role` and the owner's current role. Only a SHA-256 hash is stored.

| Method | Path | Role | Notes |
|--------|------|------|-------|
| GET | `/api-tokens` | viewer | The caller's own tokens: `id, name, prefix, role, expires_at, last_used_at, created_at`. |
| POST | `/api-tokens` | viewer, **session only** | Body `{name, role, expires_in_days}`. `role` is viewer, operator or admin (default viewer) and may not exceed the caller's role. `expires_in_days` 0 means never, max 1825. Returns the token plus `token` (plaintext, shown once). A request authenticated by a token gets `403 session_required`. |
| DELETE | `/api-tokens/:id` | viewer | Revoke one of the caller's tokens. Immediate. |

Errors: `401 unauthenticated` (unknown, revoked or expired token, with `WWW-Authenticate: Bearer`),
`400 invalid` (bad name, role or expiry). Bearer values that are not `ccpat_` (for example `ccdep_` deploy
tokens) are ignored by the session middleware and handled by the routes that accept them.

## MCP

| Method | Path | Notes |
|--------|------|-------|
| POST | `/mcp` | Model Context Protocol over Streamable HTTP. JSON-RPC 2.0, single message or batch. **Token only**: browser sessions get `401 token_required`. Requests with an `Origin` from another host get `403 bad_origin`. Notifications return `202`. |
| GET, DELETE | `/mcp` | `405` (no server-initiated stream, no sessions). |

Methods: `initialize`, `ping`, `tools/list`, `tools/call` (plus empty `resources/list` and `prompts/list`). Each
tool call is executed in-process as the matching REST request with the caller's token, so RBAC, validation and
audit logging are the same as calling the REST API directly. Responses are redacted (`env`, `*secret*`,
`*token*`, `*password*`, `*api_key*`, `*credential*`) and capped at 100 KB. Tool list and editor setup:
[wiki/MCP.md](wiki/MCP.md).

## Audit

| Method | Path        | Purpose                              |
|--------|-------------|--------------------------------------|
| GET    | `/audit`    | Paginated, filterable audit entries. |

## Conventions

- Pagination: `?limit=&cursor=` with an opaque cursor; list responses return
  `{ items: [...], next_cursor }`.
- Errors: JSON `{ error: { code, message } }` with appropriate HTTP status.
- Timestamps: RFC 3339 / ISO 8601 in UTC.
- Idempotency: run upserts from agents are keyed by run `id`; the manual-run endpoint
  may accept an `Idempotency-Key` header to avoid duplicate triggers.

## Connectors

Read endpoints are open to any authenticated role. Lifecycle is operator and above.
Anything touching config bytes is admin, for reading as well as writing.

| Method | Path | Role | Notes |
|---|---|---|---|
| GET | `/connectors` | viewer | Every connector across the fleet. |
| GET | `/connectors/:id` | viewer | |
| GET | `/connectors/:id/resources` | viewer | Objects and config files. |
| GET | `/connectors/:id/operations?limit=` | viewer | Append-only command history. |
| GET | `/servers/:id/connectors` | viewer | |
| POST | `/connectors/:id/actions` | operator | `{action, ref}`. Action must be one of start, stop, restart, reload, enable, disable. |
| GET | `/connectors/:id/config?path=` | admin | `{path, content, checksum}`. |
| POST | `/connectors/:id/config` | admin | `{path, content, base_checksum, dry_run}`. |
| GET | `/connectors/:id/snapshots?path=&limit=` | admin | Backup history, without the bytes. |
| POST | `/connectors/:id/snapshots/:snapshotID/restore` | admin | |
| GET | `/connectors/:id/ports` | viewer | Live listen sockets for systemd/pm2 connectors. Not cached; hits the agent each time. |
| PUT | `/servers/:id/port-labels` | operator | Label a socket (`proto`, `address`, `port`, `label`). |

Mutating calls return `{operation_id, status, message, steps}`. `status` is the agent's
own verdict (`succeeded`, `failed`, `invalid`, `unauthorized`, `unsupported`) or a
transport outcome the control plane recorded (`offline`, `timeout`). A 200 with
`status: "invalid"` means the request was handled and the change was refused, so callers
have to read `status` rather than only the HTTP code.

Transport failures do use HTTP codes: `503 agent_offline`, `504 agent_timeout`. Both
still carry `operation_id`, so the UI can link to the recorded attempt.

`base_checksum` on an apply is the checksum from the read it was based on. A mismatch is
refused with `invalid` rather than overwriting a change made in the meantime. Pass it
empty to force.

## Job templates

| Method | Path | Role | Notes |
|---|---|---|---|
| GET | `/job-templates?category=` | viewer | Built-ins sort first within a category. |
| GET | `/job-templates/:id` | viewer | |
| POST | `/job-templates` | operator | Either the full body, or `{from_job_id, name}` to save an existing job. |
| DELETE | `/job-templates/:id` | operator | `403 builtin` for shipped templates. |

## Notification targets

Admin throughout: these rows hold SMTP credentials and webhook URLs.

| Method | Path | Notes |
|---|---|---|
| GET | `/notification-targets` | Secret config values come back as `********`. |
| POST | `/notification-targets` | `{name, kind, url, config, server_labels, on_statuses}`. `kind` is webhook, slack or email. |
| PATCH | `/notification-targets/:id` | Any subset. A config value sent as `********` keeps its stored value. |
| POST | `/notification-targets/:id/test` | Sends a real message. Returns `{delivered: true}` or `{delivered: false, error}` with a 200 either way: the request succeeded, the delivery is what failed. |
| DELETE | `/notification-targets/:id` | |

`server_labels` scopes a target to servers whose labels contain all of the given pairs;
empty means the whole fleet. `on_statuses` limits which run outcomes fire it; empty
means every non-success outcome.
