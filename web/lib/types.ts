// Shared types mirroring the control-plane API responses. Keep these intentionally
// small; expand as new endpoints are wired in.

export type Me = { id: string; email: string; name: string; role: string };

export type Passkey = {
  id: string;
  name: string;
  created_at: string;
  last_used_at?: string | null;
};

export type Server = {
  id: string;
  name: string;
  description?: string;
  os?: string;
  arch?: string;
  labels: Record<string, string>;
  status: "pending" | "online" | "offline";
  agent_version?: string;
  last_seen_at?: string | null;
  created_at: string;
  agent_root_enabled: boolean;
  agent_euid_root: boolean;
  agent_root_changed_at?: string | null;
  agent_root_changed_by?: string | null;
  agent_service_user?: string;
  agent_root_error?: string | null;
};

// One OS account the web terminal could switch to, from GET
// /servers/:id/terminal/users. `available` is false when the account exists but the
// agent on that server isn't running as root, so it can't actually become that user
// yet. Unavailable accounts are hidden until root mode is active
// (agent_root_enabled && agent_euid_root).
export type SystemUser = {
  username: string;
  uid: number;
  home: string;
  shell: string;
  available: boolean;
};

export type ListResponse<T> = {
  items: T[];
  next_cursor?: string;
};

export type UpdateServerStatus = {
  server_id: string;
  server_name: string;
  status: Server["status"];
  current_version?: string;
  update_available: boolean;
  can_update: boolean;
  /** True when this agent runs on the control-plane host (full stack rebuild). */
  stack?: boolean;
  /** Live self-update stage from the agent, when an update is in flight. */
  update_phase?: string;
  update_detail?: string;
  update_percent?: number;
};

export type UpdateStatus = {
  repo?: string;
  latest_version?: string;
  release_url?: string;
  published_at?: string;
  check_error?: string;
  items: UpdateServerStatus[];
};

export type CreateServerResponse = {
  server: Server;
  enrollment: { token: string; expires_at: string };
  install_command: string;
  install_command_root: string;
  // Administrator PowerShell one-liner for Windows 10/11 and Windows Server 2019+.
  install_command_windows?: string;
};

// Returned by POST /servers/:id/enrollment-token: a fresh token for re-running the
// installer against an existing server, e.g. to move it onto AGENT_RUN_AS_ROOT=1.
export type IssueTokenResponse = {
  enrollment: { token: string; expires_at: string };
  install_command: string;
  install_command_root: string;
  // Administrator PowerShell one-liner for Windows 10/11 and Windows Server 2019+.
  install_command_windows?: string;
};

export type Job = {
  id: string;
  target_kind: "server" | "labels";
  server_id?: string | null;
  target_labels: Record<string, string>;
  name: string;
  description?: string;
  interpreter: string;
  schedule_cron: string;
  timezone: string;
  enabled: boolean;
  timeout_seconds: number;
  concurrency_policy: "skip" | "allow" | "queue";
  catchup_policy: "once" | "all" | "skip";
  max_retries: number;
  working_dir?: string;
  run_as_user?: string;
  cpu_quota_percent: number;
  memory_max_mb: number;
  tasks_max: number;
  io_weight: number;
  current_version_id: string;
  current_version: number;
  script_body: string;
  env: Record<string, string>;
  secret_refs: string[];
  created_at: string;
  updated_at: string;
};

export type RunNowResult = {
  runs: Array<{
    server_id: string;
    run_id: string;
    status: "queued" | "agent_offline";
  }>;
};

export type Run = {
  id: string;
  job_id: string;
  job_version_id: string;
  server_id: string;
  trigger: "schedule" | "manual" | "api";
  status: "pending" | "running" | "succeeded" | "failed" | "timed_out" | "canceled" | "skipped";
  scheduled_for?: string;
  started_at?: string;
  finished_at?: string;
  exit_code?: number;
  duration_ms?: number;
  error?: string;
  created_at: string;
};

