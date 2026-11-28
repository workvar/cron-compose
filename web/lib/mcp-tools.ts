// What the MCP endpoint exposes, for the summary on the MCP page. Mirrors
// control-plane/internal/mcp/catalog_*.go; keep the two in step.

export type McpToolSummary = { name: string; description: string; minRole: "viewer" | "operator" };

export const MCP_TOOL_GROUPS: { title: string; tools: McpToolSummary[] }[] = [
  {
    title: "Fleet",
    tools: [
      { name: "list_servers", description: "Servers, status and last seen", minRole: "viewer" },
      { name: "get_server", description: "One server's detail", minRole: "viewer" },
      { name: "list_server_connectors", description: "Service managers on a server", minRole: "viewer" },
    ],
  },
  {
    title: "Jobs",
    tools: [
      { name: "list_jobs", description: "Scheduled jobs, optionally per server", minRole: "viewer" },
      { name: "get_job", description: "Schedule, options and script", minRole: "viewer" },
      { name: "list_job_runs", description: "Run history for a job", minRole: "viewer" },
      { name: "get_run", description: "One run's status and exit code", minRole: "viewer" },
      { name: "get_run_logs", description: "Tail of a run's output", minRole: "viewer" },
      { name: "run_job", description: "Run a job now", minRole: "operator" },
      { name: "set_job_enabled", description: "Enable or disable a schedule", minRole: "operator" },
    ],
  },
  {
    title: "Deploys",
    tools: [
      { name: "list_deploys", description: "Deploy projects", minRole: "viewer" },
      { name: "get_deploy", description: "Project config (secrets redacted)", minRole: "viewer" },
      { name: "list_deploy_runs", description: "Deploy history", minRole: "viewer" },
      { name: "get_deploy_run", description: "One deploy run's progress", minRole: "viewer" },
      { name: "get_deploy_run_logs", description: "Tail of build/install output", minRole: "viewer" },
      { name: "validate_spec", description: "Check a croncompose.yml", minRole: "viewer" },
      { name: "trigger_deploy", description: "Start a deploy", minRole: "operator" },
      { name: "cancel_deploy_run", description: "Cancel a running deploy", minRole: "operator" },
    ],
  },
  {
    title: "Connectors",
    tools: [
      { name: "list_connectors", description: "pm2, systemd, docker… across the fleet", minRole: "viewer" },
      { name: "list_connector_resources", description: "Processes a connector manages", minRole: "viewer" },
      { name: "get_connector_object_logs", description: "Recent logs of one process", minRole: "operator" },
      { name: "connector_action", description: "Start, stop, restart, reload…", minRole: "operator" },
    ],
  },
];
