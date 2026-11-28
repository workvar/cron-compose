// Config snippets for connecting AI coding tools to the CronCompose MCP endpoint.
// Pure functions so the guides render the same thing everywhere (and are testable).

export const MCP_SERVER_NAME = "croncompose";
export const TOKEN_PLACEHOLDER = "ccpat_YOUR_TOKEN";
export const TOKEN_ENV_VAR = "CRONCOMPOSE_TOKEN";

export type McpTarget = { url: string; token: string };

/** The MCP endpoint for a control plane served at origin. */
export function mcpUrl(origin: string): string {
  return `${origin.replace(/\/+$/, "")}/api/v1/mcp`;
}

const authHeader = (token: string) => `Bearer ${token}`;
const json = (v: unknown) => JSON.stringify(v, null, 2);

/** True for plain-http URLs that are not loopback; some clients refuse them by default. */
export function isInsecureRemote(url: string): boolean {
  try {
    const u = new URL(url);
    return u.protocol === "http:" && !["localhost", "127.0.0.1", "[::1]"].includes(u.hostname);
  } catch {
    return false;
  }
}

export function cursorJson({ url, token }: McpTarget): string {
  return json({ mcpServers: { [MCP_SERVER_NAME]: { url, headers: { Authorization: authHeader(token) } } } });
}

/** One-click install link Cursor registers as a URL handler. */
export function cursorDeeplink({ url, token }: McpTarget): string {
  const config = { url, headers: { Authorization: authHeader(token) } };
  const encoded = typeof window === "undefined"
    ? Buffer.from(JSON.stringify(config)).toString("base64")
    : window.btoa(JSON.stringify(config));
  return `cursor://anysphere.cursor-deeplink/mcp/install?name=${MCP_SERVER_NAME}&config=${encodeURIComponent(encoded)}`;
}

export function claudeCodeCommand({ url, token }: McpTarget): string {
  return `claude mcp add --transport http --scope user ${MCP_SERVER_NAME} ${url} \\\n  --header "Authorization: ${authHeader(token)}"`;
}

export function claudeDesktopJson({ url, token }: McpTarget): string {
  const args = ["-y", "mcp-remote", url, "--header", "Authorization:${CRONCOMPOSE_AUTH}"];
  if (isInsecureRemote(url)) args.push("--allow-http");
  return json({
    mcpServers: {
      [MCP_SERVER_NAME]: { command: "npx", args, env: { CRONCOMPOSE_AUTH: authHeader(token) } },
    },
  });
}

export function codexToml({ url }: McpTarget): string {
  return `[mcp_servers.${MCP_SERVER_NAME}]\nurl = "${url}"\nbearer_token_env_var = "${TOKEN_ENV_VAR}"`;
}

export function codexCommand({ url }: McpTarget): string {
  return `codex mcp add ${MCP_SERVER_NAME} --url ${url} --bearer-token-env-var ${TOKEN_ENV_VAR}`;
}

export function shellExport({ token }: McpTarget): string {
  return `export ${TOKEN_ENV_VAR}="${token}"`;
}

export function powershellExport({ token }: McpTarget): string {
  return `[Environment]::SetEnvironmentVariable("${TOKEN_ENV_VAR}", "${token}", "User")`;
}

/** VS Code prompts for the token once and keeps it in its secret storage. */
export function vscodeJson({ url }: McpTarget): string {
  return json({
    inputs: [{
      type: "promptString",
      id: "croncompose-token",
      description: "CronCompose API token (ccpat_…)",
      password: true,
    }],
    servers: {
      [MCP_SERVER_NAME]: {
        type: "http",
        url,
        headers: { Authorization: "Bearer ${input:croncompose-token}" },
      },
    },
  });
}

export function windsurfJson({ url, token }: McpTarget): string {
  return json({ mcpServers: { [MCP_SERVER_NAME]: { serverUrl: url, headers: { Authorization: authHeader(token) } } } });
}

/** A raw request anyone can run to check the token and endpoint before touching an IDE. */
export function curlCheck({ url, token }: McpTarget): string {
  return `curl -s ${url} \\\n  -H "Authorization: ${authHeader(token)}" \\\n  -H "Content-Type: application/json" \\\n  -d '{"jsonrpc":"2.0","id":1,"method":"tools/list"}'`;
}