export type LogLine = {
  stream: "stdout" | "stderr";
  seq: number;
  chunk: string;
  ts: string;
};

export type Secret = {
  id: string;
  scope: "global" | "server" | "job";
  scope_id?: string;
  name: string;
  created_at: string;
};

export type NotificationTarget = {
  id: string;
  name: string;
  kind: "webhook" | "slack" | "email";
  url?: string;
  enabled: boolean;
  /** Channel-specific settings. Secret values come back as "********". */
  config?: Record<string, string>;
  /** Empty means every server. */
  server_labels?: Record<string, string>;
  /** Empty means every non-success outcome. */
  on_statuses?: string[];
  /** Which event families this fires for. Empty means job runs only. */
  events?: ("job_run" | "deploy")[];
  last_error?: string;
  last_fired_at?: string | null;
  created_at: string;
};

export type Connector = {
  id: string;
  server_id: string;
  server_name?: string;
  kind: string;
  instance: string;
  version?: string;
  status: "running" | "stopped" | "degraded" | "unknown";
  manageable: boolean;
  capabilities: Record<string, boolean>;
  config_paths: string[];
  object_count: number;
  detail?: Record<string, string>;
  last_seen_at?: string | null;
  created_at: string;
};

export type ConnectorResource = {
  id: string;
  connector_id: string;
  type: "config_file" | "object";
  ref: string;
  name: string;
  state?: string;
  checksum?: string;
  size_bytes?: number;
  attributes?: Record<string, string>;
  updated_at: string;
};

/** One process-manager bucket from GET /servers/:id/deploy-inventory. */
export type DeployInventoryKind = {
  kind: "pm2" | "systemd" | "docker" | string;
  connectors: Connector[];
  objects: ConnectorResource[];
  count: number;
};

export type DeployInventory = {
  server_id: string;
  total: number;
  items: DeployInventoryKind[];
};

/** Agent inspect payload for a live process (after passkey step-up). */
export type ProcessInspectDetail = {
  name: string;
  command?: string;
  args?: string;
  cwd?: string;
  state?: string;
  env?: Record<string, string>;
  extra?: Record<string, string>;
  git?: {
    remote?: string;
    provider?: string;
    repo_full_name?: string;
    branch?: string;
    clone_url?: string;
  };
};

export type ConnectorStep = {
  name: string;
  ok: boolean;
  output?: string;
  exit_code?: number;
};

export type ConnectorOperation = {
  id: string;
  connector_id: string;
  server_id: string;
  request_id: string;
  op: string;
  action?: string;
  ref?: string;
  dry_run: boolean;
  status: string;
  message?: string;
  steps: ConnectorStep[];
  actor_user_id?: string | null;
  created_at: string;
  finished_at?: string | null;
};

export type ConnectorSnapshot = {
  id: string;
  connector_id: string;
  ref: string;
  checksum?: string;
  size_bytes: number;
  reason: string;
  operation_id?: string | null;
  actor_user_id?: string | null;
  created_at: string;
};

export type ConnectorCommandResponse = {
  operation_id: string;
  status: string;
  message?: string;
  checksum?: string;
  steps?: ConnectorStep[];
};

export type ConnectorPort = {
  proto: string;
  address: string;
  port: number;
  pid: number;
  process: string;
  ref: string;
  name: string;
  protected: boolean;
  label?: string;
};

export type GitConnection = {
  id: string;
  provider: "github" | "gitlab" | string;
  purpose: string;
  login: string;
  email: string;
  provider_user_id: string;
  created_at: string;
};

// Admin-configured GitHub/GitLab OAuth app credentials (Connect modal). The
// client secret itself is never sent to the browser, only whether one is set.
export type OAuthSettings = {
  provider: "github" | "gitlab";
  client_id: string;
  has_secret: boolean;
  redirect_url: string;
  base_url?: string;
  configured: boolean;
  updated_at: string;
};

