import { apiGet } from "@/lib/api";
import type { ApiToken, ListResponse, Me } from "@/lib/types";
import { McpSetup } from "@/components/mcp/McpSetup";

export default async function McpPage() {
  let me: Me | null = null;
  let tokens: ApiToken[] = [];
  try {
    me = await apiGet<Me>("/me");
    tokens = (await apiGet<ListResponse<ApiToken>>("/api-tokens")).items;
  } catch { /* rendered with empty state; the shell handles sign-in */ }

  return (
    <>
      <div className="page-head">
        <div>
          <h1>MCP &amp; AI tools</h1>
          <p className="subtle">
            Let Cursor, Claude, Codex and other assistants inspect your fleet, read logs, run jobs and trigger
            deploys. Each token acts as you, capped at the access you pick.
          </p>
        </div>
      </div>
      <McpSetup userRole={me?.role ?? "viewer"} initialTokens={tokens} />
    </>
  );
}
