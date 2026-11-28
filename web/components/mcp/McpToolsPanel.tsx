import { MCP_TOOL_GROUPS } from "@/lib/mcp-tools";

/** What an assistant can do once connected, grouped by area. */
export function McpToolsPanel() {
  return (
    <div className="panel">
      <div className="card-head"><div className="card-title">Available tools</div></div>
      <p className="subtle">
        Tools marked <span className="status warn">operator</span> need a token with operator access or higher.
        Secret values are always redacted before they reach the assistant.
      </p>
      <div className="mcp-tool-groups">
        {MCP_TOOL_GROUPS.map((g) => (
          <div key={g.title}>
            <div className="mcp-tool-group-title">{g.title}</div>
            <ul className="mcp-tool-list">
              {g.tools.map((t) => (
                <li key={t.name}>
                  <code>{t.name}</code>
                  {t.minRole === "operator" && <span className="status warn">operator</span>}
                  <span className="subtle"> {t.description}</span>
                </li>
              ))}
            </ul>
          </div>
        ))}
      </div>
    </div>
  );
}