export type GitRepo = {
  id: string;
  full_name: string;
  description?: string;
  default_branch: string;
  clone_url: string;
  private: boolean;
  // GitHub's own best guess at the repo's primary language, for the import list's
  // icon (see githubLanguageIconUrl). Empty on GitLab and on repos GitHub hasn't
  // classified yet; the row falls back to a generic git icon in that case.
  language?: string;
};

export type GitDirEntry = { name: string; path: string };
export type GitDirList = {
  path: string;
  recursive: boolean;
  truncated: boolean;
  items: GitDirEntry[];
};

export type GitBranch = { name: string; default: boolean };

/** Branch, tag, or release from GET /git/refs for the redeploy picker. */
export type GitRef = {
  name: string;
  kind: "branch" | "tag" | "release" | string;
  default?: boolean;
};

/** One apps[] entry parsed from ecosystem.config.* / pm2.json during inspect. */
export type PM2AppHint = {
  name: string;
  script?: string;
  args?: string;
  cwd?: string;
  port?: number;
  file?: string;
};

export type DeployDetection = {
  language: string;
  install_script: string;
  has_pm2_ecosystem: boolean;
  supports_port: boolean;
  workspaces: string[];
  root_directory: string;
  /** Parsed from ecosystem / pm2.json when present — used to autopopulate blocks. */
  pm2_apps?: PM2AppHint[];
};

export type DeploySpecApp = {
  name: string;
  root: string;
  language?: string;
  install?: string;
  /** Start command after the release is live (cwd = app folder under the deploy path). */
  run?: string;
  cleanup?: string;
  /** One-shot script after activation, before process start (e.g. migrations). */
  pre_start?: string;
  port?: number;
  process_manager?: string;
  /** Explicit pm2/systemd name (e.g. from ecosystem.config.js). */
  process_name?: string;
  /** Deploy wave; same group starts together, lower groups first. */
  start_group?: number;
  env?: DeployEnvVar[];
  health?: DeployAppHealth;
};

/** A parsed croncompose.yml (see control-plane/internal/deploys/specfile.go). */
export type DeploySpec = {
  version?: number;
  name?: string;
  provider: string;
  repo: string;
  branch?: string;
  server?: string;
  language?: string;
  install?: string;
  run?: string;
  cleanup?: string;
  /** One-shot script after activation, before process start (e.g. migrations). */
  pre_start?: string;
  root?: string;
  port?: number;
  process_manager?: string;
  clone_path?: string;
  apps?: DeploySpecApp[];
  env?: Record<string, string>;
  health?: { path: string; port?: number; timeout?: number };
  deploy_timeout?: number;
  auto_rollback?: boolean;
  /** stop (default) or continue when a start wave fails. */
  on_wave_failure?: "stop" | "continue" | string;
  /** Auto-redeploy modes: branch push, tag push, and/or GitHub release. */
  redeploy_on?: Array<"branch" | "tag" | "release" | string>;
};

export type DeploySpecIssue = { level: "error" | "warning"; field?: string; message: string };

export type DeploySpecResult = {
  path?: string;
  spec: DeploySpec;
  issues: DeploySpecIssue[];
  valid: boolean;
};

export type DeployInspect = DeployDetection & {
  clone_url: string;
  default_branch: string;
  clone_path: string;
  process_manager: string;
  spec?: DeploySpecResult;
};

export type DeployEnvVar = {
  key: string;
  value?: string;
  sensitive: boolean;
  has_value?: boolean;
};

/** An app's own health probe, overriding the project's shared one. See SpecHealth. */
export type DeployAppHealth = { path: string; port?: number; timeout?: number };

export type DeployApp = {
  name: string;
  root: string;
  language?: string;
  install?: string;
  /** Start command after the release is live (cwd = app folder under the deploy path). */
  run?: string;
  /** Post-build cleanup shell (drop source/caches from the release). */
  cleanup?: string;
  /** One-shot script after activation, before process start (e.g. migrations). */
  pre_start?: string;
  port?: number;
  process_manager?: string;
  env?: DeployEnvVar[];
  /** Per-app health check path. Unset falls back to the project's shared check. */
  health?: DeployAppHealth;
  /**
   * pm2/systemd name on the host. When set (ecosystem / import), stored and
   * sent to the agent as-is; otherwise the API fills project-app.
   */
  process_name?: string;
  /**
   * Deploy wave. Same group = parallel pre-start/start/health; lower groups
   * finish before higher ones. 0 = first wave / all together.
   */
  start_group?: number;
};

export type ToolStatus = {
  name: string;
  installed: boolean;
  version?: string;
  path?: string;
};

export type DeployHealthState = "unknown" | "healthy" | "degraded" | "rolled_back";

export type DeployProject = {
  id: string;
  name: string;
  provider: string;
  repo_full_name: string;
  repo_id?: string;
  clone_url: string;
  default_branch: string;
  server_id: string;
  language: string;
  install_script: string;
  root_directory: string;
  clone_path: string;
  port: number;
  process_manager: string;
  /** OS account on the server to clone/install/start as. Empty = agent user. */
  run_as_user?: string;
  env: Record<string, string>;
  apps: DeployApp[];
  /** Which Git events should redeploy: branch, tag, and/or release. */
  redeploy_on: Array<"branch" | "tag" | "release" | string>;
  write_spec: boolean;
  /** Redeploy the last successful commit automatically after a failed run. */
  auto_rollback: boolean;
  /** stop (default) or continue when a start wave fails. */
  on_wave_failure?: "stop" | "continue" | string;
  /**
   * Ordered deploy waves. Each wave is a list of {app, phase} tasks that run
   * together. Null/empty = agent default (parallel install, start_group waves).
   */
  flow?: Array<Array<{ app: string; phase: string }>> | null;
  /**
   * Opt-in health probe. With an empty path a deploy is successful as soon as the
   * install script exits 0; with one set, the app has to answer on
   * 127.0.0.1:<health_port || port><health_path> before the run counts.
   */
  health_path: string;
  health_port: number;
  health_timeout_seconds: number;
  /** Whole-run budget handed to the agent. 0 means the agent's default. */
  deploy_timeout_seconds: number;
  /** Where the project stands now, as opposed to what its last run did. */
  health_state: DeployHealthState;
  created_by?: string;
  created_at: string;
  updated_at: string;
  deploy_token?: string;
};

export type DeployRunMetrics = {
  phase_ms?: Record<string, number>;
  release_bytes?: number;
  free_disk_bytes?: number;
};

export type DeployRun = {
  id: string;
  project_id: string;
  server_id: string;
  trigger: string;
  status: "pending" | "running" | "succeeded" | "failed" | "canceled" | "agent_offline";
  branch: string;
  /** Filled in once the agent reports the commit it checked out. */
  commit_sha?: string;
  exit_code?: number;
  error?: string;
  metrics?: DeployRunMetrics;
  started_at?: string;
  finished_at?: string;
  created_at: string;
};

export type DeploySettings = {
  language_paths: Record<string, string>;
  updated_at: string;
};

export type JobTemplate = {
  id: string;
  name: string;
  description?: string;
  category: string;
  interpreter: string;
  script_body: string;
  schedule_cron: string;
  timezone: string;
  env: Record<string, string>;
  /** Built-ins ship with CronCompose and cannot be edited or deleted. */
  builtin: boolean;
  created_by?: string | null;
  created_at: string;
};

/** Personal access token for the REST API and MCP endpoint. The secret is never listed. */
export type ApiTokenRole = "viewer" | "operator" | "admin";

export type ApiToken = {
  id: string;
  name: string;
  prefix: string;
  role: ApiTokenRole;
  expires_at: string | null;
  last_used_at: string | null;
  created_at: string;
};

/** Returned once by POST /api-tokens; `token` is the only copy of the plaintext. */
export type CreatedApiToken = ApiToken & { token: string };
